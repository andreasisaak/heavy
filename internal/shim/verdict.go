package shim

import (
	"log/slog"

	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/shell"
)

func verdictWithoutListWarnings(call Call, environment map[string]string) (detect.Match, bool, error) {
	path, err := lists.PersonalPath()
	if err != nil {
		return detect.Match{}, false, err
	}
	personal := lists.LoadPersonal(path)
	logger := slog.New(slog.NewTextHandler(call.Stderr, &slog.HandlerOptions{ReplaceAttr: withoutTime}))
	detector := detect.NewDetector(personal, detect.ContainerLookup(environment["PATH"], logger), environment)
	found, err := detector.Heavy(shell.FromArgv(append([]string{call.Program}, call.Arguments...)), call.Directory)
	if err != nil || len(found) == 0 {
		return detect.Match{}, false, err
	}
	return found[0], true, nil
}

func withoutTime(groups []string, attribute slog.Attr) slog.Attr {
	if len(groups) == 0 && attribute.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return attribute
}
