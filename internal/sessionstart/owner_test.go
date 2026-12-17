package sessionstart_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreasisaak/heavy/internal/testkit"
)

func TestAnEnvFileThatCannotBeWrittenStillLeavesTheOwnerMarker(t *testing.T) {
	home := testkit.Home(t)
	status, _, stderr, _ := hook(t, strings.Replace(sessionStart, "%s", t.TempDir(), 1), filepath.Join(t.TempDir(), "missing", "env.sh"))
	if status != 1 || !strings.Contains(stderr, "CLAUDE_ENV_FILE") {
		t.Fatalf("status %d, stderr %q: want 1 naming CLAUDE_ENV_FILE", status, stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".cache", "heavy", "owner", "5968af83-2137-45a0-b3d2-6d3a974c6814")); err != nil {
		t.Fatalf("owner marker after the failed env file: %v, want it written, so the dispatcher still runs heavy's step", err)
	}
}
