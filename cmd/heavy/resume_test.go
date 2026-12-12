package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreasisaak/heavy/internal/testkit"
)

func pathLineOf(folder string) string {
	return "case \"$PATH\" in " + folder + ":*) ;; *) export PATH=" + folder + ":\"$PATH\" ;; esac\n"
}

type resumed struct {
	session, zero, one, plan, tools string
	files                           []string
}

func newResumed(t *testing.T, zeroNumber, oneNumber string) resumed {
	t.Helper()
	r := resumed{session: t.TempDir(), zero: filepath.Join(t.TempDir(), "shims"), plan: t.TempDir(), tools: t.TempDir()}
	if err := os.Mkdir(r.zero, 0o755); err != nil {
		t.Fatal(err)
	}
	testkit.FakeProgram(t, r.zero, "heavy-shim", `echo "ValueError: unknown key red" >&2; exit 1`)
	for _, name := range []string{"uv", "make"} {
		write(t, filepath.Join(r.zero, name), "#!/bin/bash\nexec /bin/bash \"${0%/*}/heavy-shim\" \"${0##*/}\" ${1+\"$@\"}\n")
		if err := os.Chmod(filepath.Join(r.zero, name), 0o755); err != nil {
			t.Fatal(err)
		}
		testkit.FakeProgram(t, r.tools, name, `echo "the real `+name+` got $*"`)
	}
	testkit.FakeProgram(t, r.plan, "plan-tool", "echo plan")
	r.one = filepath.Join(installed(t, "1.0.4", "old"), "shims")
	zeroFile := filepath.Join(r.session, "sessionstart-hook-"+zeroNumber+".sh")
	oneFile := filepath.Join(r.session, "sessionstart-hook-"+oneNumber+".sh")
	write(t, zeroFile, pathLineOf(r.zero)+"export HEAVY_SESSION=resumed-session\n"+pathLineOf(r.plan))
	write(t, oneFile, pathLineOf(r.one)+"export HEAVY_SESSION=resumed-session\n")
	r.files = []string{zeroFile, oneFile}
	return r
}

func (r resumed) shell(t *testing.T, world herdrWorld, script string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(r.session, "*.sh"))
	if err != nil {
		t.Fatal(err)
	}
	source := ""
	for _, file := range files {
		source += `. "` + file + `"; `
	}
	command := exec.Command("/bin/sh", "-c", source+script)
	for _, entry := range world.env {
		if !strings.HasPrefix(entry, "PATH=") {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env, "PATH="+r.tools+":/usr/bin:/bin")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("running %q with the environment of the session: %v\n%s", script, err, output)
	}
	return string(output)
}

func TestAResumedSessionRunsOnlyTheShimsOfThisHeavy(t *testing.T) {
	for name, numbers := range map[string][2]string{
		"earlier files first": {"4", "5"},
		"earlier files last":  {"7", "8"},
		"one on each side":    {"8", "4"},
	} {
		t.Run(name, func(t *testing.T) {
			session := newResumed(t, numbers[0], numbers[1])
			newer := installed(t, "1.4.0", "new")
			if err := os.Symlink("../bin/heavy", filepath.Join(newer, "shims", "uv")); err != nil {
				t.Fatal(err)
			}
			envFile := filepath.Join(session.session, "sessionstart-hook-6.sh")
			world := newHerdrWorld(t, "{}", "HEAVY_CLAUDE_PID=4242", "CLAUDE_ENV_FILE="+envFile)
			before := session.shell(t, world, `printf %s "$PATH"`)

			start := world.run(t, filepath.Join(newer, "bin", "heavy"), `{"session_id": "resumed-session", "cwd": "`+t.TempDir()+`"}`, "--hook", "session-start")

			want := outcome{stderr: "heavy: took the shims of an earlier heavy off PATH: " + session.zero + " in " + session.files[0] + "\n" +
				"heavy: took the shims of an earlier heavy off PATH: " + session.one + " in " + session.files[1] + "\n" +
				"heavy: CLAUDE_PLUGIN_DATA is not set, so the herdr plugin is not generated\n"}
			if numbers[0] > numbers[1] {
				lines := strings.SplitAfter(want.stderr, "\n")
				want.stderr = lines[1] + lines[0] + lines[2]
			}
			if start != want {
				t.Fatalf("session start = %+v, want %+v", start, want)
			}
			if !strings.Contains(before, session.zero+":") || !strings.Contains(before, session.one+":") {
				t.Fatalf("PATH before the session start = %q; want both earlier shims folders on it, or the test proves nothing", before)
			}
			wantPath := filepath.Join(world.state, "current", "shims") + ":" + session.plan + ":" + session.tools + ":/usr/bin:/bin"
			if numbers[0] > "6" {
				wantPath = session.plan + ":" + filepath.Join(world.state, "current", "shims") + ":" + session.tools + ":/usr/bin:/bin"
			}
			if got := session.shell(t, world, `printf %s "$PATH"`); got != wantPath {
				t.Fatalf("PATH after the session start = %q, want %q", got, wantPath)
			}
			if got, want := session.shell(t, world, "uv --version; make --version; plan-tool"), "the real uv got --version\nthe real make got --version\nplan\n"; got != want {
				t.Fatalf("uv, make and the tool of the other plugin = %q, want %q", got, want)
			}
			if got, want := session.shell(t, world, `command -v uv`), filepath.Join(world.state, "current", "shims", "uv")+"\n"; got != want {
				t.Fatalf("uv of the session = %q, want the shim of this heavy %q", got, want)
			}
		})
	}
}
