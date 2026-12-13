# agent-base

Reusable coding-agent setups, one kit per language. A kit gives a project agent instructions (`AGENTS.md`, readable by any coding agent), Claude Code skills, subagents and hooks, a testing workflow, and the tooling to back it up.

## Kits

| Kit | For |
| --- | --- |
| [`go`](go/README.md) | Go projects: test-first feature workflow, review-and-fix loop with security checks, E2E golden artifacts, Makefile. |
| [`ui`](ui/README.md) | Any project with a user interface: layout, color, status, decoration and copy patterns to avoid. Install alongside a language kit. |

## Install

There are two ways to use a kit. Both give the project the same files.

- **Manual:** download a release and copy the files yourself. No git and no installer; you decide where everything goes, and you update by hand.
- **Automatic:** a script installs kits, tracks their versions, and upgrades them later without overwriting your edits.

### Manual install

1. Download a release from the [releases page](https://github.com/treehousetim/agent-base/releases), using the source code archive, and unpack it.
2. Copy the files listed in the kit's `manifest` into your project. Each line is `<file in the kit> <path in your project>`; `require` lines name files your project must already have.
3. Add the kit's `AGENTS.md` to your project's agent instructions. Paste it into your `AGENTS.md`, or save it as its own file and link to it from there.
4. Make sure Claude Code can see it: your `CLAUDE.md` needs an `@AGENTS.md` line, and a separate instructions file needs its own `@path` line in `AGENTS.md`.

To update, download a newer release and compare its kit files with yours.

### Automatic install and updates

Clone once, anywhere:

```bash
git clone https://github.com/treehousetim/agent-base.git ~/agent-base
```

Then from your project's root, install a kit by name. You get the latest release:

```bash
~/agent-base/install.sh go
```

To install a specific version, add it after `@`:

```bash
~/agent-base/install.sh go@v0.0.1
```

Run it with no arguments to list the kits.

#### What it puts in your project

- **The kit's files** (`CLAUDE.md`, `Makefile`, `.claude/` skills and hooks, and so on) at the paths in the kit's `manifest`.
- **`.agent-base/`**, with three files per kit:
  - `<kit>.md`: the kit's agent instructions,
  - `<kit>.version`: the version installed,
  - `<kit>.sums`: hashes of the kit files installed, so later runs know which files are the kit's.
- **A managed section at the very top of `AGENTS.md`** that lists each kit with its version and imports its instructions. It's marked as managed by agent-base, and the installer rewrites only that section. If the project has no `AGENTS.md`, the installer creates one.

For example:

```markdown
<!-- agent-base:start -->
## agent-base kits

This section is managed by [agent-base](https://github.com/treehousetim/agent-base). Its installer rewrites it, so make changes outside it.

These kit instructions are part of this project's agent instructions. Read them before working.

- [go v0.0.2](.agent-base/go.md)
- [ui v0.0.2](.agent-base/ui.md)

@.agent-base/go.md
@.agent-base/ui.md
<!-- agent-base:end -->
```

The links are for any agent; the `@` lines are Claude Code imports.

#### What it does with your existing files

- **Files you already had** (your own `CLAUDE.md`, `Makefile`, `.claude/settings.json`, and so on) are never overwritten. They're skipped and listed so you can merge by hand.
- **Your own `AGENTS.md` content** is kept. The managed section goes above it.
- **No `CLAUDE.md`, or one that doesn't import `AGENTS.md`**: you get a warning with the line to add (`@AGENTS.md`) and a command that adds it. Claude Code reads `AGENTS.md` only through that import.

Commit `.agent-base/` and `AGENTS.md` along with the kit files, so the next person to run the installer gets the same result.

#### Upgrade

Pull agent-base, so you have the latest installer, then upgrade every kit in your project to the latest release:

```bash
git -C ~/agent-base pull
```

```bash
~/agent-base/install.sh upgrade
```

To move one kit to a specific version, up or down, install that version: `~/agent-base/install.sh go@v0.0.2`. Kit files are read from the clone's git history at that version, so your clone stays on its branch.

On every run, the installer:

- **installs new kit files**,
- **updates kit files you haven't changed** to the new version,
- **keeps kit files you've edited or deleted** as you have them, and lists each one with a command to show the kit's version, once per kit change,
- **never touches your own files.**

Projects installed with v0.0.1 are moved to this layout on their first upgrade: the kit instructions in `AGENTS.md` or `agent-rules/<kit>.md` move to `.agent-base/<kit>.md`, and the old "Linked instructions" links are removed. If you edited those instructions, they're kept where they are and listed, so you can merge them by hand.

Either way, review what changed before you commit, especially `.claude/hooks/` and `.claude/settings.json`: hooks run commands, and settings grant permissions.

## Adding a kit

Create a folder named for the kit with:

- the files to install,
- an `AGENTS.md` with the kit's agent instructions. It always installs to `.agent-base/<kit>.md`, so don't list it in the manifest,
- a `manifest` listing the other files: one `<src> <dest>` pair per line, plus optional `require <path>` lines for files the project must already have (see [`go/manifest`](go/manifest)),
- optionally `post-install.txt`, printed after installing,
- a `README.md` describing the kit.

## Versions

Releases are tagged `v<version>` on GitHub. Manual installs download them, and the installer installs and upgrades to them. The version counts releases, one digit per segment: the 1st release is `0.0.1`, the 10th is `0.1.0`, and the 100th is `1.0.0`. The full rules are in [AGENTS.md](AGENTS.md#releases).

## License

[MIT](LICENSE)
