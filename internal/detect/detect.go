package detect

import (
	"path/filepath"
	"strings"

	"github.com/andreasisaak/heavy/internal/catalogue"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/shell"
)

type Match struct {
	Index          int
	Text           string
	Directory      string
	ShellDirectory string
	Entry          *lists.Entry
}

type ContainerDirectory func(name string) (directory string, found bool)

type Detector struct {
	personal    lists.Personal
	container   ContainerDirectory
	environment map[string]string
	projects    map[string]lists.Project
	warnings    []string
}

func NewDetector(personal lists.Personal, container ContainerDirectory, environment map[string]string) *Detector {
	return &Detector{personal: personal, container: container, environment: environment, projects: map[string]lists.Project{}}
}

func (d *Detector) Heavy(script shell.Script, cwd string) ([]Match, error) {
	directories := script.Directories(cwd)
	var found []Match
	for index := range script.Commands {
		match, heavy, err := d.classify(script, directories, index)
		if err != nil {
			return nil, err
		}
		if heavy {
			found = append(found, match)
		}
	}
	return found, nil
}

func (d *Detector) classify(script shell.Script, directories []string, index int) (Match, bool, error) {
	command := script.Commands[index]
	words := command.Argv
	directory := directories[index]
	if len(words) == 0 || filepath.Base(words[0]) == "cd" || readsOnly(words) {
		return Match{}, false, nil
	}
	if shell.IsShell(words[0]) {
		for inner := index + 1; inner < len(script.Commands) && descends(script, inner, index); inner++ {
			match, heavy, err := d.classify(script, directories, inner)
			if err != nil || heavy {
				return Match{Index: index, Text: match.Text, Directory: match.Directory, ShellDirectory: directory, Entry: match.Entry}, heavy, err
			}
		}
	}
	projectDirectory := callDirectory(words, directory, d.environment)
	project, err := d.project(projectDirectory)
	if err != nil {
		return Match{}, false, err
	}
	program, arguments := programOf(words)
	carried := append([]string{}, command.Raw...)
	for name, value := range d.environment {
		carried = append(carried, name+"="+value)
	}
	for entryIndex := range project.Commands {
		entry := &project.Commands[entryIndex]
		if matches(entry.Words, program, arguments) && !excepted(entry.Unless, carried) {
			return Match{Index: index, Text: strings.Join(entry.Words, " "), Directory: projectDirectory, ShellDirectory: directory, Entry: entry}, true, nil
		}
	}
	runner, heavy := catalogue.Runner(words)
	if !heavy {
		return Match{}, false, nil
	}
	if project.Catalogue {
		return Match{Index: index, Text: runner, Directory: projectDirectory, ShellDirectory: directory}, true, nil
	}
	return d.containerMatch(words, runner, index, directory)
}

func (d *Detector) containerMatch(words []string, runner string, index int, directory string) (Match, bool, error) {
	container, found := execContainer(words)
	if !found || d.container == nil {
		return Match{}, false, nil
	}
	containerProject, found := d.container(container)
	if !found {
		return Match{}, false, nil
	}
	project, err := d.project(containerProject)
	if err != nil || !project.Catalogue {
		return Match{}, false, err
	}
	return Match{Index: index, Text: runner, Directory: containerProject, ShellDirectory: directory}, true, nil
}

func (d *Detector) Warnings() []string {
	return d.warnings
}

func (d *Detector) project(directory string) (lists.Project, error) {
	if project, found := d.projects[directory]; found {
		return project, nil
	}
	project, err := lists.ProjectOf(directory, d.personal)
	if err != nil {
		return lists.Project{}, err
	}
	d.projects[directory] = project
	d.warnings = append(d.warnings, project.Warnings...)
	return project, nil
}

func descends(script shell.Script, index, ancestor int) bool {
	for parent := script.Commands[index].Parent; parent >= 0; parent = script.Commands[parent].Parent {
		if parent == ancestor {
			return true
		}
	}
	return false
}
