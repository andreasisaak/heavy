package guard

import (
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/herdr"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/protocol"
)

type Dependencies struct {
	Heavy        string
	PersonalList string
	Queue        func() (protocol.Status, error)
	Container    detect.ContainerDirectory
	Now          func() time.Time
	Log          *slog.Logger
	HerdrPlugin  herdr.Plugin
}

func Run(stdin io.Reader, stdout io.Writer, deps Dependencies) error {
	response, err := respond(stdin, deps)
	if err != nil {
		response = denial(err.Error())
	}
	if response == nil {
		return nil
	}
	return write(stdout, *response)
}

func Deny(stdout io.Writer, reason string) error {
	return write(stdout, *denial(reason))
}

func respond(stdin io.Reader, deps Dependencies) (*answer, error) {
	if err := regenerateHerdrPluginAfterReload(deps); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(stdin)
	if err != nil {
		return nil, fmt.Errorf("heavy: reading the hook input from stdin: %w", err)
	}
	input, err := decodeHookInput(data)
	if err != nil || input.ToolName != "Bash" {
		return nil, err
	}
	tool, err := input.bashInput()
	if err != nil {
		return nil, err
	}
	return judge(input, tool, deps)
}

// judge is the verdict on one Bash call, as a hook answer in Claude's form; nil lets the call run unchanged.
func judge(input hookInput, tool toolInput, deps Dependencies) (*answer, error) {
	current, err := parseCall(tool.command)
	if err != nil {
		deps.Log.Warn("the call is no valid Bash, so the guard lets it run for Bash to report", "error", err.Error())
		return nil, nil
	}
	personal := lists.LoadPersonal(deps.PersonalList)
	detector := detect.NewDetector(personal, deps.Container, nil)
	found, err := detector.Heavy(current.script, input.Cwd)
	if err != nil {
		return nil, err
	}
	warnings := append(personal.Warnings, detector.Warnings()...)
	for _, warning := range warnings {
		deps.Log.Warn("a list holds something heavy does not use", "warning", warning)
	}
	runs := heavyRuns(current.script)
	if len(found) == 0 && len(runs) == 0 {
		return poll(current.script, input, deps)
	}
	if input.subagent() {
		return denial(fmt.Sprintf(subagentReason, targetList(append(texts(found), runTexts(runs)...)))), nil
	}
	stripped, removed := stripFilters(current, heavyAt(current, found, runs))
	if len(removed) > 0 {
		if current, err = parseCall(stripped); err != nil {
			return nil, fmt.Errorf("heavy: the call without its output filters is no valid Bash, a bug of the guard: %q: %w", stripped, err)
		}
		if found, err = detector.Heavy(current.script, input.Cwd); err != nil {
			return nil, err
		}
		runs = heavyRuns(current.script)
	}
	response, err := route(current, found, runs, tool, input, deps)
	if err != nil {
		return nil, err
	}
	return warned(noting(response, removed), warnings), nil
}

func heavyAt(current call, found []detect.Match, runs []startedRun) func(start, end int) bool {
	var offsets []int
	for _, match := range found {
		offsets = append(offsets, rootOffset(current.script, match.Index))
	}
	for _, run := range runs {
		offsets = append(offsets, rootOffset(current.script, run.index))
	}
	return func(start, end int) bool {
		for _, offset := range offsets {
			if offset >= start && offset < end {
				return true
			}
		}
		return false
	}
}

func regenerateHerdrPluginAfterReload(deps Dependencies) error {
	if deps.HerdrPlugin.Data == "" {
		return nil
	}
	return deps.HerdrPlugin.Generate()
}
