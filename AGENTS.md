# Agent instructions (agent-base)

`base.md`, `start.md` and the files in `lang/`, `stack/`, `area/`, `skills/` and `kit/` are the product: text that goes into other projects. They don't apply to work on this repository.

## Writing modules

- `base.md` names no language or framework. Keep it under about 60 lines.
- A module is one file of up to 30 lines, except in `skills/`. A module for a language with its framework, such as `lang/php-slim.md`, names every package and may run to 70 lines.
- A rule earns its line only if it changes what an agent does. Leave out advice a capable agent follows anyway.
- No sentence saying what a module is or who it's for, and no heading that only groups. A module keeps its title, which says what its rules apply to; `base.md` has none.
- A module doesn't repeat `base.md`. A language module says how to follow the base rules with that language's tools.
- State the rule for a new project. For a choice that depends on an existing project, have the agent raise it with the person and leave the decision to them. Don't give advice on how to decide.
- Modules in `lang/`, `area/` and `skills/` stand alone: none requires another.
- A module in `skills/` holds a way of working, such as running a task with subagents. It is a folder, `skills/<name>/`, with the rules in `SKILL.md` and any scripts beside it. `SKILL.md` may be longer than 30 lines. Its first line says when an agent must read it, in the same form as a kit's.
- A skill's folder is installed whole as `agents/skills/<name>/`, and `AGENTS.md` gets one line that points to it. Its files must be text, and they aren't installed as executable: have the agent run a script through its interpreter, as `python3 agents/skills/<name>/<script>.py`.
- A module in `stack/` is a whole application. Its first line names the modules it brings, each by its path, as `<!-- require: lang/go area/postgres -->`, and `base` leaves that line out of the installed text. The rest holds only what none of those modules can say alone: how they fit together. A stack can't require another stack.
- A module in `kit/` holds the rules for one kind of business software, such as a CRM. It names no language or framework. A kit that builds on other kits names them in the same first line, as `<!-- require: kit/crm -->`, and doesn't repeat their rules. A kit can require only kits.
- A kit is installed as a file of its own, `agents/kit/<name>.md`, and `AGENTS.md` gets one line that points to it. The kit's next line says when an agent must read it, as `<!-- when: working on companies or bids -->`. Name the records and screens the rules cover: an agent that can't match the line to its task never opens the file.
- Don't assume anything in `extras/` is installed.
- Write concrete rules. Name the function, flag or command.
- In every Markdown file here: don't say what is technically true. Be what is technically true.

## The `base` command

The Go code in `cmd/base` and `internal/cli` installs the modules into a project's `AGENTS.md`. `lang/go.md` and `base.md` do apply to this code.

- `make check` runs what CI's `check` job runs: format check, `go vet`, `staticcheck`, `govulncheck`, the unit tests and the end-to-end test.
- Write the test first. `internal/cli/cli_test.go` opens with the list of ways the command can fail; add to it before adding a case.
- The end-to-end test compares against golden files in `internal/cli/testdata/e2e/`. Refresh them with `make e2e-update` and read the diff before committing.
- The command never changes text outside its markers, and never writes to an `AGENTS.md` whose markers it can't follow. Keep a test for both when changing how the file is written.
- The only other files it writes are a new `CLAUDE.md` the kit files in `agents/kit/` and the skill files in `agents/skills/`. It never overwrites or deletes a kit or skill file it didn't write or that the person edited, unless `--force` is passed.
- `base self-update` is the only command that uses the network. `TestOnlySelfUpdateUsesTheNetwork` holds the others to that: add a new command to its list.
- `install.sh` and `install.ps1` download a release binary. Each release carries its own copy of both, and people run the latest release's. CI runs the copies in the repository on macOS, Linux and Windows. Keep the two in step.
- The modules are embedded by `embed.go`. A new module folder must be added to its pattern, and to `groups` in `internal/cli/cli.go`.

## Releases

A release carries the module text and the `base` binaries built from the same commit, so a change reaches projects once it's tagged.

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
3. Make sure `main` is clean and pushed, and that `make check` passes.
4. Tag and push: `git tag -a v<version> -m "v<version>"`, then `git push origin v<version>`.
5. Publish it: `gh release create v<version> --title v<version> --notes "<notes>"`. The notes list what changed since the previous tag, one bullet per change.
6. Publishing starts the `release` workflow, which builds `base` for macOS, Linux and Windows and attaches the binaries, `checksums.txt`, `install.sh` and `install.ps1` to the release. Check that it finished and that all of them are there, then run the install line from the README.
