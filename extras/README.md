# Extras

Optional additions to the always-on instructions. Each folder mirrors a project's root, so installing one means copying it in.

## go

The `.claude/` files need Claude Code.

| Path | What it does |
| --- | --- |
| `.claude/skills/go-feature/` | Test-first workflow: failure modes, failing tests, code, E2E golden artifact, then review. |
| `.claude/skills/go-review/` | Review and fix loop, up to 3 passes: security, invariants, testing, footguns, conventions. Asks you when it can't fix something. |
| `.claude/agents/security-auditor.md` | Read-only security subagent. `go-review` calls it for sensitive changes. |
| `.claude/settings.json` | Allows routine Go and `make` commands without prompts, blocks reading `.env` and key files, and runs the gofmt hook. |
| `.claude/hooks/gofmt.sh` | Formats every `.go` file Claude edits. Needs `jq`. |
| `Makefile` | `build`, `test`, `test-area`, `e2e`, `e2e-update`, `fmt`, `vet`, `lint`, `vuln`, `cover`, `check`, `tools`. Needs Go 1.24 or newer. |
| `internal/testkit/golden.go` | `Golden` and `GoldenJSON` helpers that write and verify E2E artifacts under `testdata/e2e/`. |

These are copied from a clone or an unpacked release; the `base` command doesn't install them. From your project's root:

```bash
cp -Rn ~/agent-base/extras/go/. .
```

`-n` keeps any file you already have, such as your own `Makefile` or `.claude/settings.json`. Merge those by hand. On macOS, `cp` reports an error when it skips a file; the other files are still copied. Then pin the linters as tool dependencies:

```bash
make tools
```

Review `.claude/hooks/` and `.claude/settings.json` before you commit: hooks run commands, and settings grant permissions.

## lean-project

Needs Claude Code. It works with any language.

| Path | What it does |
| --- | --- |
| `.claude/skills/lean-project/SKILL.md` | Limits for work done with subagents: which model, how many builds and test runs, when to stop, when to reuse a worker, and how to keep workers out of each other's files. |
| `.claude/skills/lean-project/agent-size.py` | Prints each subagent's context size and how often it was summarized. Needs Python 3.9 or newer. |

From your project's root:

```bash
cp -Rn ~/agent-base/extras/lean-project/. .
```
