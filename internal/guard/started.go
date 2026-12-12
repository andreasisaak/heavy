package guard

import (
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/andreasisaak/heavy/internal/shell"
)

type startedRun struct {
	index int
	words []string
}

func heavyRuns(script shell.Script) []startedRun {
	var runs []startedRun
	for index, command := range script.Commands {
		if words := heavyRun(command.Argv); words != nil {
			runs = append(runs, startedRun{index: index, words: words})
		}
	}
	return runs
}

func heavyRun(argv []string) []string {
	if len(argv) == 0 || !isHeavy(argv[0]) {
		return nil
	}
	rest := argv[1:]
	for len(rest) > 0 && valueOptions[rest[0]] {
		rest = rest[min(2, len(rest)):]
	}
	if len(rest) == 0 || strings.HasPrefix(rest[0], "--") || noRunWords[rest[0]] {
		return nil
	}
	return rest
}

func isHeavy(program string) bool {
	return filepath.Base(program) == "heavy"
}

func runTexts(runs []startedRun) []string {
	joined := make([]string, 0, len(runs))
	for _, run := range runs {
		joined = append(joined, strings.Join(run.words, " "))
	}
	return joined
}

func startedHeavy(current call, runs []startedRun, tool toolInput, input hookInput, deps Dependencies) (*answer, error) {
	if len(runs) == 0 {
		return nil, nil
	}
	targets := runTexts(runs)
	if tool.background {
		if cause := conflictingForm(current, input.Cwd); cause != "" {
			return conflictDenial(targets, "heavy "+targets[0], cause), nil
		}
	}
	named := current.source
	if input.AgentType != nil {
		named = nameAgent(current, runs, *input.AgentType)
	}
	return rewrite(tool, named, howDirect, targets, input.SessionID, deps)
}

func nameAgent(current call, runs []startedRun, agent string) string {
	var ends []int
	for _, run := range runs {
		command := current.script.Commands[run.index]
		if !placeable(command) || slices.Contains(command.Raw, "--agent") {
			continue
		}
		expression := callAt(current.file, command.Offset)
		program := expression.Args[len(expression.Args)-len(command.Argv)]
		ends = append(ends, int(program.End().Offset()))
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ends)))
	named := current.source
	for _, end := range ends {
		named = named[:end] + " --agent " + shell.Quote(agent) + named[end:]
	}
	return named
}
