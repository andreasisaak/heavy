package shell_test

import (
	"strings"
	"testing"

	"github.com/andreasisaak/heavy/internal/shell"
)

type place int

const (
	placeList place = iota
	placeClause
	placeOther
)

type expected struct {
	at          string
	raw         []string
	argv        []string
	place       place
	substituted bool
	parent      int
}

type parseCase struct {
	origin string
	input  string
	want   []expected
}

func listed(at string, raw ...string) expected {
	return expected{at: at, raw: raw, place: placeList, parent: -1}
}

func clause(at string, raw ...string) expected {
	return expected{at: at, raw: raw, place: placeClause, parent: -1}
}

func other(at string, raw ...string) expected {
	return expected{at: at, raw: raw, place: placeOther, parent: -1}
}

func substitution(at string, raw ...string) expected {
	return expected{at: at, raw: raw, place: placeOther, substituted: true, parent: -1}
}

func nested(parent int, raw ...string) expected {
	return expected{raw: raw, place: placeOther, parent: parent}
}

func (e expected) normalized(argv ...string) expected {
	e.argv = argv
	return e
}

func (e expected) command(t *testing.T, input string) shell.Command {
	t.Helper()
	offset := -1
	if e.at != "" {
		offset = strings.Index(input, e.at)
		if offset < 0 {
			t.Fatalf("case error: %q is not in the input %q", e.at, input)
		}
	}
	argv := e.argv
	if argv == nil {
		argv = e.raw
	}
	return shell.Command{
		Argv:        argv,
		Raw:         e.raw,
		Offset:      offset,
		Substituted: e.substituted,
		TopLevel:    e.place == placeList,
		Clause:      e.place == placeClause,
		Parent:      e.parent,
	}
}
