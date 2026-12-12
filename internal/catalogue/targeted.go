package catalogue

import (
	"regexp"
	"strings"
)

const maxTargetedFiles = 3

var linters = set("eslint", "stylelint")

var linterValueOptions = set(
	"-c", "--config", "-f", "--format", "--formatter", "-o", "--output-file", "--ext", "--rule", "--parser",
	"--plugin", "--rulesdir", "--ignore-path", "-i", "--ignore-pattern", "--max-warnings", "--cache-location",
	"--cache-strategy", "--env", "--global", "--parser-options", "--resolve-plugins-relative-to", "--custom-syntax",
	"--config-basedir",
)

var valueOptions = map[string]map[string]bool{
	"phpstan": set(
		"-c", "--configuration", "-l", "--level", "-a", "--autoload-file", "--error-format", "-b",
		"--generate-baseline", "--memory-limit", "--tmp-file", "--instead-of",
	),
}

var (
	glob       = regexp.MustCompile(`[*?\[{]`)
	sourceFile = regexp.MustCompile(`[^/\s]\.(php|py|[cm]?[jt]sx?|vue|svelte|rs|go|rb|css|scss)(::\S*)?$`)
	configFile = regexp.MustCompile(`(^|/)([^/]*\.config\.[^/]+|tsconfig[^/]*|vitest\.workspace\.[^/]+)$`)
)

type valueRule func(option string) bool

func onlyListedOptionsTakeAValue(options map[string]bool) valueRule {
	return func(option string) bool { return options[option] }
}

func assumeEveryLongOptionTakesAValue(option string) bool {
	return strings.HasPrefix(option, "--") && len(option) > 2 && !strings.Contains(option, "=")
}

func valueRuleOf(program string) valueRule {
	if options, listed := valueOptions[program]; listed {
		return onlyListedOptionsTakeAValue(options)
	}
	return assumeEveryLongOptionTakesAValue
}

func valuePositions(arguments []string, takesAValue valueRule) map[int]bool {
	positions := map[int]bool{}
	for index, word := range arguments {
		if takesAValue(word) {
			positions[index+1] = true
		}
	}
	return positions
}

func LintsFilesOnly(arguments []string) bool {
	values := valuePositions(arguments, onlyListedOptionsTakeAValue(linterValueOptions))
	targets := 0
	for index, word := range arguments {
		if values[index] || strings.HasPrefix(word, "-") {
			continue
		}
		if !sourceFile.MatchString(word) || glob.MatchString(word) {
			return false
		}
		targets++
	}
	return targets > 0
}

func targeted(arguments []string, takesAValue valueRule) bool {
	values := valuePositions(arguments, takesAValue)
	files, paths := 0, 0
	for index, word := range arguments {
		if values[index] || strings.HasPrefix(word, "-") || configFile.MatchString(word) {
			continue
		}
		if sourceFile.MatchString(word) {
			files++
		} else if strings.Contains(word, "/") || word == "." {
			paths++
		}
	}
	return files >= 1 && files <= maxTargetedFiles && paths == 0
}
