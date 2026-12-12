---
name: setup
description: This skill should be used when the user runs /heavy:setup, wants to add a project to heavy, asks which commands of a project should queue behind heavy, or wants to create or change a .heavy.json, even without naming the skill. It finds the commands that load the whole machine in the Makefile, package scripts and agent docs, proposes them, and writes the project or personal list after a yes.
license: MIT
compatibility: Claude Code with the heavy plugin
---

# Set up heavy for a project

Once a list names the project, the plugin's hook queues every listed command and every full test run, type check and build it knows by itself. This skill finds the heavy commands the hook cannot know, proposes them and writes the list after the user agrees. An empty list, `{"commands": []}`, already turns the hook on.

## 1. Find the checkout

Run `git rev-parse --show-toplevel` and `git rev-parse --path-format=absolute --git-common-dir`. The first is the checkout root, home of `.heavy.json`. The parent of the second is the main checkout, which keys the personal list for every worktree. Outside a git repository, stop and say so.

Show what `<root>/.heavy.json` and the main checkout's entry in `~/.config/heavy/config.json` list already. `"enabled": false` there switches the project's `.heavy.json` off on this machine; the personal `commands` still count.

## 2. Collect candidates

Read what exists in the checkout root:

| Source | What to read |
|---|---|
| `Makefile` | targets with a `##` help comment, and targets named like ci, check, test, coverage, e2e |
| `package.json` | `scripts`; in a workspace also the package files the root scripts call |
| `composer.json` | `scripts` |
| `pyproject.toml` | `[tool.pytest.*]`, `[project.scripts]`, task runners such as `[tool.poe.tasks]` |
| `AGENTS.md`, `CLAUDE.md` | the commands agents run before a commit or for tests |

Spell each command the way the agent docs do, because sessions type what the docs say. A script that only wraps a listed target is no entry of its own.

Follow each target you propose into the scripts it runs inside the repository, about two levels deep: sessions start such a step directly to rerun one failed part. The hook already queues steps that name their runner, such as `vendor/bin/phpunit` behind `docker compose exec`. A step that hides its runner gets an entry in the form a session would type:

| Step | Entry |
|---|---|
| a script such as `tools/ci/infra-test.sh` | `infra-test.sh`, which covers every way to start it, also through `sh` or `bash` |
| a test image, `docker run --rm … shopfront-infra-test` | `docker run shopfront-infra-test`; for an image in a variable, the tag the script builds |
| a compose service whose default command runs the tests | `docker compose run e2e` |

## 3. Choose

A command is heavy when it keeps many cores busy for a minute or more: CI pipelines and local gates, full test suites with or without coverage, end-to-end, browser and screenshot tests, and checks that chain lint, types, tests and build.

Leave out, with one line of reason each:

- commands that never end, such as dev servers, watchers, `logs -f` and `docker compose up`: a run holds its worktree and its place in the queue until it ends;
- commands for one file or one test: they are fast, and a runner call that names one to three files stays outside the queue anyway;
- direct runner calls, type checks and builds: the hook queues them already. A make target that chains them, such as `make lint`, still needs an entry, because the hook sees only `make lint`;
- formatting.

An entry matches a call with the same program and the entry's other words among the call's arguments, in order: `make test` covers `make test FILE=x`, not `make test-file`.

## 4. Propose and write

Show a table of the chosen commands with their source (`file:line`) and why each is heavy, then the left-out ones with their reasons. Ask where the list goes:

- `.heavy.json` in the checkout root, the default: it travels with the branch to every worktree and to other people. Suggest a commit; do not commit.
- the personal list: only this user on this machine, for all worktrees of the main checkout, nothing to commit.

Write nothing before the user agrees. After a change of the selection, show the final list again; for an existing file, show the diff.

```json
{"commands": [
  "make test",
  {"command": "make ci", "red": ["^First red in "]},
  {"command": "checkall.sh", "unless": ["CHECKALL_CASES="]},
  {"command": "make e2e", "exclusive": true},
  {"command": "make test-unit", "restart": true}
]}
```

Give an entry the object form only for a reason the project shows, and name it in one line:

- `unless`: words of a light form the docs name, such as a run of chosen cases. A word ending in `=` stands for that variable with a value.
- `red`: patterns (RE2) of the first output line that means the run failed, such as a CI script's `First red in` or a runner's `^FAILURES!$`. heavy ends the run at that line.
- `exclusive`: the run needs the whole machine or a shared resource, such as one fixed port or a database the suite resets.
- `restart`: heavy may end the run under lasting memory pressure and start it again. Only for runs that can start over without harm.

In the personal list, keep every other project, key the entry by the main checkout with `~` for home, and leave out `"enabled"` unless the user wants the project list off.

heavy tells each run its cores in `HEAVY_CPUS`, also inside containers. Where a Makefile or script takes its parallelism from the machine (`sysctl -n hw.ncpu`, `nproc`, a fixed `-j`), suggest `JOBS ?= $(or $(HEAVY_CPUS),$(shell sysctl -n hw.ncpu))` at that `file:line`, and change it only after a yes.

## 5. Check

Ask the hook with one listed command:

```bash
printf '{"tool_name":"Bash","cwd":"%s","tool_input":{"command":"%s"}}' "<checkout root>" "<listed command>" | sh "${CLAUDE_PLUGIN_ROOT}/hooks/build.sh" guard
```

The answer's `additionalContext` starts with `Queued behind heavy`. No output means the command does not match. A context with `heavy read a list only in part` names what heavy left out. Report the result in one line.
