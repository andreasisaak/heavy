package lists

const ProjectListName = ".heavy.json"

func LoadProjectList(path string) (entries []Entry, warnings []string) {
	n := &notes{path: path}
	fields, found := readObject(n)
	if !found {
		return nil, n.warnings
	}
	commands, listed := fields["commands"]
	if !listed {
		n.unusable("commands", nil, "a list", "heavy reads no command from it")
	} else {
		entries = decodeEntries(commands, "commands", n)
	}
	for _, key := range sortedKeys(fields) {
		if key != "commands" {
			n.unknown(key)
		}
	}
	return entries, n.warnings
}
