package detect

import (
	"path/filepath"
	"strings"

	"github.com/andreasisaak/heavy/internal/shell"
)

var programAliases = map[string]string{"gmake": "make"}

func programName(word string) string {
	name := filepath.Base(word)
	if alias, found := programAliases[name]; found {
		return alias
	}
	return name
}

func readsOnly(words []string) bool {
	if !shell.IsShell(words[0]) {
		return false
	}
	for index := 1; index < len(words); index++ {
		word := words[index]
		if !strings.HasPrefix(word, "-") || strings.HasPrefix(word, "--") {
			return false
		}
		if strings.Contains(word[1:], "n") || (word == "-o" && index+1 < len(words) && words[index+1] == "noexec") {
			return true
		}
	}
	return false
}

func programOf(words []string) (string, []string) {
	program := programName(words[0])
	if shell.IsShell(words[0]) {
		for index := 1; index < len(words); index++ {
			word := words[index]
			if !strings.HasPrefix(word, "-") {
				return filepath.Base(word), words[index+1:]
			}
			if !strings.HasPrefix(word, "--") && strings.Contains(word, "c") {
				break
			}
		}
	}
	return program, words[1:]
}

func matches(entry []string, program string, arguments []string) bool {
	if entry[0] != program {
		return false
	}
	position := 0
	for _, word := range entry[1:] {
		for position < len(arguments) && arguments[position] != word {
			position++
		}
		if position == len(arguments) {
			return false
		}
		position++
	}
	return true
}

func excepted(unless, carried []string) bool {
	for _, exception := range unless {
		for _, word := range carried {
			if strings.HasSuffix(exception, "=") {
				if strings.HasPrefix(word, exception) && len(word) > len(exception) {
					return true
				}
			} else if word == exception {
				return true
			}
		}
	}
	return false
}
