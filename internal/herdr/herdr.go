package herdr

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const source = "heavy-queue"

func call(herdr string, arguments ...string) ([]byte, error) {
	command := exec.Command(herdr, arguments...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s failed: %w: %s", herdr, strings.Join(arguments, " "), err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}
