package foreign

import (
	"fmt"

	"github.com/andreasisaak/heavy/internal/platform"
	"github.com/andreasisaak/heavy/internal/shell"
)

func noticeLine(vmAvailableBytes int64, container Container, rssBytes int64) string {
	return fmt.Sprintf("heavy: memory is low (%s %s GiB free); %s of this repository uses %s GiB. If you do not need it now: %s",
		platform.Docker, gibibytes(vmAvailableBytes), container.Name, gibibytes(rssBytes), stopHint(container))
}

func stopHint(container Container) string {
	if container.Service == "" {
		return "docker stop " + container.Name
	}
	return "docker compose --project-directory " + shell.Quote(container.WorkingDirectory) + " stop " + container.Service
}

func gibibytes(bytes int64) string {
	return fmt.Sprintf("%.1f", float64(bytes)/(1<<30))
}
