#!/usr/bin/env bash
# gc-test.sh checks that an agent Irie started keeps reporting after Irie
# is upgraded through Nix and the old build is collected as garbage
# (nix/irie.nix, IRIE_BIN). It runs Irie from a Nix profile in a throwaway
# sandbox, as docs/demo/setup.sh makes one: its own HOME, XDG directories
# and tmux sockets, and nothing of the caller's environment, so the
# caller's own Irie is never touched. The agent is the repo's fakeagent,
# which runs the hooks Irie gave it as Claude Code would.
#
#   1. build A, this checkout's package with a build id of the test's own,
#      so a store path nothing else refers to, goes into a new profile, and
#      the agent starts under it
#   2. the profile is upgraded to build B, the same with another build id; `irie up` then restarts Irie's own
#      parts with B, and the profile's history is dropped
#   3. A is collected as garbage. The agent's own `irie host` still runs
#      A's binary, which keeps A alive: Nix finds it in /proc on Linux and
#      through lsof on macOS
#   4. the agent takes a turn, and its hooks must still reach Irie
#   5. once the agent is closed, A must be garbage: nothing else of Irie's
#      may hold an old build
#
#   nix develop -c nix/gc-test.sh
#
# It needs nix with flakes, and go and tmux, which the dev shell has. It
# deletes the two builds it made from the Nix store when it is done, and
# the sandbox, unless IRIE_GC_KEEP is set, which keeps both to look at.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/.." && pwd)

die() { echo "gc-test.sh: $*" >&2; exit 1; }
say() { echo "gc-test.sh: $*"; }

for t in nix go tmux git; do
	command -v "$t" >/dev/null || die "$t is not installed (run it in nix develop)"
done

