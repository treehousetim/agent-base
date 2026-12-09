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

if [ -f "$kit/post-install.txt" ]; then
	echo
	cat "$kit/post-install.txt"
fi
