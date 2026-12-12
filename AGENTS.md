# heavy

A Claude Code plugin and its own marketplace. One Go binary queues the heavy commands of every session on a machine behind a daemon. README.md covers its use.

## Rules

- Write the failing test first and watch it fail for the expected reason.
- Tests use the test kit for state folders, homes and fake programs. They never touch the real queue, herdr or plugin data.
- Test names describe behaviour, and assertions compare whole values.
- Code, comments, command output, hook texts and skills are English.
- Platform code sits behind build tags. Code that parses proc or cgroup files takes its root folder as an argument, so the Mac tests cover it.
- Probe Claude Code with a real session before you build on its behaviour. Its print mode differs from the interactive program.
- A daemon built here serves every session on the machine. Give a probe its own state folder, or it reaches the real queue.

## Commands

```bash
sh scripts/check.sh            # format, vet, staticcheck, Markdown rules, tests
go run ./scripts/doccheck      # the Markdown rules alone
docker run --rm -v heavy-probe-home:/home/t golang:1.27 chown 1000:1000 /home/t   # once: a home for the Linux tests
docker run --rm --init -u 1000:1000 -e HOME=/home/t -v heavy-probe-home:/home/t -v "$PWD":/src -w /src golang:1.27 go test ./...   # the tests on Linux, without root
go test -tags integration ./internal/helper/... ./internal/sampler/... ./internal/procs/...   # needs a running OrbStack
claude plugin validate .
claude --plugin-dir . --settings '{"enabledPlugins":{"heavy@heavy":false}}'   # a session with this checkout as its plugin
```

## Release

Raise the version in the plugin manifest. The user pushes the main branch. Sessions with auto-update install the new version, and the first one downloads the build GitHub made of it.
