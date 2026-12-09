#!/bin/sh
# Install or update an agent-base kit in a project.
#
# Usage: install.sh <kit> [project-dir]
#   kit          a folder in agent-base with a manifest (for example: go)
#   project-dir  defaults to the current directory
#
# To update, `git pull` in agent-base and run this again. The installer
# records what it installed in <project>/.agent-base/<kit>.sums, so on a
# rerun it:
#   - installs kit files that are new,
#   - updates kit files you haven't changed,
#   - keeps kit files you've edited or deleted, and tells you,
#   - never touches files that were yours to begin with.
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

kitname=$1
kit="$base/$kitname"
manifest="$kit/manifest"
if [ ! -f "$manifest" ]; then
	echo "error: no kit named '$kitname'. Available kits:" >&2
	list_kits >&2
	exit 1
fi

target=${2:-.}
if [ ! -d "$target" ]; then
	echo "error: $target is not a directory" >&2
	exit 1
fi
target=$(cd "$target" && pwd)

# Check requirements before changing anything.
while read -r a b || [ -n "$a" ]; do
	case "$a" in "" | \#*) continue ;; esac
	if [ "$a" = "require" ] && [ ! -e "$target/$b" ]; then
		echo "error: the $kitname kit needs $b in the project root ($target)." >&2
		exit 1
	fi
done < "$manifest"

state="$target/.agent-base"
sums="$state/$kitname.sums"
first_install=no
mkdir -p "$state"
if [ ! -f "$sums" ]; then
	first_install=yes
	: > "$sums"
fi

hash() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi | cut -d ' ' -f 1
}

# recorded PATH: the hash of the kit file last installed at PATH, if any.
recorded() {
	awk -v p="$1" '$2 == p { print $1 }' "$sums"
}

# record PATH HASH
record() {
	awk -v p="$1" '$2 != p' "$sums" > "$sums.tmp"
	printf '%s %s\n' "$2" "$1" >> "$sums.tmp"
	mv "$sums.tmp" "$sums"
}

installed=""
updated=""
linked=""
kept=""
skipped=""

# place SRC DEST: install or update kit file SRC at project path DEST.
# Returns 1 if DEST is the project's own file (never installed by the kit).
place() {
	p_src="$kit/$1"
	p_dest="$2"
	p_file="$target/$p_dest"
	p_new=$(hash "$p_src")
	p_old=$(recorded "$p_dest")

	if [ ! -e "$p_file" ]; then
		if [ -n "$p_old" ]; then
			# Installed before, then deleted on purpose: respect that.
			if [ "$p_new" != "$p_old" ]; then
				kept="$kept
  $p_dest (you deleted it; the kit has a newer version)"
				record "$p_dest" "$p_new" # report each kit change once
			fi
			return 0
		fi
		mkdir -p "$(dirname "$p_file")"
		cp "$p_src" "$p_file"
		record "$p_dest" "$p_new"
		installed="$installed
  $p_dest"
		return 0
	fi

	p_cur=$(hash "$p_file")
	if [ -z "$p_old" ]; then
		if [ "$p_cur" = "$p_new" ]; then
			record "$p_dest" "$p_new" # identical to the kit: adopt it
			return 0
		fi
		return 1
	fi

	if [ "$p_new" = "$p_old" ]; then
		return 0 # kit file unchanged since last install
	fi
	if [ "$p_cur" = "$p_old" ]; then
		cp "$p_src" "$p_file"
		record "$p_dest" "$p_new"
		updated="$updated
  $p_dest"
	elif [ "$p_cur" = "$p_new" ]; then
		record "$p_dest" "$p_new"
	else
		kept="$kept
  $p_dest (you edited it; compare with $p_src)"
		record "$p_dest" "$p_new" # report each kit change once
	fi
	return 0
}

# link_into FILE PATH: add PATH to FILE's "Linked instructions" section,
# once. The markdown link is for any agent; the @ line is a Claude Code
# import, so Claude loads the file whenever FILE is loaded.
link_into() {
	if grep -qF "@$2" "$1"; then
		return 0
	fi
	if [ -s "$1" ] && [ -n "$(tail -c 1 "$1")" ]; then
		printf '\n' >> "$1"
	fi
	if ! grep -q '^## Linked instructions' "$1"; then
		printf '\n## Linked instructions\n\nThese files are part of this project'"'"'s agent instructions. Read them before working.\n' >> "$1"
	fi
	printf '\n- [%s](%s): %s kit from agent-base\n@%s\n' "$2" "$2" "$kitname" "$2" >> "$1"
	linked="$linked
  $2 (linked from $(basename "$1"))"
}

# Manifest lines are "<src> <dest> [<alt>]". With <alt>, if the project
# has its own <dest>, the kit file goes to <alt> and is linked from <dest>.
while read -r src dest alt || [ -n "$src" ]; do
	case "$src" in "" | \#* | require) continue ;; esac
	if place "$src" "$dest"; then
		continue
	fi
	if [ -n "$alt" ]; then
		if place "$src" "$alt"; then
			link_into "$target/$dest" "$alt"
		else
			skipped="$skipped
  $alt"
		fi
	else
		skipped="$skipped
  $dest"
	fi
done < "$manifest"

echo "$kitname kit in $target"
[ -n "$installed" ] && printf '\nInstalled:%s\n' "$installed"
[ -n "$updated" ] && printf '\nUpdated:%s\n' "$updated"
[ -n "$linked" ] && printf '\nLinked into your existing files:%s\n' "$linked"
[ -n "$kept" ] && printf '\nKept your version (merge the kit changes by hand if you want them):%s\n' "$kept"
[ -n "$skipped" ] && printf '\nSkipped, already your own files (merge by hand from %s):%s\n' "$kit" "$skipped"
if [ -z "$installed$updated$linked$kept$skipped" ]; then
	echo "Already up to date."
fi

# An existing CLAUDE.md was kept. If it doesn't import AGENTS.md, Claude Code
# won't see the kit's instructions, so say how to wire it up.
if [ -f "$kit/CLAUDE.md" ] && [ -f "$target/AGENTS.md" ] && [ -f "$target/CLAUDE.md" ] \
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

if [ "$first_install" = yes ] && [ -f "$kit/post-install.txt" ]; then
	echo
	cat "$kit/post-install.txt"
fi

echo
echo "Commit .agent-base/$kitname.sums with the kit files so updates work for everyone on the project."
