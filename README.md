# agent-base

Reusable coding-agent setups, one kit per language. A kit gives a project agent instructions (`AGENTS.md`, readable by any coding agent), Claude Code skills, subagents and hooks, a testing workflow, and the tooling to back it up.

## Kits

| Kit | For |
| --- | --- |
| [`go`](go/README.md) | Go projects: test-first feature workflow, review-and-fix loop with security checks, E2E golden artifacts, Makefile. |

## Install

Clone once, anywhere:

```bash
git clone https://github.com/treehousetim/agent-base.git ~/agent-base
```

Then from your project's root, install a kit by name:

```bash
~/agent-base/install.sh go
```

The installer copies the kit's files into the project. It never overwrites: anything the project already has (an existing `CLAUDE.md`, `Makefile`, `.claude/settings.json` and so on) is skipped and listed so you can merge it by hand. If your existing `CLAUDE.md` doesn't import `AGENTS.md`, the installer says so and prints the one line to add (`@AGENTS.md`) and a command that adds it. Run it with no arguments to list the kits.

To pick up updates later, `git pull` in `~/agent-base` and merge the changed files into your project.

## Adding a kit

Create a folder named for the kit with:

- the files to install,
- a `manifest` listing them: one `<src> <dest>` pair per line, plus optional `require <path>` lines for files the project must already have (see [`go/manifest`](go/manifest)),
- optionally `post-install.txt`, printed after installing,
- a `README.md` describing the kit.

## License

[MIT](LICENSE)
