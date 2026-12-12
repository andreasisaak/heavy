package shim

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/detect"
)

type Call struct {
	Program     string
	Arguments   []string
	Binary      string
	Directory   string
	Environment []string
	Connect     func() (daemon.ConnectOptions, error)
	Stderr      io.Writer
}

type target struct {
	path string
	argv []string
	note string
}

func Run(call Call) int {
	environment := variables(call.Environment)
	returned := handedBack(environment[passNoteVariable], os.Getpid(), call.Program)
	real, found := detect.RealProgramExcept(call.Program, environment["PATH"], returned)
	if !found {
		shims := filepath.Join(filepath.Dir(filepath.Dir(call.Binary)), "shims")
		if len(returned) > 0 {
			fmt.Fprintf(call.Stderr, "heavy: every %s on PATH outside the heavy shims (%s) handed the call back to them: %s\n",
				call.Program, shims, strings.Join(returned, ", "))
			return 127
		}
		fmt.Fprintf(call.Stderr, "heavy: found no %s on PATH outside the heavy shims (%s)\n", call.Program, shims)
		return 127
	}
	next, err := choose(call, real, environment)
	if err != nil {
		fmt.Fprintln(call.Stderr, err)
		return 1
	}
	fmt.Fprint(call.Stderr, next.note)
	environmentOfNext := call.Environment
	if next.path == real {
		environmentOfNext = withPassNote(call.Environment, passNote{process: os.Getpid(), program: call.Program, realPrograms: append(returned, real)})
	}
	err = syscall.Exec(next.path, next.argv, environmentOfNext)
	fmt.Fprintf(call.Stderr, "heavy: starting %s failed: %v\n", next.path, err)
	if errors.Is(err, syscall.ENOENT) {
		return 127
	}
	return 126
}

func choose(call Call, real string, environment map[string]string) (target, error) {
	passOn := target{path: real, argv: append([]string{real}, call.Arguments...)}
	if (call.Program == "docker" && !dockerMayBeHeavy(call.Arguments)) || onlyInformational(call.Arguments) {
		return passOn, nil
	}
	if id := environment["HEAVY_RUN"]; id != "" {
		run, active, reached, err := activeRun(call.Connect, id)
		if err != nil {
			return target{}, err
		}
		if !reached {
			return passOn, nil
		}
		if active {
			if call.Program == "docker" {
				passOn.argv = append([]string{real}, carryRun(call.Arguments, id, run.Budget)...)
			}
			return passOn, nil
		}
	}
	match, heavy, err := verdictWithoutListWarnings(call, environment)
	if err != nil {
		return target{}, err
	}
	if !heavy {
		return passOn, nil
	}
	return target{
		path: call.Binary,
		argv: append([]string{call.Binary, "--directory", match.Directory, call.Program}, call.Arguments...),
		note: fmt.Sprintf("heavy: `%s` is heavy and reached %s without the queue, so it waits here in the machine-wide queue. "+
			"Start heavy calls with run_in_background, then the hook queues them up front.\n", match.Text, call.Program),
	}, nil
}

func variables(environment []string) map[string]string {
	found := make(map[string]string, len(environment))
	for _, entry := range environment {
		name, value, _ := strings.Cut(entry, "=")
		if _, seen := found[name]; !seen {
			found[name] = value
		}
	}
	return found
}
