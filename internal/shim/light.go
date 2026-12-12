package shim

var informational = map[string]bool{"--version": true, "-v": true, "-V": true, "--help": true, "-h": true}

func onlyInformational(arguments []string) bool {
	for _, argument := range arguments {
		if !informational[argument] {
			return false
		}
	}
	return len(arguments) > 0
}
