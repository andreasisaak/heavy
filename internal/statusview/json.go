package statusview

import (
	"encoding/json"
	"fmt"

	"github.com/andreasisaak/heavy/internal/protocol"
)

func JSON(runs []protocol.RunStatus) (string, error) {
	if runs == nil {
		runs = []protocol.RunStatus{}
	}
	data, err := json.MarshalIndent(runs, "", "  ")
	if err != nil {
		return "", fmt.Errorf("heavy: encoding the queue: %w", err)
	}
	return string(data) + "\n", nil
}
