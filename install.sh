#!/bin/sh
# Install an agents-base kit into a project.
#
# Usage: install.sh <kit> [project-dir]
#   kit          a folder in agents-base with a manifest (for example: go)
#   project-dir  defaults to the current directory
#
# Each kit's manifest lists what to copy. Files that already exist in the
# project are never overwritten; they're skipped and listed so you can merge
# by hand.
set -eu

base=$(cd "$(dirname "$0")" && pwd)

list_kits() {
	for m in "$base"/*/manifest; do
		[ -f "$m" ] && echo "  $(basename "$(dirname "$m")")"
	done
}

if [ $# -lt 1 ]; then
	echo "usage: $0 <kit> [project-dir]" >&2
	echo "kits:" >&2
	list_kits >&2
	exit 1
fi

kit="$base/$1"
manifest="$kit/manifest"
if [ ! -f "$manifest" ]; then
	echo "error: no kit named '$1'. Available kits:" >&2
	list_kits >&2
	exit 1
fi

target=${2:-.}
if [ ! -d "$target" ]; then
	echo "error: $target is not a directory" >&2
	exit 1
fi
target=$(cd "$target" && pwd)

# First pass: check requirements before copying anything.
while read -r a b || [ -n "$a" ]; do
	case "$a" in "" | \#*) continue ;; esac
	if [ "$a" = "require" ] && [ ! -e "$target/$b" ]; then
		echo "error: the $1 kit needs $b in the project root ($target)." >&2
		exit 1
	fi
done < "$manifest"

installed=""
skipped=""

while read -r src dest || [ -n "$src" ]; do
	case "$src" in "" | \#* | require) continue ;; esac
	if [ -e "$target/$dest" ]; then
		skipped="$skipped
  $dest"
		continue
	fi
	mkdir -p "$(dirname "$target/$dest")"
	cp "$kit/$src" "$target/$dest"
	installed="$installed
  $dest"
done < "$manifest"

echo "Installed the $1 kit into $target:${installed:-
  (nothing new)}"
if [ -n "$skipped" ]; then
	echo
	echo "Skipped (already in the project; merge by hand from $kit):$skipped"
fi

# An existing CLAUDE.md was kept. If it doesn't import AGENTS.md, Claude Code
# won't see the kit's instructions, so say how to wire it up.
if [ -f "$kit/CLAUDE.md" ] && [ -f "$target/AGENTS.md" ] \
	&& ! cmp -s "$kit/CLAUDE.md" "$target/CLAUDE.md" \
	&& ! grep -q '^@AGENTS\.md' "$target/CLAUDE.md"; then
	cat <<EOF

ACTION NEEDED: CLAUDE.md
  This project already has a CLAUDE.md, so the installer left it alone.
  It doesn't import AGENTS.md, so Claude Code won't load the kit's
  instructions until you add this line at the top of CLAUDE.md:

    @AGENTS.md

  To add it from the project root:

    printf '@AGENTS.md\n\n' | cat - CLAUDE.md > CLAUDE.md.new && mv CLAUDE.md.new CLAUDE.md

  Also worth copying: the Skills, Subagents and Hooks sections from
  $kit/CLAUDE.md, so Claude knows when to use them.
EOF
fi

if [ -f "$kit/post-install.txt" ]; then
	echo
	cat "$kit/post-install.txt"
fi
