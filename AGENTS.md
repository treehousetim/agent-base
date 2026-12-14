# Agent instructions (agent-base)

Instructions for any coding agent working on agent-base itself. `base.md`, `start.md` and the files in `lang/`, `stack/` and `area/` are the product: text that goes into other projects. They don't apply here.

## Writing modules

- `base.md` names no language or framework. Keep it under about 60 lines.
- A module is one file of up to 30 lines. Shorter is fine.
- A rule earns its line only if it changes what an agent does. Leave out advice a capable agent follows anyway.
- A module doesn't repeat `base.md`. A language module says how to follow the base rules with that language's tools.
- State the rule for a new project. For a choice that depends on an existing project, have the agent raise it with the person and leave the decision to them. Don't give advice on how to decide.
- Modules stand alone: none requires another.
- Don't assume anything in `extras/` is installed.
- Use plain words and concrete rules. Name the function, flag or command.

## Releases

Projects copy these files from a release, so a change reaches them once it's tagged.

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
