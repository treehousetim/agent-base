#!/bin/sh
# Installs the base command from a GitHub release.
#
#   /bin/sh -c "$(curl -fsSL https://github.com/treehousetim/agent-base/releases/latest/download/install.sh)"
#
# Run it again to update. Settings, as environment variables:
#   BASE_VERSION      the release to install, such as v0.0.3 (default: the latest)
#   BASE_INSTALL_DIR  where to put the binary (default: /usr/local/bin if you
#                     can write to it, otherwise ~/.local/bin)
set -eu

# Everything is in main, called on the last line, so a download that was
# cut short runs nothing.
main() {
	repo="treehousetim/agent-base"
	releases="https://github.com/$repo/releases"

	fail() {
		echo "install: $1" >&2
		exit 1
	}

	command -v curl >/dev/null 2>&1 || fail "curl is needed and wasn't found"
	command -v tar >/dev/null 2>&1 || fail "tar is needed and wasn't found"

	case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) fail "this script supports macOS and Linux. On Windows, run install.ps1 in PowerShell: see https://github.com/$repo#install-with-base" ;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "no binary is published for $(uname -m). See $releases" ;;
	esac

	version="${BASE_VERSION:-}"
	if [ -z "$version" ]; then
		# The latest release's page redirects to .../releases/tag/<version>.
		latest="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest")" ||
			fail "couldn't reach $releases"
		version="${latest##*/tag/}"
	fi
	case "$version" in
	v[0-9]*.[0-9]*.[0-9]*) ;;
	*) fail "couldn't work out the version to install (got \"$version\")" ;;
	esac

	archive="agent-base_${version#v}_${os}_${arch}.tar.gz"
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT

	curl -fsSL -o "$tmp/$archive" "$releases/download/$version/$archive" ||
		fail "couldn't download $archive for $version"
	curl -fsSL -o "$tmp/checksums.txt" "$releases/download/$version/checksums.txt" ||
		fail "couldn't download the checksums for $version"

	want="$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")"
	[ -n "$want" ] || fail "$archive isn't listed in the checksums for $version"
	if command -v sha256sum >/dev/null 2>&1; then
		got="$(sha256sum "$tmp/$archive" | awk '{ print $1 }')"
	elif command -v shasum >/dev/null 2>&1; then
		got="$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')"
	else
		fail "sha256sum or shasum is needed to check the download"
	fi
	[ "$got" = "$want" ] || fail "the download's checksum doesn't match, so nothing was installed"

	tar -xzf "$tmp/$archive" -C "$tmp" base

	dir="${BASE_INSTALL_DIR:-}"
	if [ -z "$dir" ]; then
		if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
			dir=/usr/local/bin
		else
			dir="$HOME/.local/bin"
		fi
	fi
	mkdir -p "$dir"
	# Copy, then rename, so a running base is never half replaced.
	cp "$tmp/base" "$dir/.base.new"
	chmod 755 "$dir/.base.new"
	mv "$dir/.base.new" "$dir/base"

	echo "Installed base $version to $dir/base"
	case ":$PATH:" in
	*":$dir:"*) ;;
	*)
		echo
		echo "$dir isn't on your PATH. Add this line to your shell's startup file:"
		echo
		echo "  export PATH=\"$dir:\$PATH\""
		;;
	esac
}

main "$@"
