package guard_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/guard"
	"github.com/andreasisaak/heavy/internal/sessionstart"
	"github.com/andreasisaak/heavy/internal/testkit"
)

type stepVerdict struct {
	Verdict   string
	ToolInput map[string]any
	Context   string
	Reason    string
}

func stepCall(agent, command, cwd string, background bool, extra map[string]any) map[string]any {
	toolInput := map[string]any{"command": command, "description": "Run the tests", "timeout": 120000}
	for name, value := range extra {
		toolInput[name] = value
	}
	call := map[string]any{
		"agent": agent, "tool_name": "Bash", "tool_input": toolInput, "cwd": cwd,
		"session_id": session, "agent_id": nil, "agent_type": nil, "background": background,
	}
	return call
}

func asSubagent(call map[string]any) map[string]any {
	call["agent_id"], call["agent_type"] = "a1b2c3", "test-author"
	return call
}

func (w world) step(t *testing.T, call map[string]any) stepVerdict {
	t.Helper()
	data, err := json.Marshal(call)
	if err != nil {
		t.Fatalf("encoding the step input: %v", err)
	}
	var stdout bytes.Buffer
	if err := guard.Step(bytes.NewReader(data), &stdout, w.dependencies(t)); err != nil {
		t.Fatalf("guard.Step failed: %v", err)
	}
	return decodeVerdict(t, stdout.String())
}

func decodeVerdict(t *testing.T, stdout string) stepVerdict {
	t.Helper()
	if !strings.HasSuffix(stdout, "}\n") || strings.Count(stdout, "\n") != 1 {
		t.Fatalf("output %q, want one line of JSON", stdout)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &fields); err != nil {
		t.Fatalf("output %q is no JSON object: %v", stdout, err)
	}
	var decoded stepVerdict
	keys := map[string]any{"verdict": &decoded.Verdict}
	var verdict string
	if err := json.Unmarshal(fields["verdict"], &verdict); err != nil {
		t.Fatalf("output %q has no verdict string: %v", stdout, err)
	}
	switch verdict {
	case "rewrite":
		keys["tool_input"], keys["context"] = &decoded.ToolInput, &decoded.Context
	case "deny":
		keys["reason"] = &decoded.Reason
	}
	names := make([]string, 0, len(fields))
	for name, raw := range fields {
		names = append(names, name)
		target, known := keys[name]
		if !known {
			continue
		}
		if err := json.Unmarshal(raw, target); err != nil {
			t.Fatalf("field %s of %q: %v", name, stdout, err)
		}
	}
	wantNames := make([]string, 0, len(keys))
	for name := range keys {
		wantNames = append(wantNames, name)
	}
	slices.Sort(names)
	slices.Sort(wantNames)
	check(t, "fields of the output "+stdout, names, wantNames)
	return decoded
}

func fromRun(t *testing.T, current world, input hookInput) stepVerdict {
	t.Helper()
	response := current.run(t, input)
	switch {
	case response == nil:
		return stepVerdict{Verdict: "pass"}
	case response.HookSpecificOutput.PermissionDecision == "deny":
		return stepVerdict{Verdict: "deny", Reason: response.HookSpecificOutput.PermissionDecisionReason}
	case response.HookSpecificOutput.UpdatedInput != nil:
		updatedInput := response.HookSpecificOutput.UpdatedInput
		return stepVerdict{Verdict: "rewrite", ToolInput: toolInputMap(t, updatedInput), Context: response.HookSpecificOutput.AdditionalContext}
	}
	t.Fatalf("guard.Run answered %+v, expected pass, deny or rewrite", response)
	return stepVerdict{}
}

