package main

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var bareRemove = regexp.MustCompile(`(?:^|[\s;&|(])rm\s`)

func buildScriptRuleBreaks(script string) []string {
	var breaks []string
	lines := strings.Split(strings.TrimRight(script, "\n"), "\n")
	for index, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") && bareRemove.MatchString(line) {
			breaks = append(breaks, fmt.Sprintf("line %d: call rm as /bin/rm, so a function or alias named rm cannot stand in: %s", index+1, strings.TrimSpace(line)))
		}
	}
	if lines[len(lines)-1] != `main "$@"; exit` {
		breaks = append(breaks, `the last line must be main "$@"; exit, so the shell parses it before main starts and an edit cannot change the run`)
	}
	return breaks
}

func TestBuildScriptRulesFindTheirBreaks(t *testing.T) {
	for name, current := range map[string]struct {
		script string
		want   []string
	}{
		"kept":            {"#!/bin/sh\nmain() {\n\t/bin/rm -f \"$lock\"\n}\nmain \"$@\"; exit\n", nil},
		"main on its own": {"#!/bin/sh\nmain() {\n\ttrue\n}\nmain \"$@\"\nexit\n", []string{`the last line must be main "$@"; exit, so the shell parses it before main starts and an edit cannot change the run`}},
		"bare rm":         {"#!/bin/sh\nmain() {\n\trm -f \"$lock\"\n}\nmain \"$@\"; exit\n", []string{`line 3: call rm as /bin/rm, so a function or alias named rm cannot stand in: rm -f "$lock"`}},
	} {
		got := buildScriptRuleBreaks(current.script)
		if !reflect.DeepEqual(got, current.want) {
			t.Errorf("%s: got %q, want %q", name, got, current.want)
		}
	}
}

func TestTheBuildScriptKeepsItsRules(t *testing.T) {
	script, err := os.ReadFile("../../hooks/build.sh")
	if err != nil {
		t.Fatal(err)
	}
	if breaks := buildScriptRuleBreaks(string(script)); breaks != nil {
		t.Errorf("hooks/build.sh breaks its rules:\n%q", breaks)
	}
}
