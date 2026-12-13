#!/bin/sh
# Install, upgrade or pin an agent-base kit in a project.
#
# Usage:
#   install.sh <kit>[@<version>] [project-dir]
#   install.sh upgrade [project-dir]
#
#   kit          a folder in agent-base with a manifest (for example: go)
#   version      a release tag such as v0.0.2. Defaults to the latest
#                release. Any git ref (main, a commit) also works, for
#                trying kit changes before they're released.
#   upgrade      moves every kit installed in the project to the latest
#                release
#   project-dir  defaults to the current directory
#
# Kit files are read from this clone's git history at the requested
# version, so the clone stays on whatever branch it's on.
#
# In the project, the installer keeps .agent-base/:
#   <kit>.md       the kit's agent instructions
#   <kit>.version  the version installed
#   <kit>.sums     hashes of the kit files it installed, so a rerun:
#                    - installs kit files that are new,
#                    - updates kit files you haven't changed,
#                    - keeps kit files you've edited or deleted, and says so,
#                    - never touches files that were yours to begin with.
# It also keeps a managed section at the very top of AGENTS.md that lists
# each kit, its version and its instructions file.
set -eu

base=$(cd "$(dirname "$0")" && pwd)
home_url="https://github.com/treehousetim/agent-base"
start_marker="<!-- agent-base:start -->"
end_marker="<!-- agent-base:end -->"

list_kits() {
	for m in "$base"/*/manifest; do
		[ -f "$m" ] && echo "  $(basename "$(dirname "$m")")"
	done
}

usage() {
	echo "usage: $0 <kit>[@<version>] [project-dir]" >&2
	echo "       $0 upgrade [project-dir]" >&2
	echo "kits:" >&2
	list_kits >&2
	exit 1
}

[ $# -ge 1 ] || usage

if ! git -C "$base" rev-parse --git-dir >/dev/null 2>&1; then
	echo "error: $base isn't a git clone. The installer reads kit versions from its history." >&2
	exit 1
fi

project_dir() {
	if [ ! -d "$1" ]; then
		echo "error: $1 is not a directory" >&2
		exit 1
	fi
	(cd "$1" && pwd)
}

fetched=no
fetch_releases() {
	[ "$fetched" = yes ] && return 0
	fetched=yes
	git -C "$base" fetch -q --tags origin 2>/dev/null ||
		echo "note: couldn't check for new releases; using the ones already in $base" >&2
}

releases() {
	git -C "$base" tag -l 'v*.*.*' --sort=-v:refname
}

latest_release() {
	l=$(releases | head -1)
	if [ -z "$l" ]; then
		echo "error: no releases found in $base" >&2
		exit 1
	fi
	echo "$l"
}

# --- upgrade: every installed kit to the latest release -------------------

if [ "$1" = upgrade ]; then
	target=$(project_dir "${2:-.}")
	fetch_releases
	latest=$(latest_release)
	found=no
	for s in "$target"/.agent-base/*.sums; do
		[ -f "$s" ] || continue
		[ "$found" = yes ] && echo
		found=yes
		"$0" "$(basename "$s" .sums)@$latest" "$target"
	done
	if [ "$found" = no ]; then
		echo "error: no agent-base kits are installed in $target" >&2
		exit 1
	fi
	exit 0
fi

# --- install one kit at one version ---------------------------------------

case "$1" in
*@*) kitname=${1%%@*} ref=${1#*@} ;;
*) kitname=$1 ref= ;;
esac
case "$kitname" in "" | .* | */*) usage ;; esac

if [ -z "$ref" ]; then
	fetch_releases
	ref=$(latest_release)
fi
if ! git -C "$base" rev-parse -q --verify "$ref^{commit}" >/dev/null; then
	fetch_releases
	if ! git -C "$base" rev-parse -q --verify "$ref^{commit}" >/dev/null; then
		echo "error: agent-base has no version '$ref'. Releases:" >&2
		releases | sed 's/^/  /' >&2
		exit 1
	fi
fi
if ! git -C "$base" cat-file -e "$ref:$kitname/manifest" 2>/dev/null; then
	echo "error: no kit named '$kitname' in $ref. Kits in $ref:" >&2
	git -C "$base" ls-tree --name-only "$ref" | while read -r d; do
		git -C "$base" cat-file -e "$ref:$d/manifest" 2>/dev/null && echo "  $d"
	done >&2
	exit 1
fi
version=$(git -C "$base" describe --tags --always "$ref")

target=$(project_dir "${2:-.}")

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$base" archive "$ref" "$kitname" | tar -x -C "$tmp"
kit="$tmp/$kitname"
manifest="$kit/manifest"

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
verfile="$state/$kitname.version"
agents="$target/AGENTS.md"
first_install=no
previous=""
mkdir -p "$state"
if [ ! -f "$sums" ]; then
	first_install=yes
	: > "$sums"