func toolInputMap(t *testing.T, input *toolInput) map[string]any {
	t.Helper()
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func claudeInput(command, cwd string, background bool) hookInput {
	input := bash(command, cwd, background)
	input.ToolInput.Description = "Run the tests"
	input.ToolInput.Timeout = 120000
	return input
}

func TestStepCodexFullTestRunIsRewrittenToTheForegroundQueue(t *testing.T) {
	_, worktree := listed(t)
	current := newWorld(t)

	got := current.step(t, stepCall("codex", "make test", worktree, false, nil))

	check(t, "verdict", got.Verdict, "rewrite")
	check(t, "tool input", got.ToolInput, map[string]any{"command": fakeHeavy + " make test", "timeout": float64(120000), "description": "Run the tests"})
	check(t, "queue reads", *current.queueCalls, 1)
	if got.Context == "" {
		t.Errorf("the rewrite carries no context for the model")
	}
}

func TestStepCodexRewriteKeepsEveryInputFieldAndAddsNone(t *testing.T) {
	_, worktree := listed(t)
	for name, extra := range map[string]map[string]any{
		"unknown field":   {"workdir": "/abs/elsewhere", "login": true},
		"without timeout": nil,
	} {
		t.Run(name, func(t *testing.T) {
			call := stepCall("codex", "make test", worktree, false, extra)
			want := map[string]any{"command": fakeHeavy + " make test", "description": "Run the tests", "timeout": float64(120000)}
			if name == "without timeout" {
				delete(call["tool_input"].(map[string]any), "timeout")
				delete(want, "timeout")
			}
			for field, value := range extra {
				want[field] = value
			}

			got := newWorld(t).step(t, call)

			check(t, "verdict", got.Verdict, "rewrite")
			check(t, "tool input", got.ToolInput, want)
		})
	}
}

func TestStepCodexForegroundCommandHasNoBackgroundWrapper(t *testing.T) {
	_, worktree := listed(t)

	got := newWorld(t).step(t, stepCall("codex", "make test && echo ok", worktree, false, nil))

	check(t, "verdict", got.Verdict, "rewrite")
	check(t, "command", got.ToolInput["command"], any(fakeHeavy+" make test && echo ok"))
	if command, _ := got.ToolInput["command"].(string); strings.Contains(command, "exit_status") {
		t.Errorf("command %q carries the background wrapper", command)
	}
}

func TestStepClaudeMainSessionRewriteMatchesTodaysGuard(t *testing.T) {
	_, worktree := listed(t)
	for _, background := range []bool{false, true} {
		t.Run(map[bool]string{false: "foreground", true: "background"}[background], func(t *testing.T) {
			current := newWorld(t)
			want := fromRun(t, current, claudeInput("make test", worktree, background))
			check(t, "today's verdict", want.Verdict, "rewrite")

			got := newWorld(t).step(t, stepCall("claude", "make test", worktree, background, nil))

			check(t, "verdict", got.Verdict, "rewrite")
			check(t, "tool input", got.ToolInput, want.ToolInput)
			check(t, "background field", got.ToolInput["run_in_background"], any(true))
			if got.Context == "" {
				t.Errorf("the rewrite carries no context for the model")
			}
		})
	}
}

func TestStepClaudeRewriteKeepsFieldsTheGuardDoesNotKnow(t *testing.T) {
	_, worktree := listed(t)
	want := fromRun(t, newWorld(t), claudeInput("make test", worktree, false)).ToolInput
	want["workdir"] = "/abs/elsewhere"

	got := newWorld(t).step(t, stepCall("claude", "make test", worktree, false, map[string]any{"workdir": "/abs/elsewhere"}))

	check(t, "verdict", got.Verdict, "rewrite")
	check(t, "tool input", got.ToolInput, want)
}

func TestStepClaudeSubagentAndExplicitBackgroundAreRoutedAsToday(t *testing.T) {
	_, worktree := listed(t)
	for _, current := range []struct {
		name       string
		command    string
		background bool
		subagent   bool
		verdict    string
	}{
		{"subagent foreground", "make test", false, true, ""},
		{"subagent background", "make ci 2>&1 | tail -20", true, true, "deny"},
		{"explicit background", "make test", true, false, "rewrite"},
		{"explicit background in a pipe", "make ci 2>&1 | tail -20", true, false, "rewrite"},
		{"background conflict with another hook", "make ci > /tmp/ci.log 2>&1", true, false, "deny"},
	} {
		t.Run(current.name, func(t *testing.T) {
			input, call := claudeInput(current.command, worktree, current.background), stepCall("claude", current.command, worktree, current.background, nil)
			if current.subagent {
				input.AgentID, input.AgentType = "a1b2c3", "test-author"
				asSubagent(call)
			}
			want := fromRun(t, newWorld(t), input)
			if current.verdict != "" {
				check(t, "today's verdict", want.Verdict, current.verdict)
			}

			got := newWorld(t).step(t, call)

			check(t, "verdict", got.Verdict, want.Verdict)
			check(t, "reason", got.Reason, want.Reason)
			check(t, "tool input", got.ToolInput, want.ToolInput)
		})
	}
}

func TestStepClaudeSubagentIsDenied(t *testing.T) {
	_, worktree := listed(t)
	want := fromRun(t, newWorld(t), func() hookInput {
		input := claudeInput("make ci 2>&1 | tail -20", worktree, true)
		input.AgentID, input.AgentType = "a1b2c3", "test-author"
		return input
	}())

	got := newWorld(t).step(t, asSubagent(stepCall("claude", "make ci 2>&1 | tail -20", worktree, true, nil)))

	check(t, "answer", got, stepVerdict{Verdict: "deny", Reason: want.Reason})
	if got.Reason == "" {
		t.Errorf("the denial of a subagent has no reason")
	}
}

func TestStepPassesWhatTheProjectListDoesNotClaim(t *testing.T) {
	main, worktree := checkouts(t)
	projectList(t, main, "make ci")
	projectList(t, worktree, "make ci")
	for _, agent := range []string{"codex", "claude"} {
		t.Run(agent, func(t *testing.T) {
			got := newWorld(t).step(t, stepCall(agent, "make test", worktree, false, nil))

			check(t, "answer", got, stepVerdict{Verdict: "pass"})
		})
	}
}

func TestStepPassesALightCommandWithoutReadingTheQueue(t *testing.T) {
	_, worktree := listed(t)
	for _, agent := range []string{"codex", "claude"} {
		t.Run(agent, func(t *testing.T) {
			current := newWorld(t)
			current.queueError = errors.New("heavy: the queue must stay unread")

			got := current.step(t, stepCall(agent, "git status", worktree, false, nil))

			check(t, "answer", got, stepVerdict{Verdict: "pass"})
			check(t, "queue reads", *current.queueCalls, 0)
		})
	}
}

func TestStepDeniesWithTheReasonOfAQueueFailure(t *testing.T) {
	_, worktree := listed(t)
	for _, agent := range []string{"codex", "claude"} {
		t.Run(agent, func(t *testing.T) {
			current := newWorld(t)
			current.queueError = errors.New("heavy: reading the daemon's hello: EOF")

			got := current.step(t, stepCall(agent, "make test", worktree, false, nil))

			check(t, "answer", got, stepVerdict{Verdict: "deny", Reason: "heavy: reading the daemon's hello: EOF"})
			check(t, "queue reads", *current.queueCalls, 1)
		})
	}
}

func TestStepNeverAnswersInClaudesHookForm(t *testing.T) {
	_, worktree := listed(t)
	for _, agent := range []string{"codex", "claude"} {
		for _, command := range []string{"make test", "git status"} {
			t.Run(agent+" "+command, func(t *testing.T) {
				data, err := json.Marshal(stepCall(agent, command, worktree, false, nil))
				if err != nil {
					t.Fatal(err)
				}
				var stdout bytes.Buffer
				if err := guard.Step(bytes.NewReader(data), &stdout, newWorld(t).dependencies(t)); err != nil {
					t.Fatalf("guard.Step failed: %v", err)
				}

				if strings.Contains(stdout.String(), "hookSpecificOutput") || !strings.HasPrefix(stdout.String(), `{"verdict":"`) {
					t.Errorf("output %q is not a step verdict", stdout.String())
				}
			})
		}
	}
}

func TestStepHooksJSONHasNoBashHookButKeepsStopAndSessionStart(t *testing.T) {
	data, err := os.ReadFile("../../hooks/hooks.json")
	if err != nil {
		t.Fatalf("reading hooks.json: %v", err)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Args []string `json:"args"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("parsing hooks.json: %v", err)
	}

	var preToolUse, modes []string
	for _, entry := range file.Hooks["PreToolUse"] {
		preToolUse = append(preToolUse, entry.Matcher)
		for _, hook := range entry.Hooks {
			modes = append(modes, hook.Args[len(hook.Args)-1])
		}
	}
	var sessionStart []string
	for _, entry := range file.Hooks["SessionStart"] {
		for _, hook := range entry.Hooks {
			sessionStart = append(sessionStart, hook.Args[len(hook.Args)-1])
		}
	}

	check(t, "PreToolUse matchers", preToolUse, []string{"TaskStop|KillShell"})
	check(t, "PreToolUse modes", modes, []string{"stop"})
	check(t, "SessionStart modes", sessionStart, []string{"session-start"})
}

func TestStepSessionStartWritesTheOwnerMarkerOfTheSession(t *testing.T) {
	home := testkit.Home(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "shims"), 0o755); err != nil {
		t.Fatal(err)
	}
	deps := sessionstart.Dependencies{
		Alive: func(int) bool { return true }, EnvFile: filepath.Join(t.TempDir(), "env.sh"), Root: root,
		StateDirectory: testkit.StateDir(t), ClaudePID: 4242, Now: func() time.Time { return now },
	}
	input := `{"session_id": "s1", "hook_event_name": "SessionStart", "source": "startup", "cwd": "` + t.TempDir() + `"}`
	var stdout, stderr bytes.Buffer

	status := sessionstart.Run(strings.NewReader(input), &stdout, &stderr, deps)

	marker := filepath.Join(home, ".cache", "heavy", "owner", "s1")
	content, err := os.ReadFile(marker)
	check(t, "status and stdout", []any{status, stdout.String()}, []any{0, ""})
	if err != nil {
		t.Fatalf("reading the owner marker %s: %v", marker, err)
	}
	check(t, "marker content", string(content), "")
	entries, err := os.ReadDir(filepath.Dir(marker))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !reflect.DeepEqual(names, []string{"s1"}) {
		t.Errorf("owner markers %v, want only s1", names)
	}
}
