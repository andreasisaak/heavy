package shell

func FromArgv(argv []string) Script {
	found := &state{}
	current := &walker{state: found, parent: -1}
	current.add(argv, Normalize(argv), -1, placeOther, false)
	return Script{Commands: found.commands}
}
