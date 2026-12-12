package guard

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/shell"
)

func route(current call, found []detect.Match, runs []startedRun, tool toolInput, input hookInput, deps Dependencies) (*answer, error) {
	if len(found) == 0 {
		return startedHeavy(current, runs, tool, input, deps)
	}
	placed, hidden := placement(current.script, found)
	all := append(slices.Clone(placed), hidden...)
	if tool.background {
		if cause := conflictingForm(current, input.Cwd); cause != "" {
			return conflictDenial(texts(all), all[0].Text, cause), nil
		}
	}
	others := otherWork(current.script, found[0])
	switch queueingOf(hidden, texts(all), others) {
	case refuseMixedCall:
		return denial(fmt.Sprintf(mixedReason, targetList(others), targetList(texts(all)), targetList(texts(all)))), nil
	case queueWholeCallInOneHold:
		return rewrite(tool, whole(current.source, all[0], input.Cwd, deps.Heavy, input.AgentType), howWhole, texts(all), input.SessionID, deps)
	default:
		return rewrite(tool, inFront(current, placed, deps.Heavy, input.AgentType), howInFront, texts(placed), input.SessionID, deps)
	}
}

func placement(script shell.Script, found []detect.Match) (placed, hidden []detect.Match) {
	placedIndex := map[int]bool{}
	for _, match := range found {
		if placeable(script.Commands[match.Index]) {
			placed = append(placed, match)
			placedIndex[match.Index] = true
		}
	}
	for _, match := range found {
		if !placedIndex[match.Index] && !descendsFrom(script, match.Index, placedIndex) {
			hidden = append(hidden, match)
		}
	}
	return placed, hidden
}

func inFront(current call, placed []detect.Match, heavy string, agent *string) string {
	ordered := slices.Clone(placed)
	sort.Slice(ordered, func(left, right int) bool {
		return current.script.Commands[ordered[left].Index].Offset > current.script.Commands[ordered[right].Index].Offset
	})
	rewritten := current.source
	for _, match := range ordered {
		offset := current.script.Commands[match.Index].Offset
		option := ""
		if match.Directory != match.ShellDirectory {
			option = " --directory " + shell.Quote(match.Directory)
		}
		rewritten = rewritten[:offset] + shell.Quote(heavy) + option + agentOption(agent) + " " + rewritten[offset:]
	}
	return rewritten
}

func whole(command string, first detect.Match, cwd, heavy string, agent *string) string {
	option := ""
	if first.Directory != cwd {
		option = " --directory " + shell.Quote(first.Directory)
	}
	return shell.Quote(heavy) + option + agentOption(agent) + " " + wholeShell + " " + shell.Quote(command)
}

func agentOption(agent *string) string {
	if agent == nil {
		return ""
	}
	return " --agent " + shell.Quote(*agent)
}

func texts(found []detect.Match) []string {
	matched := make([]string, 0, len(found))
	for _, match := range found {
		matched = append(matched, match.Text)
	}
	return matched
}

func distinct(words []string) []string {
	var kept []string
	for _, word := range words {
		if !slices.Contains(kept, word) {
			kept = append(kept, word)
		}
	}
	return kept
}

func conflictDenial(targets []string, example, cause string) *answer {
	return denial(fmt.Sprintf(conflictReason, targetList(targets), cause, example, strings.Fields(example)[0]))
}
