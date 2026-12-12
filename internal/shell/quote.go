package shell

import (
	"regexp"
	"strings"
)

var unsafeCharacter = regexp.MustCompile(`[^A-Za-z0-9_@%+=:,./-]`)

func Quote(word string) string {
	if word == "" {
		return "''"
	}
	if !unsafeCharacter.MatchString(word) {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'"'"'`) + "'"
}
