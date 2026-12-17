#!/bin/sh

checksums() {
	if command -v shasum >/dev/null 2>&1 || command -v sha256sum >/dev/null 2>&1; then
		return 0
	fi
	echo "heavy: found neither shasum nor sha256sum on PATH; install one and start the session again" >&2
	return 1
}

stamp() {
	if command -v shasum >/dev/null 2>&1; then
		sum="shasum -a 256"
	else
		sum=sha256sum
	fi
	(cd "$1" && { find . -path ./.git -prune -o -name '*.go' -type f -print; echo ./go.mod; echo ./go.sum; } |
		LC_ALL=C sort | xargs $sum | $sum | cut -d ' ' -f 1)
}

sha256() {
	if command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		sha256sum "$1" | cut -d ' ' -f 1
	fi
}

architecture() {
	case $(uname -m) in
	arm64 | aarch64) echo arm64 ;;
	x86_64 | amd64) echo amd64 ;;
	*) uname -m ;;
	esac
}

take() {
	curl -fsSL --connect-timeout 5 --max-time 60 -o "$1/bin/$3.new.$$" "$2/$3" 2>/dev/null || return 1
	expected=$(sed -n "s/^\([0-9a-f]*\)  $3\$/\1/p" "$1/bin/checksums.new.$$")
	if [ -z "$expected" ] || [ "$expected" != "$(sha256 "$1/bin/$3.new.$$")" ]; then
		echo "heavy: the download of $3 does not match its checksum, so heavy does not use it" >&2
		return 1
	fi
	chmod +x "$1/bin/$3.new.$$"
}

download() {
	command -v curl >/dev/null 2>&1 || return 1
	base=${HEAVY_RELEASES:-https://github.com/andreasisaak/heavy/releases/download}/build-$2
	machine=$(architecture)
	host=heavy-linux-$machine
	helper=
	if vm; then
		host=heavy-darwin-$machine
		helper=heavy-linux-$machine
	fi
	taken=1
	if curl -fsSL --connect-timeout 5 --max-time 20 -o "$1/bin/checksums.new.$$" "$base/checksums.txt" 2>/dev/null &&
		take "$1" "$base" "$host" && { [ -z "$helper" ] || take "$1" "$base" "$helper"; }; then
		mv -f "$1/bin/$host.new.$$" "$1/bin/heavy" && { [ -z "$helper" ] || mv -f "$1/bin/$helper.new.$$" "$1/bin/heavy-linux"; } &&
			echo "$2" >"$1/bin/.stamp" && taken=0
	fi
	/bin/rm -f "$1/bin/checksums.new.$$" "$1/bin/$host.new.$$" "$1/bin/heavy-linux-$machine.new.$$"
	[ "$taken" -eq 0 ] || return 1
	if [ -n "$helper" ]; then
		echo "heavy: downloaded bin/heavy and bin/heavy-linux for ${host#heavy-} from the release build-$2" >&2
	else
		echo "heavy: downloaded bin/heavy for ${host#heavy-} from the release build-$2" >&2
	fi
}

vm() {
	[ "$(uname -s)" != Linux ]
}

built() {
	[ -x "$1/bin/heavy" ] || return 1
	[ -x "$1/bin/heavy-linux" ] || ! vm
}

needed() {
	built "$1" || return 0
	case $2 in
	session-start | monitor) ;;
	*) return 1 ;;
	esac
	[ "$(stamp "$1")" != "$(cat "$1/bin/.stamp" 2>/dev/null)" ]
}

# kill -0 does not reach the build of another user on the same machine; its entry in /proc shows that it lives.
stale() {
	holder=$(cat "$1/pid" 2>/dev/null)
	if [ -n "$holder" ]; then
		if kill -0 "$holder" 2>/dev/null || [ -d "/proc/$holder" ]; then
			return 1
		fi
		return 0
	fi
	empty=$((empty + 1))
	[ "$empty" -gt 3 ]
}

claim() {
	mkdir -p "$1" 2>/dev/null || return 1
	(
		set -C
		echo $$ >"$1/pid"
	) 2>/dev/null
}

lock() {
	empty=0
	until claim "$1"; do
		if stale "$1"; then
			echo "heavy: the build lock names process ${holder:-none}, which does not run; taking the lock over" >&2
			/bin/rm -f "$1/pid" && continue
		fi
		sleep 1
	done
}

unlock() {
	/bin/rm -f "$1/pid"
	rmdir "$1" 2>/dev/null
	return 0
}

settle() {
	empty=0
	while [ -e "$1/pid" ] && ! stale "$1"; do
		sleep 1
	done
}

