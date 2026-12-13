# agent-base

Reusable coding-agent setups, one kit per language. A kit gives a project agent instructions (`AGENTS.md`, readable by any coding agent), Claude Code skills, subagents and hooks, a testing workflow, and the tooling to back it up.

## Kits

| Kit | For |
| --- | --- |
| [`go`](go/README.md) | Go projects: test-first feature workflow, review-and-fix loop with security checks, E2E golden artifacts, Makefile. |
| [`ui`](ui/README.md) | Any project with a user interface: layout, color, status, decoration and copy patterns to avoid. Install alongside a language kit. |

## Install

Clone once, anywhere:

```bash
git clone https://github.com/treehousetim/agent-base.git ~/agent-base
```

Then from your project's root, install a kit by name:

```bash
~/agent-base/install.sh go
```

Run it with no arguments to list the kits.

### What it does with your existing files

- **Files you already had** (your own `CLAUDE.md`, `Makefile`, `.claude/settings.json`, and so on) are never overwritten. They're skipped and listed so you can merge by hand.
- **An existing `AGENTS.md`** is kept. The kit's instructions go to `agent-rules/<kit>.md`, and a link to that file is added to your `AGENTS.md` under "Linked instructions", once.
- **An existing `CLAUDE.md` that doesn't import `AGENTS.md`** gets a warning with the line to add (`@AGENTS.md`) and a command that adds it.

## Update

Pull the latest kits, then run the same install command again from your project:

```bash
git -C ~/agent-base pull
```

```bash
~/agent-base/install.sh go
```

The installer records what it installed in `.agent-base/<kit>.sums` in your project, so a rerun knows which files are the kit's:

- **New kit files** are installed.
- **Kit files you haven't changed** are updated to the new version.
- **Kit files you've edited or deleted** are kept as you have them. The output lists each one with the kit file to compare against, once per kit change.
- **Your own files** are never touched.

Commit `.agent-base/` along with the kit files, so the next person to run an update gets the same result.

## Adding a kit

Create a folder named for the kit with:

- the files to install,
- a `manifest` listing them: one `<src> <dest>` pair per line, plus optional `require <path>` lines for files the project must already have. Add a third column, `<src> <dest> <alt>`, to install to `<alt>` and link it from `<dest>` when the project already has its own `<dest>` (see [`go/manifest`](go/manifest)),
- optionally `post-install.txt`, printed after installing,
- a `README.md` describing the kit.

## Versions

Releases are tagged `v<version>` on GitHub. The version counts releases, one digit per segment: the 1st release is `0.0.1`, the 10th is `0.1.0`, and the 100th is `1.0.0`. The full rules are in [AGENTS.md](AGENTS.md#releases).

## License

[MIT](LICENSE)
