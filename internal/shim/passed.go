package shim

import (
	"strconv"
	"strings"
)

const passNoteVariable = "HEAVY_SHIM_PASSED"

type passNote struct {
	process      int
	program      string
	realPrograms []string
}

func (note passNote) encode() string {
	return strconv.Itoa(note.process) + ":" + note.program + ":" + strings.Join(note.realPrograms, ":")
}

func decodePassNote(text string) (passNote, bool) {
	fields := strings.Split(text, ":")
	if len(fields) < 3 {
		return passNote{}, false
	}
	process, err := strconv.Atoi(fields[0])
	if err != nil {
		return passNote{}, false
	}
	return passNote{process: process, program: fields[1], realPrograms: fields[2:]}, true
}

// An exec keeps the process id, so a note of this process and program lists the real programs that handed the
// call back to the shim.
func handedBack(text string, process int, program string) []string {
	note, decoded := decodePassNote(text)
	if !decoded || note.process != process || note.program != program {
		return nil
	}
	return note.realPrograms
}

func withPassNote(environment []string, note passNote) []string {
	next := make([]string, 0, len(environment)+1)
	for _, entry := range environment {
		if !strings.HasPrefix(entry, passNoteVariable+"=") {
			next = append(next, entry)
		}
	}
	return append(next, passNoteVariable+"="+note.encode())
}
