package lists

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Switch struct {
	Enabled  bool
	Commands []Entry
}

type Personal struct {
	Projects map[string]Switch
	Load     Load
	Warnings []string
	Broken   bool
}

func PersonalPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", failure("finding the home directory for the personal list: %v", err)
	}
	return filepath.Join(home, ".config", "heavy", "config.json"), nil
}

func LoadPersonal(path string) Personal {
	personal := Personal{Projects: map[string]Switch{}, Load: DefaultLoad()}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return personal
	}
	n := &notes{path: path}
	fields, found := readObject(n)
	for _, key := range sortedKeys(fields) {
		switch key {
		case "load":
			personal.Load = decodeLoad(fields[key], n)
		case "projects":
			decodeProjects(fields[key], personal.Projects, n)
		default:
			n.unknown(key)
		}
	}
	personal.Warnings, personal.Broken = n.warnings, n.broken || !found
	return personal
}

func decodeProjects(raw json.RawMessage, switches map[string]Switch, n *notes) {
	projects, isObject := decodeObject(raw)
	if !isObject {
		n.unusable("projects", raw, "an object", "heavy reads no project from it")
		return
	}
	for _, checkout := range sortedKeys(projects) {
		if current, valid := decodeSwitch(projects[checkout], "projects."+checkout, n); valid {
			switches[realPath(expandHome(checkout))] = current
		}
	}
}

func decodeSwitch(raw json.RawMessage, where string, n *notes) (Switch, bool) {
	fields, isObject := decodeObject(raw)
	if !isObject {
		n.unusable(where, raw, "an object", "heavy leaves this project out")
		return Switch{}, false
	}
	current := Switch{Enabled: true}
	if value, found := fields["enabled"]; found && !decodeBool(value, &current.Enabled) {
		n.unusable(where+".enabled", value, "true or false", "heavy leaves this project out")
		return Switch{}, false
	}
	for _, key := range sortedKeys(fields) {
		switch key {
		case "enabled":
		case "commands":
			current.Commands = decodeEntries(fields[key], where+".commands", n)
		default:
			n.unknown(where + "." + key)
		}
	}
	return current, true
}

func expandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	return os.Getenv("HOME") + path[1:]
}
