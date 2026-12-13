# Agent instructions (agent-base)

Instructions for any coding agent working on agent-base itself. The kits' own instructions are in each kit folder (for example `go/AGENTS.md`) and are installed into other projects; they don't apply here.

## Releases

Projects get kit changes only through releases: `install.sh` installs and upgrades to release tags, not to `main`. A change to a kit or the installer reaches projects once it's tagged.

### Version numbers

Versions count releases. Each of the three segments is a single digit, 0 to 9, and the version is the release number written as `<hundreds>.<tens>.<ones>`:

| Release | Version |
| --- | --- |
| 1st | `0.0.1` |
| 9th | `0.0.9` |
| 10th | `0.1.0` |
| 99th | `0.9.9` |
| 100th | `1.0.0` |

To find the next version, add 1 to the last digit. If a digit goes past 9, set it to 0 and add 1 to the digit on its left. Never skip a number, and never put a two-digit number in a segment (`0.0.10` is wrong; after `0.0.9` comes `0.1.0`).

### Making a release

1. Find the latest tag: `git tag -l 'v*' --sort=-v:refname | head -1`. With no tags, the next version is `0.0.1`.
2. Work out the next version with the rule above.
3. Make sure `main` is clean and pushed.
4. Tag and push: `git tag -a v<version> -m "v<version>"`, then `git push origin v<version>`.
5. Publish it: `gh release create v<version> --title v<version> --notes "<notes>"`. The notes list what changed since the previous tag, in plain words, one bullet per change.
