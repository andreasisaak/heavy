<h1 align="center">heavy</h1>

<h3 align="center">
  One queue for the heavy commands of all your coding agents
</h3>

<p align="center">
  <a href="#install"><strong>Install</strong></a> •
  <a href="#configuration"><strong>Configuration</strong></a> •
  <a href="AGENTS.md"><strong>Development</strong></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/go-1.27-00ADD8" alt="Go 1.27">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT license"></a>
</p>

heavy queues the heavy commands of a machine: full test runs, type checks, builds and CI. It runs as many of them at once as memory and load allow. It pauses a run before the machine starts to swap.

## Overview

- **One queue per machine.** Every Claude Code session and every terminal waits in the same queue. A daemon starts a run when the machine has room for it.
- **No change to your agents.** The plugin's hooks find heavy commands in a session and queue them in the background.
- **The session keeps working.** A monitor tells it when its run starts, turns red, pauses or ends.
- **Memory first.** heavy measures each run where docker runs it and pauses the youngest run under memory pressure.
- **One limit for all users.** On a shared Linux machine one limit holds for the runs of every user.
- **Updates disturb nothing.** Old and new versions work side by side, and a new daemon takes over every run.

## Requirements

heavy runs on macOS and on Linux with cgroup version 2. On a Mac it measures inside the Docker machine of OrbStack. Without OrbStack it measures the Mac alone.

The first session after an install or an update downloads the build of its version and verifies its checksum. Without such a build, heavy builds itself with Go 1.27.

## Install

In Claude Code, add the marketplace and install the plugin:

```text
/plugin marketplace add andreasisaak/heavy
/plugin install heavy@heavy
```

Turn on auto-update for the marketplace in the plugin menu, then start new sessions. In each project, run the setup skill once and agree to its list:

```text
/heavy:setup
```

Without Claude Code, build the program and put it on your path. A command behind heavy waits for its turn, runs, and ends with its exit status:

```bash
git clone https://github.com/andreasisaak/heavy.git && cd heavy && go build -o bin/heavy ./cmd/heavy
heavy make ci
```

## Use

Sessions need nothing more. A listed command, a full test run, a type check or a build queues on its own. A run of a few named test files and a command that never ends stay outside the queue.

These commands show and steer the queue:

```bash
heavy --status        # the queue, and below each waiting run what keeps it
heavy --dashboard     # live view of cores, memory, load and runs
heavy --forward 2     # moves the second waiting run one place ahead
heavy --pause <id>    # freezes a run with its processes in the VM
heavy --resume <id>
heavy --stop <id>     # ends a run and its processes
```

## Configuration

heavy works in a project once a list names it. It then queues the listed commands and the test runners, checks and builds it knows. Three files hold the lists:

```text
.heavy.json                    the project list in the root of the checkout, shared through git
~/.config/heavy/config.json    your personal list on this machine
/etc/heavy/config.json         the machine configuration for all users
```

An entry of the project list names words that must appear in a call in their order. Red patterns end the run as failed at their first match. Words under unless free a call from the entry. An exclusive run starts only alone.

```json
{"commands": [
  "make test",
  {"command": "make ci", "red": ["^First red in "]},
  {"command": "make test-complete", "unless": ["TEST_WORKERS=12"]},
  {"command": "make e2e", "exclusive": true}
]}
```

The personal list covers every worktree of a repository. It adds commands, switches a project off and sets the thresholds of the queue:

```json
{
  "projects": {
    "~/sites/shop": {"commands": ["make e2e"]},
    "~/sites/blog": {"enabled": false}
  },
  "load": {"max_parallel": 3, "load_per_core": 0.8, "unpredicted_peak_bytes": 8589934592}
}
```

The load section also takes the memory reserve, the pressure levels and the swap rate. A key heavy does not know never stops a call: heavy names it and goes on. The daemon picks up a change of the file on its own.

On a machine with several users, the machine configuration sets one limit for the runs of all of them. Its slot folder must exist and be writable for everyone:

```json
{"max_parallel": 8, "slots": "/var/lib/heavy/slots"}
```

```bash
sudo install -d -m 1777 /var/lib/heavy/slots
```

## Admission

A waiting run starts when the parallel limit allows it and no run is active in its worktree. Beside other runs it also needs room for its expected peak memory, and load and swap below their thresholds. The expected peak comes from earlier runs of the same command. A command without a record starts only alone, unless the personal list gives it an expected peak.

Under lasting memory pressure heavy pauses the youngest run and resumes it after recovery. A pause freezes the run's processes, also those inside its containers.

## herdr

The herdr skill shows each run of an agent as a row of its own in the [herdr](https://herdr.dev) sidebar:

```text
/heavy:herdr
```

## Contributing

Issues and pull requests are welcome. [AGENTS.md](AGENTS.md) names the checks a change must pass.

## License

heavy is released under the [MIT License](LICENSE).
