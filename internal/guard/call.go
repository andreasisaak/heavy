package guard

import (
	"strings"

	"github.com/andreasisaak/heavy/internal/shell"
	"mvdan.cc/sh/v3/syntax"
)

type call struct {
	source string
	script shell.Script
	file   *syntax.File
}

func parseCall(source string) (call, error) {
	script, err := shell.Parse(source)
	if err != nil {
		return call{}, err
	}
	file, err := syntax.NewParser(syntax.KeepComments(true), syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(source), "")
	if err != nil {
		return call{}, err
	}
	return call{source: source, script: script, file: file}, nil
}

func placeable(command shell.Command) bool {
	return command.Parent < 0 && !command.Substituted && (command.TopLevel || command.Clause) && command.Offset >= 0
}

func rootOffset(script shell.Script, index int) int {
	for script.Commands[index].Parent >= 0 {
		index = script.Commands[index].Parent
	}
	return script.Commands[index].Offset
}

func descendsFrom(script shell.Script, index int, ancestors map[int]bool) bool {
	for parent := script.Commands[index].Parent; parent >= 0; parent = script.Commands[parent].Parent {
		if ancestors[parent] {
			return true
		}
	}
	return false
}

func commandAt(script shell.Script, offset int) (shell.Command, bool) {
	for _, command := range script.Commands {
		if command.Parent < 0 && command.Offset == offset {
			return command, true
		}
	}
	return shell.Command{}, false
}

func callAt(file *syntax.File, offset int) *syntax.CallExpr {
	var found *syntax.CallExpr
	syntax.Walk(file, func(node syntax.Node) bool {
		if expression, isCall := node.(*syntax.CallExpr); isCall && len(expression.Args) > 0 && int(expression.Args[0].Pos().Offset()) == offset {
			found = expression
		}
		return found == nil
	})
	return found
}

func walkOutsideSubstitutions(file *syntax.File, visit func(node syntax.Node) bool) {
	syntax.Walk(file, func(node syntax.Node) bool {
		switch node.(type) {
		case nil:
			return true
		case *syntax.CmdSubst, *syntax.ProcSubst:
			return false
		}
		return visit(node)
	})
}

func sourceOf(source string, node syntax.Node) string {
	return source[node.Pos().Offset():node.End().Offset()]
}
