package guard

import (
	"bytes"
	"encoding/json"
	"fmt"
)

const hookInputForm = `a JSON object with a string "tool_name", and for Bash a string "cwd" and a "tool_input" object with a string "command"`

type hookInput struct {
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
	Cwd       string          `json:"cwd"`
	SessionID string          `json:"session_id"`
	AgentID   json.RawMessage `json:"agent_id"`
	AgentType *string         `json:"agent_type"`
	raw       []byte
}

type toolInput struct {
	fields     map[string]json.RawMessage
	command    string
	background bool
	// foreground keeps a queued run in the foreground with no field of Claude's added: Codex waits for a long command.
	foreground bool
}

func decodeHookInput(data []byte) (hookInput, error) {
	var input hookInput
	if !isObject(data) || json.Unmarshal(data, &input) != nil || input.ToolName == "" {
		return hookInput{}, inputError(data)
	}
	input.raw = data
	return input, nil
}

func (h hookInput) bashInput() (toolInput, error) {
	var fields map[string]json.RawMessage
	if h.Cwd == "" || !isObject(h.ToolInput) || json.Unmarshal(h.ToolInput, &fields) != nil {
		return toolInput{}, inputError(h.raw)
	}
	var command string
	if raw, found := fields["command"]; !found || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`)) || json.Unmarshal(raw, &command) != nil {
		return toolInput{}, inputError(h.raw)
	}
	background := false
	if raw, found := fields["run_in_background"]; found {
		background = bytes.Equal(bytes.TrimSpace(raw), []byte("true"))
	}
	return toolInput{fields: fields, command: command, background: background}, nil
}

func (h hookInput) subagent() bool {
	return len(h.AgentID) > 0
}

func (h hookInput) session() (string, error) {
	if h.SessionID == "" {
		return "", fmt.Errorf(`heavy: hook input: expected a string "session_id" to find the session's own runs, got %s`, shown(h.raw))
	}
	return h.SessionID, nil
}

// Claude Code stops a background call after 30 minutes without a timeout and lowers a longer one to the limit of the
// session; this is the longest it allows, in milliseconds.
const backgroundLimit = "7200000"

func (t toolInput) updated(command string) (map[string]json.RawMessage, error) {
	encoded, err := encode(command)
	if err != nil {
		return nil, err
	}
	fields := make(map[string]json.RawMessage, len(t.fields)+2)
	for name, value := range t.fields {
		fields[name] = value
	}
	fields["command"] = encoded
	if !t.foreground {
		fields["run_in_background"] = json.RawMessage("true")
		fields["timeout"] = json.RawMessage(backgroundLimit)
	}
	return fields, nil
}

func isObject(data []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(data), []byte("{"))
}

func inputError(data []byte) error {
	return fmt.Errorf("heavy: hook input: expected %s, got %s", hookInputForm, shown(data))
}

func shown(data []byte) string {
	var buffer bytes.Buffer
	if err := json.Compact(&buffer, data); err != nil {
		return fmt.Sprintf("invalid JSON (%v): %s", err, data)
	}
	return buffer.String()
}
