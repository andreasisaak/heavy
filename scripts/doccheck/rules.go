package main

import (
	"regexp"
	"strings"
)

type pattern struct {
	rule    string
	expr    *regexp.Regexp
	allowed map[string]bool
}

func set(words ...string) map[string]bool {
	allowed := map[string]bool{}
	for _, word := range words {
		allowed[word] = true
	}
	return allowed
}

var proseRules = []pattern{
	{rule: "inline-code", expr: regexp.MustCompile("`[^`]*`?")},
	{rule: "identifier", expr: regexp.MustCompile(`\b[a-z]+[A-Z][A-Za-z0-9]*\b`), allowed: set("macOS")},
	{rule: "identifier", expr: regexp.MustCompile(`\b[A-Z][a-z0-9]+(?:[A-Z][a-z0-9]*)+\b`), allowed: set("GitHub", "OrbStack")},
	{rule: "identifier", expr: regexp.MustCompile(`\b[a-z0-9]+_[a-z0-9_]+\b`)},
	{rule: "identifier", expr: regexp.MustCompile(`\b[A-Z][A-Z0-9]*_[A-Z0-9_]+\b`)},
	{rule: "identifier", expr: regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_]*\.[A-Za-z_][A-Za-z0-9_]*\b`), allowed: set("README.md", "AGENTS.md", "CLAUDE.md")},
	{rule: "identifier", expr: regexp.MustCompile(`\w\(\)`)},
	{rule: "path", expr: regexp.MustCompile(`(?:^|[\s(])(?:~|\.{1,2})?/[\w.-]+|\b[\w.-]+/[\w.-]+/[\w.-]+`)},
	{rule: "flag", expr: regexp.MustCompile(`(?:^|\s)--?[a-z][a-z0-9-]*\b`)},
	{rule: "history", expr: regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)},
	{rule: "history", expr: regexp.MustCompile(`(?i)\b(?:january|february|march|april|june|july|august|september|october|november|december)\s+\d{4}\b`)},
	{rule: "history", expr: regexp.MustCompile(`\bv?\d+\.\d+\.\d+\b`)},
	{rule: "history", expr: regexp.MustCompile(`\b[BLMNQST]-?\d+(?:\.\d+)*\b`)},
	{rule: "history", expr: regexp.MustCompile(`(?i)\b(?:probed|measured|previously|formerly|originally|anymore|decisions?|decided|astra|todo|fixme|no longer|back then|at the time|user said|in the making|round (?:one|two|three|\d+)|phase \d+)\b`)},
	{rule: "english", expr: regexp.MustCompile(`[äöüÄÖÜß]|\b(?:und|oder|nicht|wird|werden|sind|auch|eine|einen|einem|sich|wenn|dass|ist|mit)\b`)},
}

var bannedHeading = regexp.MustCompile(`(?i)^(?:notes|history|changelog|decisions|ideas|todo|background|gotchas|lessons)$`)

const (
	sentenceWords      = 20
	paragraphSentences = 4
)

func proseProblems(path string, line int, text string) []Problem {
	problems := []Problem{}
	seen := map[string]bool{}
	for _, rule := range proseRules {
		for _, match := range rule.expr.FindAllString(text, -1) {
			match = strings.TrimSpace(match)
			key := rule.rule + "\x00" + match
			if rule.allowed[match] || seen[key] {
				continue
			}
			seen[key] = true
			problems = append(problems, Problem{Path: path, Line: line, Rule: rule.rule, Text: match})
		}
	}
	sentences := sentencesOf(text)
	for _, sentence := range sentences {
		if count := wordCount(sentence); count > sentenceWords {
			problems = append(problems, Problem{Path: path, Line: line, Rule: "sentence", Text: sentence})
		}
	}
	if len(sentences) > paragraphSentences {
		problems = append(problems, Problem{Path: path, Line: line, Rule: "paragraph", Text: text})
	}
	return problems
}

var fixes = map[string]string{
	"place":         "Markdown lives only in README.md, AGENTS.md, CLAUDE.md, .claude/rules/ and the skills; plans and notes stay out of the repository",
	"claude-import": "CLAUDE.md holds only the line @AGENTS.md",
	"rules-paths":   "a rules file starts with frontmatter that names its paths",
	"inline-code":   "say it in words; commands go into a fenced block of README.md or AGENTS.md",
	"identifier":    "name the idea, not the code: the code names itself",
	"path":          "name the place in words, or put the command into a fenced block",
	"flag":          "describe what the option does, or put the command into a fenced block",
	"history":       "state what holds now, without dates, versions, plan ids, probes or decisions",
	"english":       "the documentation is English",
	"sentence":      "at most 20 words per sentence: split it",
	"paragraph":     "at most 4 sentences per paragraph or list item: cut or split it",
	"heading":       "no notes, history or decision sections: keep only what holds now",
	"fence":         "fenced blocks only in README.md and AGENTS.md, labelled bash, json or text",
	"html":          "HTML only in the head of README.md",
	"table":         "tables hold data or inventories, which the code keeps",
	"link":          "the link target must exist",
	"budget":        "the file is over its word budget: delete what code, checks or history say",
}