build() {
	root=$1
	checksums || return 1
	mkdir -p "$root/bin" || return 1
	lock "$root/bin/.build.lock"
	status=0
	if needed "$root" "$2"; then
		fresh=$(stamp "$root")
		if download "$root" "$fresh"; then
			:
		elif ! command -v go >/dev/null 2>&1; then
			echo "heavy: found no build of these sources to download and no go on PATH; wait a few minutes for the build on GitHub, or install Go 1.27 (https://go.dev/dl/, on a Mac: brew install go), and start the session again" >&2
			status=1
		elif vm; then
			echo "heavy: building bin/heavy and bin/heavy-linux with $(command -v go)" >&2
			(cd "$root" &&
				go build -trimpath -o "bin/heavy.new.$$" ./cmd/heavy &&
				GOOS=linux CGO_ENABLED=0 go build -trimpath -o "bin/heavy-linux.new.$$" ./cmd/heavy &&
				mv -f "bin/heavy.new.$$" bin/heavy && mv -f "bin/heavy-linux.new.$$" bin/heavy-linux &&
				echo "$fresh" >bin/.stamp) || status=2
		else
			echo "heavy: building bin/heavy with $(command -v go)" >&2
			(cd "$root" &&
				go build -trimpath -o "bin/heavy.new.$$" ./cmd/heavy &&
				mv -f "bin/heavy.new.$$" bin/heavy &&
				echo "$fresh" >bin/.stamp) || status=2
		fi
		if [ "$status" -eq 2 ]; then
			/bin/rm -f "$root/bin/heavy.new.$$" "$root/bin/heavy-linux.new.$$"
			echo "heavy: building heavy failed; the go output above says why" >&2
			status=1
		fi
	fi
	unlock "$root/bin/.build.lock"
	return "$status"
}

start() {
	input=$(cat)
	if [ -x "$1/bin/heavy" ]; then
		printf '%s' "$input" | HEAVY_CLAUDE_PID=$PPID "$1/bin/heavy" --hook session-start
		hooked=$?
		if needed "$1" session-start && ! build "$1" session-start; then
			echo "heavy: running the bin/heavy of the last build meanwhile" >&2
		fi
		return "$hooked"
	fi
	environment "$1" "$input"
	build "$1" session-start || return 1
	printf '%s' "$input" | HEAVY_CLAUDE_PID=$PPID exec "$1/bin/heavy" --hook session-start
}

environment() {
	[ -n "${CLAUDE_ENV_FILE-}" ] || return 0
	session=$(printf '%s' "$2" | sed -n 's/.*"session_id"[[:space:]]*:[[:space:]]*"\([A-Za-z0-9_-]*\)".*/\1/p' | head -n 1)
	[ -n "$session" ] || return 0
	state=${HEAVY_STATE_DIRECTORY:-$HOME/.cache/heavy}
	if [ ! -L "$state/current" ]; then
		mkdir -p "$state" && ln -s "$1" "$state/current"
	fi
	shims=$(quote "$state/current/shims")
	printf 'case "$PATH" in %s:*) ;; *) export PATH=%s:"$PATH" ;; esac\nexport HEAVY_SESSION=%s\n' "$shims" "$shims" "$session" >>"$CLAUDE_ENV_FILE"
}

quote() {
	case $1 in
	*[!A-Za-z0-9@%+=:,./_-]*) printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")" ;;
	*) printf '%s' "$1" ;;
	esac
}

main() {
	mode=${1-}
	case $mode in
	session-start | guard | step | stop | monitor | stamp) ;;
	*)
		echo "heavy: build.sh takes the mode session-start, guard, step, stop, monitor or stamp, got $mode" >&2
		return 64
		;;
	esac
	root=$(cd "$(dirname "$0")/.." && pwd -P) || return 1
	if [ "$mode" = stamp ]; then
		checksums && stamp "$root"
		return
	fi
	if [ "$mode" = session-start ]; then
		start "$root"
		return
	fi
	if [ "$mode" = monitor ]; then
		settle "$root/bin/.build.lock"
	fi
	if needed "$root" "$mode" && ! build "$root" "$mode"; then
		if [ ! -x "$root/bin/heavy" ]; then
			case $mode in
			guard | step | stop) return 2 ;;
			esac
			return 1
		fi
		echo "heavy: running the bin/heavy of the last build meanwhile" >&2
	fi
	if [ "$mode" = monitor ]; then
		exec "$root/bin/heavy" --monitor
	fi
	exec "$root/bin/heavy" --hook "$mode"
}

main "$@"; exit
