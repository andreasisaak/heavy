package sessionstart

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/andreasisaak/heavy/internal/current"
	"github.com/andreasisaak/heavy/internal/herdr"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/sessions"
	"github.com/andreasisaak/heavy/internal/shell"
)

type Dependencies struct {
	EnvFile        string
	Root           string
	StateDirectory string
	ClaudePID      int
	Alive          func(pid int) bool
	Now            func() time.Time
	HerdrPlugin    herdr.Plugin
}

type input struct {
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
}

func Run(stdin io.Reader, stdout, stderr io.Writer, deps Dependencies) int {
	raw, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "heavy: reading the SessionStart input: %v\n", err)
		return 1
	}
	var start input
	if err := json.Unmarshal(raw, &start); err != nil || start.SessionID == "" {
		fmt.Fprintf(stderr, "heavy: expected a session_id in the SessionStart input, got %s\n", strings.TrimSpace(string(raw)))
		return 1
	}
	if err := writeEnvironment(start, deps, stderr); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := writeOwnerMarker(start.SessionID); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	retired := retireEarlierShims(deps, stderr)
	pointed := current.Point(deps.StateDirectory, deps.Root, true)
	if pointed != nil {
		fmt.Fprintln(stderr, pointed)
	}
	if err := register(start, deps); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if pointed != nil || !retired {
		return 1
	}
	kept := func(pid int) bool { return pid == deps.ClaudePID || deps.Alive(pid) }
	if _, err := sessions.Prune(deps.StateDirectory, kept); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if deps.HerdrPlugin.Data == "" {
		fmt.Fprintln(stderr, "heavy: CLAUDE_PLUGIN_DATA is not set, so the herdr plugin is not generated")
		return 0
	}
	if err := deps.HerdrPlugin.Generate(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// OwnerFolder holds one marker per Claude session whose heavy runs as a step of the hook dispatcher, relative to the
// home folder: the dispatcher calls heavy only for a session with that marker, so a session that still has heavy's own
// PreToolUse hook is not queued twice.
const OwnerFolder = ".cache/heavy/owner"

func writeOwnerMarker(session string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("heavy: finding the home folder for the owner marker of session %s: %w", session, err)
	}
	if strings.ContainsAny(session, "/\x00") {
		return fmt.Errorf("heavy: session id %q holds a slash or NUL, expected a plain name for the owner marker", session)
	}
	folder := filepath.Join(home, OwnerFolder)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("heavy: creating the owner folder %s: %w", folder, err)
	}
	path := filepath.Join(folder, session)
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return fmt.Errorf("heavy: writing the owner marker %s: %w", path, err)
	}
	return nil
}

func writeEnvironment(start input, deps Dependencies, stderr io.Writer) error {
	if deps.EnvFile == "" {
		fmt.Fprintln(stderr, "heavy: CLAUDE_ENV_FILE is not set, so the shims stay off PATH and only the PreToolUse hook queues heavy calls")
		return nil
	}
	shims := shell.Quote(current.Shims(deps.StateDirectory))
	lines := fmt.Sprintf("case \"$PATH\" in %s:*) ;; *) export PATH=%s:\"$PATH\" ;; esac\nexport HEAVY_SESSION=%s\n", shims, shims, shell.Quote(start.SessionID))
	file, err := os.OpenFile(deps.EnvFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("heavy: opening CLAUDE_ENV_FILE %s: %w", deps.EnvFile, err)
	}
	defer file.Close()
	if _, err := file.WriteString(lines); err != nil {
		return fmt.Errorf("heavy: writing CLAUDE_ENV_FILE %s: %w", deps.EnvFile, err)
	}
	return nil
}

func register(start input, deps Dependencies) error {
	checkout := start.Cwd
	if found, inside, err := lists.FindCheckout(start.Cwd); err != nil {
		return err
	} else if inside {
		checkout = found.Main
	}
	return sessions.Write(deps.StateDirectory, deps.ClaudePID, sessions.Registration{SessionID: start.SessionID, Cwd: start.Cwd, Checkout: checkout, Time: deps.Now().Unix()})
}
