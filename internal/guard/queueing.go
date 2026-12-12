package guard

import (
	"path/filepath"
	"strings"

	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/shell"
)

type queueing int

const (
	queueEachHeavyCommand queueing = iota
	queueWholeCallInOneHold
	refuseMixedCall
)

func queueingOf(unplaceable []detect.Match, heavyCommands, workBefore []string) queueing {
	switch {
	case len(unplaceable) > 0 && len(workBefore) > 0:
		return refuseMixedCall
	case len(unplaceable) > 0:
		return queueWholeCallInOneHold
	case len(workBefore) == 0 && len(distinct(heavyCommands)) > 1:
		return queueWholeCallInOneHold
	default:
		return queueEachHeavyCommand
	}
}

var gluePrograms = map[string]bool{
	"cd": true, "set": true, "export": true, "echo": true, "printf": true, "true": true, "false": true, "exit": true,
	"test": true, "[": true, "[[": true, ":": true, "break": true, "continue": true, "wait": true, "tee": true,
	"tail": true, "head": true, "grep": true, "wc": true, "cat": true, "sleep": true, "date": true, "pwd": true,
}

func otherWork(script shell.Script, firstHeavy detect.Match) []string {
	var names []string
	for _, command := range script.Commands[:firstHeavy.Index] {
		words := command.Argv
		if gluePrograms[filepath.Base(words[0])] || namesNoProgram(words[0]) {
			continue
		}
		name := filepath.Base(words[0])
		if len(words) > 1 && !strings.HasPrefix(words[1], "-") {
			name += " " + words[1]
		}
		names = append(names, name)
	}
	return distinct(names)
}

func namesNoProgram(programWord string) bool {
	return strings.Contains(programWord, "`") || strings.Contains(programWord, "$(")
}
