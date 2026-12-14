# agent-base

Short, always-on instructions for coding agents, in plain text. One base file for every project, plus small optional modules for a language or an area of work. They go in your project's `AGENTS.md`, which Codex, Grok, Gemini and Claude Code can all read.

There is nothing to run. Installing is copying text.

## What's here

| File | For |
| --- | --- |
| [`base.md`](base.md) | Every project: how to work, tests, verifying before claiming done, security, dependencies, commits, writing. |
| [`lang/go.md`](lang/go.md) | Go. |
| [`lang/php.md`](lang/php.md) | PHP. |
| [`lang/typescript.md`](lang/typescript.md) | TypeScript. |
| [`area/security.md`](area/security.md) | Apps with sign-in, personal data or public exposure. Adds to the security rules in `base.md`. |
| [`area/ui.md`](area/ui.md) | User interfaces: layout, color, status, decoration and copy patterns to avoid. |
| [`start.md`](start.md) | A one-time directive for starting a new project. Not part of `AGENTS.md`. |
| [`extras/`](extras/README.md) | Optional skills, subagents, hooks and tooling for particular stacks and agents. |

## Install

Get the files: clone the repository, or download a release from the [releases page](https://github.com/treehousetim/agent-base/releases) and unpack it.

```bash
git clone https://github.com/treehousetim/agent-base.git ~/agent-base
```

Then, from your project's root, join `base.md` and the modules you want into `AGENTS.md`:

```bash
cat ~/agent-base/base.md ~/agent-base/lang/go.md ~/agent-base/area/ui.md > AGENTS.md
```

If the project already has an `AGENTS.md`, put the new text above your own:

```bash
cat ~/agent-base/base.md ~/agent-base/lang/go.md AGENTS.md > AGENTS.new && mv AGENTS.new AGENTS.md
```

Add your project's own notes below the modules. Where they differ from the base instructions, your notes win.

### Make sure your agents read it

| Agent | What it needs |
| --- | --- |
| Codex | Nothing. It reads `AGENTS.md`. |
| Grok Build | Nothing. It reads `AGENTS.md`. |
| Claude Code | A `CLAUDE.md` containing the line `@AGENTS.md`. |
| Gemini CLI | `AGENTS.md` listed in `context.fileName` in `.gemini/settings.json`. |

### Update

Get a newer release, replace the module text at the top of your `AGENTS.md` with the same `cat` line, and review the change with `git diff` before committing.

## Starting a new project

In an empty folder, tell your agent:

> Read ~/agent-base/start.md and begin.

It interviews you, proposes a stack and waits for your approval, writes the project's `AGENTS.md` from these files, and builds a tested foundation one checked step at a time. No application code ships with agent-base: the agent builds the foundation in the stack you choose.

## Moving from v0.0.2 or earlier

Those versions installed kits with `install.sh`. The installer and the `go` and `ui` kits are gone; their instructions are now `lang/go.md` and `area/ui.md`.

1. In your `AGENTS.md`, replace the old instructions with the output of the `cat` line above:
   - installed with v0.0.2: the section between `<!-- agent-base:start -->` and `<!-- agent-base:end -->`,
   - installed with v0.0.1: the Go instructions, or the "Linked instructions" section.
2. Delete `.agent-base/`, and `agent-rules/` if you have it.
3. Keep everything else. Your `Makefile`, `.claude/` files and `internal/testkit/golden.go` are unchanged, and now live in [`extras/go`](extras/README.md).

The old installer is still in the `v0.0.2` tag.

## Writing a module

A module is one Markdown file of up to 30 lines, in `lang/` for a language, `stack/` for a framework, or `area/` for a concern that cuts across the code. The rules for what belongs in one are in [AGENTS.md](AGENTS.md).

## Versions

Releases are tagged `v<version>` on GitHub. The version counts releases, one digit per segment: the 1st release is `0.0.1`, the 10th is `0.1.0`, and the 100th is `1.0.0`. The full rules are in [AGENTS.md](AGENTS.md#releases).

## Credit

The list in `area/ui.md` is adapted from [birep's gist](https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb).

## License

[MIT](LICENSE)
