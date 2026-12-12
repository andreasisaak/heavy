package shell

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type Command struct {
	Argv        []string
	Raw         []string
	Offset      int
	Substituted bool
	TopLevel    bool
	Clause      bool
	Parent      int
}

type Script struct {
	Commands []Command
}

func Parse(command string) (Script, error) {
	file, err := parse(command)
	if err != nil {
		return Script{}, err
	}
	found := &state{}
	walkFile(found, file, command, -1, false)
	return Script{Commands: found.commands}, nil
}

type state struct {
	commands []Command
}

func parse(source string) (*syntax.File, error) {
	return syntax.NewParser(syntax.KeepComments(true), syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(source), "")
}

func walkFile(found *state, file *syntax.File, source string, parent int, substituted bool) {
	current := &walker{state: found, source: source, parent: parent, substituted: substituted}
	current.statements(file.Stmts, placeList, false)
}

func parseShellString(found *state, text string, parent int, substituted bool) {
	file, err := parse(text)
	if err != nil {
		return
	}
	walkFile(found, file, text, parent, substituted)
}
