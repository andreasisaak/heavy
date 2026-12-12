package helper

import (
	"errors"
	"io/fs"
)

type Mode int

const (
	AsRootInTheDockerVM Mode = iota
	AsTheUserOfTheDaemon
)

// Rootless docker runs the non-root users of a container under subordinate user ids, so their processes are
// unreadable to the user of the daemon, as are the processes of other users.
func (mode Mode) outOfReach(err error) bool {
	return mode == AsTheUserOfTheDaemon && errors.Is(err, fs.ErrPermission)
}

func (mode Mode) coveredByTheProcessGroupOfTheRun(process Process) bool {
	return mode == AsTheUserOfTheDaemon && process.Container == ""
}
