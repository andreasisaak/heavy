package catalogue

import "regexp"

type packageScript struct {
	launcher  string
	name      string
	arguments []string
}

var (
	heavyScript       = regexp.MustCompile(`^(test|tests|build|typecheck|type-check|check|ci|e2e|coverage|lint|analyse|analyze|phpstan|psalm)([:_-].*)?$`)
	neverEndingScript = regexp.MustCompile(`(^|[:_-])(watch|serve|server|ui|open|start|preview)([:_-]|$)`)
)

func scriptRunner(script packageScript) (string, bool) {
	if !heavyScript.MatchString(script.name) || neverEndingScript.MatchString(script.name) {
		return "", false
	}
	if !runs(script.launcher, script.arguments) || targeted(script.arguments, assumeEveryLongOptionTakesAValue) {
		return "", false
	}
	return script.launcher + " " + script.name, true
}
