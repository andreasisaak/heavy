package guard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
)

type answer struct {
	HookSpecificOutput output `json:"hookSpecificOutput"`
}

type output struct {
	HookEventName            string                     `json:"hookEventName"`
	PermissionDecision       string                     `json:"permissionDecision,omitempty"`
	PermissionDecisionReason string                     `json:"permissionDecisionReason,omitempty"`
	UpdatedInput             map[string]json.RawMessage `json:"updatedInput,omitempty"`
	AdditionalContext        string                     `json:"additionalContext,omitempty"`
}

func denial(reason string) *answer {
	return &answer{output{HookEventName: "PreToolUse", PermissionDecision: "deny", PermissionDecisionReason: reason}}
}

func rewrite(tool toolInput, command, how string, targets []string, session string, deps Dependencies) (*answer, error) {
	if !tool.background && !tool.foreground {
		body := terminated(command)
		if !strings.HasSuffix(body, "\n") {
			body += " "
		}
		command = "{ " + body + `}; exit_status=$?; echo "heavy $exit_status"; exit $exit_status`
		how += sentToBackground[how]
	}
	status, err := deps.Queue()
	if err != nil {
		return nil, err
	}
	fields, err := tool.updated(command)
	if err != nil {
		return nil, err
	}

	if tool.foreground {
		return &answer{output{HookEventName: "PreToolUse", UpdatedInput: fields,
			AdditionalContext: fmt.Sprintf(foregroundContextText, targetList(targets), how, queueStatus(status, deps.Now()), command)}}, nil
	}
	context := fmt.Sprintf(contextText, targetList(targets), how, queueStatus(status, deps.Now()), command)
	if session != "" && !slices.Contains(status.Monitors, session) {
		context += noMonitorNote + monitorCommand(session)
	}
	return &answer{output{HookEventName: "PreToolUse", UpdatedInput: fields, AdditionalContext: context}}, nil
}

func terminated(command string) string {
	if mayHoldCommentOrHeredoc(command) {
		return strings.TrimRightFunc(command, unicode.IsSpace) + "\n"
	}
	list := withoutTrailingSemicolons(command)
	if sentToBackgroundByTheShell(list) {
		return list
	}
	return list + ";"
}

// A `;` behind a comment or behind the end of a heredoc would become part of them.
func mayHoldCommentOrHeredoc(command string) bool {
	return strings.ContainsAny(command, "\n#")
}

func withoutTrailingSemicolons(command string) string {
	return strings.TrimRightFunc(strings.TrimRight(strings.TrimRightFunc(command, unicode.IsSpace), ";"), unicode.IsSpace)
}

func sentToBackgroundByTheShell(list string) bool {
	return strings.HasSuffix(list, "&") && !strings.HasSuffix(list, "&&")
}

func warned(response *answer, warnings []string) *answer {
	if len(warnings) == 0 || response == nil || response.HookSpecificOutput.AdditionalContext == "" {
		return response
	}
	response.HookSpecificOutput.AdditionalContext += " heavy read a list only in part: " + strings.Join(warnings, "; ") + "."
	return response
}

func noting(response *answer, removed []string) *answer {
	if len(removed) == 0 || response == nil || response.HookSpecificOutput.AdditionalContext == "" {
		return response
	}
	response.HookSpecificOutput.AdditionalContext += fmt.Sprintf(filtersNote, targetList(removed))
	return response
}

func targetList(texts []string) string {
	var quoted []string
	seen := map[string]bool{}
	for _, text := range texts {
		if !seen[text] {
			seen[text] = true
			quoted = append(quoted, "`"+text+"`")
		}
	}
	return strings.Join(quoted, ", ")
}

func encode[T string | answer](value T) (json.RawMessage, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("heavy: encoding the hook answer: %w", err)
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), nil
}

func write(stdout io.Writer, response answer) error {
	encoded, err := encode(response)
	if err != nil {
		return err
	}
	if _, err := stdout.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("heavy: writing the hook answer: %w", err)
	}
	return nil
}
