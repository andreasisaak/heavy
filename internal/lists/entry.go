package lists

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type Entry struct {
	Words     []string
	Unless    []string
	Red       []*regexp.Regexp
	Exclusive bool
	Restart   bool
}

var namedAssignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=$`)

var entryFields = map[string]bool{"command": true, "unless": true, "red": true, "exclusive": true, "restart": true}

func decodeEntry(raw json.RawMessage, where string, n *notes) (Entry, bool) {
	var command string
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`)) {
		if json.Unmarshal(raw, &command) == nil && len(strings.Fields(command)) > 0 {
			return Entry{Words: split(command)}, true
		}
	}
	entry, patterns, valid := decodeEntryObject(raw)
	if !valid {
		n.unusable(where, raw, "a command as in .heavy.json", "heavy leaves this command out")
		return Entry{}, false
	}
	for index, pattern := range patterns {
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			shown, _ := json.Marshal(pattern)
			n.unusable(fmt.Sprintf("%s.red[%d]", where, index), shown, fmt.Sprintf("an RE2 pattern (%v)", err), "heavy leaves this pattern out")
			continue
		}
		entry.Red = append(entry.Red, compiled)
	}
	fields, _ := decodeObject(raw)
	for _, key := range sortedKeys(fields) {
		if !entryFields[key] {
			n.unknown(where + "." + key)
		}
	}
	return entry, true
}

func decodeEntryObject(raw json.RawMessage) (entry Entry, patterns []string, valid bool) {
	fields, isObject := decodeObject(raw)
	var command string
	if !isObject || !decodeString(fields["command"], &command) || len(strings.Fields(command)) == 0 {
		return Entry{}, nil, false
	}
	entry = Entry{Words: split(command)}
	if value, found := fields["unless"]; found {
		if !decodeWords(value, &entry.Unless) || !allExceptions(entry.Unless) {
			return Entry{}, nil, false
		}
	}
	if value, found := fields["red"]; found && !decodeWords(value, &patterns) {
		return Entry{}, nil, false
	}
	for key, target := range map[string]*bool{"exclusive": &entry.Exclusive, "restart": &entry.Restart} {
		if value, found := fields[key]; found && !decodeBool(value, target) {
			return Entry{}, nil, false
		}
	}
	return entry, patterns, true
}

func decodeEntries(raw json.RawMessage, where string, n *notes) []Entry {
	values, isArray := decodeArray(raw)
	if !isArray {
		n.unusable(where, raw, "a list", "heavy reads no command from it")
		return nil
	}
	var entries []Entry
	for index, value := range values {
		if entry, valid := decodeEntry(value, fmt.Sprintf("%s[%d]", where, index), n); valid {
			entries = append(entries, entry)
		}
	}
	return entries
}

func split(command string) []string {
	words := strings.Fields(command)
	words[0] = filepath.Base(words[0])
	return words
}

func allExceptions(words []string) bool {
	for _, word := range words {
		if strings.ContainsFunc(word, unicode.IsSpace) {
			return false
		}
		if strings.HasSuffix(word, "=") && !namedAssignment.MatchString(word) {
			return false
		}
	}
	return true
}
