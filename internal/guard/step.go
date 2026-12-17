package guard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// stepInput is the whole call the hook dispatcher hands heavy, for Claude Code and Codex alike.
type stepInput struct {
	Agent      string          `json:"agent"`
	ToolName   string          `json:"tool_name"`
	ToolInput  json.RawMessage `json:"tool_input"`
	Cwd        string          `json:"cwd"`
	SessionID  string          `json:"session_id"`
	AgentID    json.RawMessage `json:"agent_id"`
	AgentType  *string         `json:"agent_type"`
	Background bool            `json:"background"`
}

// stepAnswer is heavy's verdict for the dispatcher: pass, rewrite with the whole new tool input, or deny.
type stepAnswer struct {
	Verdict   string                     `json:"verdict"`
	ToolInput map[string]json.RawMessage `json:"tool_input,omitempty"`
	Context   string                     `json:"context,omitempty"`
	Reason    string                     `json:"reason,omitempty"`
}

const stepInputForm = `a JSON object with "agent" ("claude" or "codex"), a string "tool_name", a "tool_input" object, a string "cwd", "session_id", "agent_id", "agent_type" and a boolean "background"`

// Step answers one call of the hook dispatcher with a typed verdict; an error of heavy becomes a deny.
func Step(stdin io.Reader, stdout io.Writer, deps Dependencies) error {
	verdict, err := step(stdin, deps)
	if err != nil {
		verdict = stepAnswer{Verdict: "deny", Reason: err.Error()}
	}
	return writeStep(stdout, verdict)
}

// StepDenial writes a deny verdict, for a heavy that cannot judge the call.
func StepDenial(stdout io.Writer, reason string) error {
	return writeStep(stdout, stepAnswer{Verdict: "deny", Reason: reason})
}

func writeStep(stdout io.Writer, verdict stepAnswer) error {
	encoded, err := json.Marshal(verdict)
	if err != nil {
		return fmt.Errorf("heavy: encoding the step answer %+v: %w", verdict, err)
	}
	_, err = stdout.Write(append(encoded, '\n'))
	return err
}

func step(stdin io.Reader, deps Dependencies) (stepAnswer, error) {
	if err := regenerateHerdrPluginAfterReload(deps); err != nil {
		return stepAnswer{}, err
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return stepAnswer{}, fmt.Errorf("heavy: reading the step input from stdin: %w", err)
	}
	var call stepInput
	if !isObject(data) || json.Unmarshal(data, &call) != nil || (call.Agent != "claude" && call.Agent != "codex") || call.ToolName == "" {
		return stepAnswer{}, fmt.Errorf("heavy: step input: expected %s, got %s", stepInputForm, shown(data))
	}
	if call.ToolName != "Bash" {
		return stepAnswer{Verdict: "pass"}, nil
	}
	input := hookInput{ToolName: call.ToolName, ToolInput: call.ToolInput, Cwd: call.Cwd, SessionID: call.SessionID, AgentType: call.AgentType, raw: data}
	if trimmed := bytes.TrimSpace(call.AgentID); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		input.AgentID = call.AgentID
	}
	tool, err := input.bashInput()
	if err != nil {
		return stepAnswer{}, err
	}
	codex := call.Agent == "codex"
	tool.background, tool.foreground = call.Background && !codex, codex
	response, err := judge(input, tool, deps)
	if err != nil {
		return stepAnswer{}, err
	}
	switch {
	case response == nil:
		return stepAnswer{Verdict: "pass"}, nil
	case response.HookSpecificOutput.PermissionDecision == "deny":
		return stepAnswer{Verdict: "deny", Reason: response.HookSpecificOutput.PermissionDecisionReason}, nil
	case response.HookSpecificOutput.UpdatedInput != nil:
		return stepAnswer{Verdict: "rewrite", ToolInput: response.HookSpecificOutput.UpdatedInput, Context: response.HookSpecificOutput.AdditionalContext}, nil
	}
	return stepAnswer{Verdict: "pass"}, nil
}
