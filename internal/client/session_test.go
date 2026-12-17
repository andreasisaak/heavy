package client

import "testing"

func TestACodexCommandIsQueuedUnderItsThreadAndNotAnInheritedSession(t *testing.T) {
	t.Setenv("HEAVY_SESSION", "session-inherited")
	t.Setenv("CODEX_THREAD_ID", "01a27f7d-4e01-70e0-82b4-9b58eacaf851")
	if got := sessionOf(); got != "01a27f7d-4e01-70e0-82b4-9b58eacaf851" {
		t.Fatalf("session %q, want the Codex thread that runs the command", got)
	}
}

func TestAClaudeCommandIsQueuedUnderTheSessionOfItsEnvFile(t *testing.T) {
	t.Setenv("HEAVY_SESSION", "session-claude")
	t.Setenv("CODEX_THREAD_ID", "")
	if got := sessionOf(); got != "session-claude" {
		t.Fatalf("session %q, want session-claude", got)
	}
}
