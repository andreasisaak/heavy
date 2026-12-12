package herdr

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/andreasisaak/heavy/internal/protocol"
)

type agentEntry struct {
	PaneID string            `json:"pane_id"`
	Cwd    string            `json:"cwd"`
	Tokens map[string]string `json:"tokens"`
}

type agentListing struct {
	Result *struct {
		Agents []agentEntry `json:"agents"`
	} `json:"result"`
}

func agents(herdr string) ([]agentEntry, error) {
	output, err := call(herdr, "agent", "list")
	if err != nil {
		return nil, fmt.Errorf("heavy: %w", err)
	}
	var listing agentListing
	if err := json.Unmarshal(output, &listing); err != nil || listing.Result == nil {
		return nil, fmt.Errorf(`heavy: herdr agent list: expected {"result": {"agents": [...]}}, got %s`, strings.TrimSpace(string(output)))
	}
	return listing.Result.Agents, nil
}

func belongs(run protocol.RunStatus, pane, cwd string, checkout bool) bool {
	if run.Pane != "" {
		return run.Pane == pane
	}
	return cwd != "" && (run.Directory == cwd || checkout && strings.HasPrefix(run.Directory, cwd+"/"))
}

func isCheckout(directory string) (bool, error) {
	if directory == "" {
		return false, nil
	}
	_, err := os.Stat(filepath.Join(directory, ".git"))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return false, nil
	}
	return false, fmt.Errorf("heavy: checking for a git checkout in %s: %w", directory, err)
}
