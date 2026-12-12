#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

sh -n hooks/build.sh
jq empty .claude-plugin/plugin.json .claude-plugin/marketplace.json hooks/hooks.json monitors/monitors.json .claude/settings.json
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "check: gofmt wants to change these files:" >&2
	echo "$unformatted" >&2
	exit 1
fi
go vet ./...
GOOS=linux go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go run ./scripts/doccheck
go test ./...
echo "check: green"
