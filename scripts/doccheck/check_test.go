package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type ruleCase struct {
	path    string
	content string
	rules   []string
}

func rulesOf(problems []Problem) []string {
	rules := []string{}
	for _, problem := range problems {
		rules = append(rules, problem.Rule)
	}
	return rules
}

func checkCases(t *testing.T, cases map[string]ruleCase) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# Example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, example := range cases {
		t.Run(name, func(t *testing.T) {
			got := rulesOf(Check(root, example.path, []byte(example.content)))
			if !reflect.DeepEqual(got, example.rules) {
				t.Errorf("rules %v, want %v", got, example.rules)
			}
		})
	}
}

func TestCleanProsePasses(t *testing.T) {
	checkCases(t, map[string]ruleCase{
		"readme": {"README.md", "# Example\n\nThe service runs one agent per folder. It keeps each agent alive across restarts.\n\n```bash\nmake check\n```\n\nRead [the rules](AGENTS.md) and [install](#example).\n", []string{}},
		"rules":  {".claude/rules/web.md", "---\npaths:\n  - \"web/**\"\n---\n\n# Page\n\nThe page sets text only as plain text, never as markup.\n", []string{}},
		"claude": {"CLAUDE.md", "@AGENTS.md\n", []string{}},
	})
}

func TestPlaceRules(t *testing.T) {
	checkCases(t, map[string]ruleCase{
		"plan":              {"specs/feature/plan.md", "# Plan\n", []string{"place"}},
		"docs folder":       {"docs/internals.md", "# Internals\n", []string{"place"}},
		"fixture":           {"internal/facts/testdata/plans/x.md", "# `anything` goes 2026-12-11\n", []string{}},
		"skill":             {"skills/setup/SKILL.md", "# Setup\n\nRun `heavy --status` and read .heavy.json.\n", []string{}},
		"claude content":    {"CLAUDE.md", "@AGENTS.md\nMore rules.\n", []string{"claude-import"}},
		"rules frontmatter": {".claude/rules/web.md", "# Page\n\nThe page sets text only as plain text.\n", []string{"rules-paths"}},
	})
}

func TestCodeInProse(t *testing.T) {
	checkCases(t, map[string]ruleCase{
		"inline code":  {"README.md", "Run `make` first.\n", []string{"inline-code"}},
		"camel case":   {"README.md", "The runner calls beginTurn first.\n", []string{"identifier"}},
		"pascal case":  {"README.md", "The PageStreams part draws the view.\n", []string{"identifier"}},
		"snake case":   {"README.md", "Claude sends a rate_limit line.\n", []string{"identifier"}},
		"environment":  {"README.md", "Set SWITCHBOARD_URL first.\n", []string{"identifier"}},
		"member":       {"README.md", "It calls Session.record on the disk.\n", []string{"identifier"}},
		"file name":    {"README.md", "The rules live in barrier.go now.\n", []string{"identifier"}},
		"call":         {"README.md", "It calls start() once.\n", []string{"identifier"}},
		"path":         {"README.md", "The state lives in ~/.local/state here.\n", []string{"path"}},
		"flag":         {"README.md", "Claude runs with --resume then.\n", []string{"flag"}},
		"product name": {"README.md", "It works on macOS, with OrbStack and on GitHub.\n", []string{}},
		"fence lang":   {"README.md", "```\nmake\n```\n", []string{"fence"}},
		"fence place":  {".claude/rules/web.md", "---\npaths:\n  - \"web/**\"\n---\n\n```bash\nmake\n```\n", []string{"fence"}},
		"html place":   {".claude/rules/web.md", "---\npaths:\n  - \"web/**\"\n---\n\n<p>Hello there.</p>\n", []string{"html"}},
		"table":        {"README.md", "| a | b |\n|---|---|\n| 1 | 2 |\n", []string{"table"}},
	})
}

func TestHistoryInProse(t *testing.T) {
	checkCases(t, map[string]ruleCase{
		"date":      {"README.md", "It changed on 2026-12-11.\n", []string{"history"}},
		"month":     {"README.md", "It changed in December 2026.\n", []string{"history"}},
		"version":   {"README.md", "Claude Code 2.1.337 refuses it.\n", []string{"history"}},
		"plan id":   {"README.md", "This follows L32 of the plan.\n", []string{"history"}},
		"probe":     {"README.md", "We probed it with a real agent.\n", []string{"history"}},
		"decision":  {"README.md", "The decision was to keep it.\n", []string{"history"}},
		"no longer": {"README.md", "The page no longer polls.\n", []string{"history"}},
		"reviewer":  {"README.md", "Astra found this bug.\n", []string{"history"}},
		"round":     {"README.md", "The bug came up in round two.\n", []string{"history"}},
		"heading":   {"README.md", "## Notes\n\nThe page draws once.\n", []string{"heading"}},
	})
}

func TestLanguageAndLength(t *testing.T) {
	long := "One two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty more.\n"
	checkCases(t, map[string]ruleCase{
		"umlaut":    {"README.md", "Die Seite läuft.\n", []string{"english"}},
		"german":    {"README.md", "The page und the agent.\n", []string{"english"}},
		"sentence":  {"README.md", long, []string{"sentence"}},
		"paragraph": {"README.md", "One. Two. Three. Four. Five.\n", []string{"paragraph"}},
		"list item": {"README.md", "- " + long, []string{"sentence"}},
	})
}

func TestLinksAndBudget(t *testing.T) {
	words := ""
	for range 81 {
		words += "Agents run here and there all day.\n\n"
	}
	checkCases(t, map[string]ruleCase{
		"missing file":   {"README.md", "Read [the docs](docs/missing.md) first.\n", []string{"link"}},
		"missing anchor": {"README.md", "Read [the install](#install) first.\n", []string{"link"}},
		"budget":         {".claude/rules/web.md", "---\npaths:\n  - \"web/**\"\n---\n\n" + words, []string{"budget"}},
	})
}