fi
[ -f "$verfile" ] && previous=$(cat "$verfile")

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

# forget PATH: stop tracking PATH as a kit file.
forget() {
	awk -v p="$1" '$2 != p' "$sums" > "$sums.tmp"
	mv "$sums.tmp" "$sums"
}

installed=""
updated=""
removed=""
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
  $p_dest (you deleted it; this version changes it)"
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
  $p_dest (you edited it; compare with: git -C $base show $version:$kitname/$1)"
		record "$p_dest" "$p_new" # report each kit change once
	fi
	return 0
}

# --- move v0.0.1 installs to the .agent-base/ layout ----------------------
#
# v0.0.1 installed a kit's instructions as AGENTS.md, or, when the project
# had its own AGENTS.md, as agent-rules/<kit>.md linked from a "Linked
# instructions" section at the end of AGENTS.md.

old_sentence="These files are part of this project's agent instructions. Read them before working."

# old_link_lines FILE: print FILE's v0.0.1 "Linked instructions" lines.
# old_link_lines -v FILE: print everything else, minus trailing blank lines.
old_link_lines() {
	o_invert=0
	if [ "$1" = -v ]; then
		o_invert=1
		shift
	fi
	awk -v inv="$o_invert" -v sent="$old_sentence" '
		function old(l) {
			return l == "## Linked instructions" || l == sent ||
				l ~ /^- \[agent-rules\/[^]]*\]\(agent-rules\/[^)]*\): .* kit from agent-base$/ ||
				l ~ /^@agent-rules\//
		}
		inv == 0 { if (old($0)) print; next }
		old($0) { next }
		/^[[:space:]]*$/ { blanks = blanks $0 "\n"; next }
		{ printf "%s", blanks; blanks = ""; print }
	' "$1"
}

# unlink_old PATH: remove PATH's v0.0.1 link from AGENTS.md, and the
# "Linked instructions" heading once no links are left under it.
unlink_old() {
	[ -f "$agents" ] || return 0
	awk -v p="$1" '
		index($0, "- [" p "](" p "): ") == 1 { next }
		$0 == "@" p { next }
		{ print }
	' "$agents" > "$agents.tmp"
	if ! grep -q 'kit from agent-base$' "$agents.tmp"; then
		awk -v sent="$old_sentence" '
			$0 == "## Linked instructions" || $0 == sent { next }
			/^[[:space:]]*$/ { blanks = blanks $0 "\n"; next }
			{ printf "%s", blanks; blanks = ""; print }
		' "$agents.tmp" > "$agents.tmp2"
		mv "$agents.tmp2" "$agents.tmp"
	fi
	mv "$agents.tmp" "$agents"
}

