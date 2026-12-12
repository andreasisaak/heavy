package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

type Problem struct {
	Path string
	Line int
	Rule string
	Text string
}

func (problem Problem) String() string {
	return fmt.Sprintf("%s:%d: %s: %q: %s", problem.Path, problem.Line, problem.Rule, problem.Text, fixes[problem.Rule])
}

type kind struct {
	budget int
	fences bool
	html   bool
}

var kinds = map[string]kind{
	"README.md": {budget: 800, fences: true, html: true},
	"AGENTS.md": {budget: 500, fences: true},
}

var (
	rulesFile   = kind{budget: 300}
	rulesPath   = regexp.MustCompile(`^\.claude/rules/[\w-]+\.md$`)
	rulesPaths  = regexp.MustCompile(`(?m)^paths:\s*\n(?:\s+-\s+\S.*\n?)+`)
	fenceLabels = set("bash", "json", "text")
)

func Exempt(file string) bool {
	return strings.Contains(file, "/testdata/") || strings.HasPrefix(file, "skills/")
}

func Check(root, file string, content []byte) []Problem {
	if Exempt(file) {
		return []Problem{}
	}
	if file == "CLAUDE.md" {
		if string(content) != "@AGENTS.md\n" {
			return []Problem{{Path: file, Line: 1, Rule: "claude-import", Text: firstLine(string(content))}}
		}
		return []Problem{}
	}
	fileKind, known := kinds[file]
	if rulesPath.MatchString(file) {
		fileKind, known = rulesFile, true
	}
	if !known {
		return []Problem{{Path: file, Line: 1, Rule: "place", Text: file}}
	}
	blocks := blocksOf(string(content))
	problems := []Problem{}
	if rulesPath.MatchString(file) && (len(blocks) == 0 || blocks[0].kind != frontmatterBlock || !rulesPaths.MatchString(blocks[0].text+"\n")) {
		problems = append(problems, Problem{Path: file, Line: 1, Rule: "rules-paths", Text: firstLine(string(content))})
	}
	anchors := map[string]bool{}
	for _, item := range blocks {
		if item.kind == headingBlock {
			anchors[slugOf(item.text)] = true
		}
	}
	words := 0
	for _, item := range blocks {
		switch item.kind {
		case frontmatterBlock:
		case fenceBlock:
			if !fileKind.fences || !fenceLabels[item.lang] {
				problems = append(problems, Problem{Path: file, Line: item.line, Rule: "fence", Text: "```" + item.lang})
			}
		case tableBlock:
			problems = append(problems, Problem{Path: file, Line: item.line, Rule: "table", Text: firstLine(item.text)})
		default:
			if item.kind == htmlBlock && !fileKind.html {
				problems = append(problems, Problem{Path: file, Line: item.line, Rule: "html", Text: firstLine(item.text)})
			}
			if item.kind == headingBlock && bannedHeading.MatchString(item.text) {
				problems = append(problems, Problem{Path: file, Line: item.line, Rule: "heading", Text: item.text})
			}
			text, targets := plainText(item.text)
			words += wordCount(text)
			problems = append(problems, proseProblems(file, item.line, text)...)
			problems = append(problems, linkProblems(root, file, item.line, targets, anchors)...)
		}
	}
	if words > fileKind.budget {
		problems = append(problems, Problem{Path: file, Line: 1, Rule: "budget", Text: fmt.Sprintf("%d words, budget %d", words, fileKind.budget)})
	}
	return problems
}

func linkProblems(root, file string, line int, targets []string, anchors map[string]bool) []Problem {
	problems := []Problem{}
	for _, target := range targets {
		if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		place, anchor, _ := strings.Cut(target, "#")
		if place == "" {
			if !anchors[anchor] {
				problems = append(problems, Problem{Path: file, Line: line, Rule: "link", Text: target})
			}
			continue
		}
		if _, err := os.Stat(filepath.Join(root, path.Dir(file), place)); err != nil {
			problems = append(problems, Problem{Path: file, Line: line, Rule: "link", Text: target})
		}
	}
	return problems
}

func firstLine(text string) string {
	first, _, _ := strings.Cut(text, "\n")
	return first
}
