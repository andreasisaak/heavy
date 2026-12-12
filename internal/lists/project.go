package lists

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Project struct {
	Catalogue bool
	Commands  []Entry
	Warnings  []string
}

func ProjectOf(directory string, personal Personal) (Project, error) {
	checkout, found, err := FindCheckout(directory)
	if err != nil || !found {
		return Project{}, err
	}
	current, switched := personal.Projects[checkout.Main]
	if switched && !current.Enabled {
		return Project{Catalogue: false, Commands: current.Commands}, nil
	}
	path := filepath.Join(checkout.Toplevel, ProjectListName)
	information, err := os.Stat(path)
	listed := err == nil && information.Mode().IsRegular()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Project{}, failure("%v", err)
	}
	var commands []Entry
	var warnings []string
	if listed {
		commands, warnings = LoadProjectList(path)
	}
	return Project{Catalogue: listed || switched, Commands: append(commands, current.Commands...), Warnings: warnings}, nil
}