migrate_old_layout() {
	m_path="agent-rules/$kitname.md"
	m_old=$(recorded "$m_path")
	if [ -n "$m_old" ]; then
		m_file="$target/$m_path"
		if [ -f "$m_file" ] && [ "$(hash "$m_file")" != "$m_old" ]; then
			kept="$kept
  $m_path (old location, and you edited it. The kit's instructions are now in .agent-base/$kitname.md: move your changes there or delete it)"
		else
			rm -f "$m_file"
			rmdir "$target/agent-rules" 2>/dev/null || true
			unlink_old "$m_path"
			removed="$removed
  $m_path (moved to .agent-base/$kitname.md)"
		fi
		forget "$m_path"
	fi

	m_old=$(recorded AGENTS.md)
	if [ -n "$m_old" ]; then
		if [ -f "$agents" ]; then
			old_link_lines -v "$agents" > "$tmp/stripped"
			if [ "$(hash "$tmp/stripped")" = "$m_old" ]; then
				# Only the kit's text plus v0.0.1 links: keep just the links.
				old_link_lines "$agents" > "$tmp/links"
				mv "$tmp/links" "$agents"
				removed="$removed
  the $kitname instructions in AGENTS.md (moved to .agent-base/$kitname.md)"
			else
				kept="$kept
  AGENTS.md (it holds the $kitname instructions, which you edited. They're now in .agent-base/$kitname.md: remove the duplicate text from AGENTS.md by hand)"
			fi
		fi
		forget AGENTS.md
	fi
}

migrate_old_layout

# --- install the kit's files ----------------------------------------------

# Manifest lines are "<src> <dest>". The kit's AGENTS.md is never listed:
# it always goes to .agent-base/<kit>.md. (v0.0.1 manifests did list it,
# with a third column; both are ignored here.)
while read -r src dest _ || [ -n "$src" ]; do
	case "$src" in "" | \#* | require | AGENTS.md) continue ;; esac
	if ! place "$src" "$dest"; then
		skipped="$skipped
  $dest (kit version: git -C $base show $version:$kitname/$src)"
	fi
done < "$manifest"

if [ -f "$kit/AGENTS.md" ] && ! place AGENTS.md ".agent-base/$kitname.md"; then
	skipped="$skipped
  .agent-base/$kitname.md (kit version: git -C $base show $version:$kitname/AGENTS.md)"
fi

echo "$version" > "$verfile"

# --- the managed section at the top of AGENTS.md --------------------------

write_section() {
	echo "$start_marker"
	echo "## agent-base kits"
	echo
	echo "This section is managed by [agent-base]($home_url). Its installer rewrites it, so make changes outside it."
	echo
	echo "These kit instructions are part of this project's agent instructions. Read them before working."
	echo
	for v in "$state"/*.version; do
		k=$(basename "$v" .version)
		[ -f "$state/$k.md" ] && echo "- [$k $(cat "$v")](.agent-base/$k.md)"
	done
	echo
	for v in "$state"/*.version; do
		k=$(basename "$v" .version)
		[ -f "$state/$k.md" ] && echo "@.agent-base/$k.md"
	done
	echo "$end_marker"
}

agents_changed=no
if ls "$state"/*.md >/dev/null 2>&1; then
	write_section > "$tmp/section"
	if [ -f "$agents" ] && grep -qxF "$start_marker" "$agents"; then
		awk -v sf="$tmp/section" -v s="$start_marker" -v e="$end_marker" '
			$0 == s { while ((getline l < sf) > 0) print l; skip = 1; next }
			skip && $0 == e { skip = 0; next }
			!skip { print }
		' "$agents" > "$tmp/agents"
	elif [ -f "$agents" ] && grep -q '[^[:space:]]' "$agents"; then
		{ cat "$tmp/section"; echo; cat "$agents"; } > "$tmp/agents"
	else
		cp "$tmp/section" "$tmp/agents"
	fi
	if [ ! -f "$agents" ] || ! cmp -s "$tmp/agents" "$agents"; then
		cp "$tmp/agents" "$agents"
		agents_changed=yes
	fi
fi

# --- report ---------------------------------------------------------------

if [ "$first_install" = yes ]; then
	echo "$kitname $version installed in $target"
elif [ "$previous" = "$version" ]; then
	echo "$kitname $version in $target"
elif [ -z "$previous" ]; then
	echo "$kitname upgraded to $version in $target"
else
	echo "$kitname $previous -> $version in $target"
fi
[ -n "$installed" ] && printf '\nInstalled:%s\n' "$installed"
[ -n "$updated" ] && printf '\nUpdated:%s\n' "$updated"
[ -n "$removed" ] && printf '\nMoved:%s\n' "$removed"
[ "$agents_changed" = yes ] && printf '\nUpdated the agent-base section at the top of AGENTS.md.\n'
[ -n "$kept" ] && printf '\nKept your version (merge the kit changes by hand if you want them):%s\n' "$kept"
[ -n "$skipped" ] && printf '\nSkipped, already your own files (merge by hand):%s\n' "$skipped"
if [ -z "$installed$updated$removed$kept$skipped" ] && [ "$agents_changed" = no ]; then
	echo "Already up to date."
fi

# Claude Code reads AGENTS.md only through a CLAUDE.md that imports it.
if [ ! -f "$target/CLAUDE.md" ]; then
	cat <<'EOF'

ACTION NEEDED: CLAUDE.md
  This project has no CLAUDE.md, so Claude Code won't load AGENTS.md or
  the kit instructions it imports. To create one from the project root:

    printf '@AGENTS.md\n' > CLAUDE.md
EOF
elif ! grep -q '^@AGENTS\.md' "$target/CLAUDE.md"; then
	cat <<'EOF'

ACTION NEEDED: CLAUDE.md
  This project's CLAUDE.md doesn't import AGENTS.md, so Claude Code won't
  load the kit instructions until you add this line at the top of CLAUDE.md:

    @AGENTS.md

  To add it from the project root:

    printf '@AGENTS.md\n\n' | cat - CLAUDE.md > CLAUDE.md.new && mv CLAUDE.md.new CLAUDE.md
EOF
	if [ -f "$kit/CLAUDE.md" ]; then
		cat <<EOF

  Also worth copying: the Skills, Subagents and Hooks sections from the
  kit's CLAUDE.md (git -C $base show $version:$kitname/CLAUDE.md), so
  Claude knows when to use them.
EOF
	fi
fi

if [ "$first_install" = yes ] && [ -f "$kit/post-install.txt" ]; then
	echo
	cat "$kit/post-install.txt"
fi

echo
echo "Commit .agent-base/ and AGENTS.md with the kit files, so the next person to run the installer gets the same result."