root=$(mktemp -d /tmp/irie-nixgc.XXXXXX)
root=$(cd "$root" && pwd -P) # macOS: /tmp is /private/tmp
home=$root/home/alice
profile=$root/profile
socket=irie-nixgc-${root##*.}
a='' b='' watch=''

# in_sandbox runs a command with the sandbox's environment and nothing of
# the caller's: an IRIE_BIN, say, would point at the caller's own Irie.
in_sandbox() {
	# shellcheck disable=SC2016 # expanded by the inner sh
	env -i /bin/sh -c '. "$0/env.sh" && exec "$@"' "$root" "$@"
}

# collect deletes P and what refers to it, such as the store paths of the
# profile's dropped generations, as a full nix-collect-garbage would, and
# no more: nix store delete refuses a path that something keeps alive.
collect() {
	# shellcheck disable=SC2046 # one store path a line, no spaces
	nix store delete $(nix-store --query --referrers "$1") "$1"
}

cleanup() {
	set +e
	if [ -n "${IRIE_GC_KEEP:-}" ]; then say "kept $root"; return; fi
	if [ -f "$root/env.sh" ]; then
		in_sandbox tmux -L "$socket" kill-server >/dev/null 2>&1
		if [ -n "$watch" ]; then kill "$watch" 2>/dev/null; fi
	fi
	rm -f "$profile"* # the profile's links, so the builds can go
	for p in "$a" "$b"; do
		if [ -n "$p" ] && [ -e "$p" ]; then collect "$p" >/dev/null 2>&1; fi
	done
	# Irie seals its skills' folders read-only, which rm cannot empty.
	for _ in 1 2 3 4 5; do
		chmod -R u+w "$root" 2>/dev/null
		rm -rf "$root" 2>/dev/null && return
		sleep 1
	done
}
trap cleanup EXIT

# The two builds, with build ids of this run's own, so store paths that no
# other run, nor anything else, refers to. Neither gets a result link: once
# the profile lets go of one, only a running process can keep it alive.
run=${root##*.}
flake=git+file://$repo
build() {
	nix build --no-link --print-out-paths --impure --expr "
		let p = (builtins.getFlake \"$flake\").packages.\${builtins.currentSystem}.irie;
		in $1"
}
say "building A"
a=$(build "p.overrideAttrs (o: { ldflags = o.ldflags ++ [ \"-buildid=gc-test-A-$run\" ]; })")
say "building B"
b=$(build "p.overrideAttrs (o: { ldflags = o.ldflags ++ [ \"-buildid=gc-test-B-$run\" ]; })")
[ "$a" != "$b" ] || die "A and B are the same store path: $a"

mkdir -p "$root/bin" "$root/run" "$root/tmp" "$home"
chmod 700 "$root/run"
(cd "$repo" && go build -trimpath -o "$root/bin/fakeagent" ./internal/testutil/fakeagent)
# The sandbox's PATH names no directory of the caller's: the tools it needs
# join it as links. Irie finds tmux through its wrapper; cleanup needs it.
for t in git tmux; do ln -s "$(command -v "$t")" "$root/bin/$t"; done

# A UTF-8 locale this machine has: macOS has no C.UTF-8. grep reads to the
# end: with -q, pipefail would take locale's SIGPIPE for a miss.
if locale -a 2>/dev/null | grep -ix 'c\.utf-\{0,1\}8' >/dev/null; then lang=C.UTF-8; else lang=en_US.UTF-8; fi

# Irie comes from the profile, first on PATH, as after nix profile install.
cat >"$root/env.sh" <<EOF
export HOME='$home' USER=alice LOGNAME=alice SHELL=/bin/sh
export PATH='$profile/bin:$root/bin:/usr/bin:/bin:/usr/sbin:/sbin'
export XDG_CONFIG_HOME='$home/.config' XDG_STATE_HOME='$home/.local/state'
export XDG_DATA_HOME='$home/.local/share' XDG_CACHE_HOME='$home/.cache'
export XDG_RUNTIME_DIR='$root/run' TMUX_TMPDIR='$root/run' TMPDIR='$root/tmp'
export LANG=$lang LC_ALL=$lang TZ=UTC
export IRIE_FAKE_LOG='$root/agent.ndjson'
EOF
mkdir -p "$home/.config/irie"
cat >"$home/.config/irie/config.toml" <<EOF
[profiles.fake]
command = "$root/bin/fakeagent"

[tmux]
socket = "$socket"
EOF

profile_add() {
	nix profile add --profile "$profile" "$1" 2>/dev/null ||
		nix profile install --profile "$profile" "$1"
}

# 1. The agent starts under A.
profile_add "$a"
in_sandbox irie up >"$root/up-a.log" 2>&1 || { cat "$root/up-a.log"; die "irie up failed under A"; }
id=$(in_sandbox irie ctl spawn --wait --cwd "$home" +fake prompt) || die "the agent did not start"
say "agent $id started under A"

settings=$(find "$root" -name claude-settings.json -path "*/$id/*" | head -n 1)
[ -n "$settings" ] || die "no claude-settings.json for $id"
hook=$(grep -o '"command": *"[^"]* hook"' "$settings" | head -n 1 || true)
say "the agent's hooks run: ${hook:-nothing}"
case $hook in
*"$profile/bin/irie"*) ;;
*) die "the agent's hooks should run $profile/bin/irie, which follows upgrades, not a store path" ;;
esac

# 2. Upgrade to B, and Irie's own parts restart with it.
nix profile remove --profile "$profile" --all >/dev/null
profile_add "$b"
nix profile wipe-history --profile "$profile" >/dev/null
in_sandbox irie up >"$root/up-b.log" 2>&1 || { cat "$root/up-b.log"; die "irie up failed under B"; }
say "upgraded to B"

# 3. Collect A, as nix-collect-garbage would. While the agent runs, A may
# stay: its host runs A's binary.
if collect "$a" >"$root/delete.log" 2>&1; then
	say "A collected"
elif grep -q 'still alive' "$root/delete.log"; then
	say "A kept: something still running uses it"
else
	cat "$root/delete.log" >&2
	die "deleting A failed"
fi

# 4. A turn: UserPromptSubmit and Stop, through the hooks it started with.
# A hook that cannot reach Irie still exits 0, so the turn must also reach
# the core: as events whose source is the hook.
in_sandbox irie ctl watch --session "$id" >"$root/watch.ndjson" 2>&1 &
watch=$!
sleep 1
before=$(wc -l <"$root/agent.ndjson")
in_sandbox irie ctl send "$id" "after the upgrade" >/dev/null || die "irie ctl send failed"
turn='' seen=''
for _ in $(seq 1 30); do
	turn=$(tail -n +"$((before + 1))" "$root/agent.ndjson")
	seen=$(grep '"hook"' "$root/watch.ndjson" | grep '"turn.ended"' || true)
	if grep -q '"Stop"' <<<"$turn" && [ -n "$seen" ]; then break; fi
	sleep 1
done
kill "$watch" 2>/dev/null || true
watch=''
grep -q '"Stop"' <<<"$turn" || { echo "$turn" >&2; die "the agent's turn did not finish"; }
if grep -Eq '"(exit|code)": *[1-9]|not found|No such file' <<<"$turn"; then
	echo "$turn" >&2
	die "a hook failed after the upgrade"
fi
if [ -z "$seen" ]; then
	cat "$root/watch.ndjson" >&2
	die "the agent's hooks ran but Irie heard no turn.ended from them"
fi
say "the agent's hooks still report after the upgrade and the garbage collection"

# 5. With the agent gone, nothing may keep A.
in_sandbox irie ctl close "$id" >/dev/null || die "irie ctl close failed"
if [ -e "$a" ]; then
	gone=
	for _ in $(seq 1 30); do
		if collect "$a" >"$root/delete.log" 2>&1; then gone=1; break; fi
		sleep 1
	done
	if [ -z "$gone" ]; then
		cat "$root/delete.log" >&2
		nix-store --query --roots "$a" >&2 || true
		die "A was still alive 30s after its agent closed"
	fi
fi
say "A collected once its agent closed"
