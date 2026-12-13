# Go agents kit

Drop-in agent instructions, testing workflow and tooling for a Go project. Works with Claude Code out of the box; `AGENTS.md` is plain instructions any coding agent can read.

## What's here

| Path | What it does |
| --- | --- |
| `AGENTS.md` | Commands, testing rules, code standards and don'ts for any agent. Installed as `.agent-base/go.md`. |
| `CLAUDE.md` | Imports `AGENTS.md` and lists the Claude Code skills, subagent and hook. |
| `.claude/skills/go-feature/` | Test-first workflow: failure modes, failing tests, code, E2E golden artifact, then review. |
| `.claude/skills/go-review/` | Review and fix loop, up to 3 passes: security, invariants, testing, footguns, conventions. Asks you when it can't fix something. |
| `.claude/agents/security-auditor.md` | Read-only security subagent; `go-review` calls it for sensitive changes. |
| `.claude/settings.json` | Allows routine Go and `make` commands without prompts, blocks reading `.env` and key files, and runs the gofmt hook. |
| `.claude/hooks/gofmt.sh` | Formats every `.go` file Claude edits. |
| `Makefile` | `build`, `test`, `test-area`, `e2e`, `e2e-update`, `fmt`, `vet`, `lint`, `vuln`, `cover`, `check`, `tools`. |
| `templates/testkit/golden.go` | `Golden` / `GoldenJSON` helpers that write and verify E2E artifacts under `testdata/e2e/`. Installed as `internal/testkit/golden.go`. |
| `manifest` | What `install.sh go` copies, and where. |

## Requirements

- Go 1.24 or newer (for `go tool` dependencies)
- `make`
- `jq` (used by the gofmt hook)

## Add it to a project

To copy the files by hand instead, see [Manual install](../README.md#manual-install). With the installer (see [Automatic install and updates](../README.md#automatic-install-and-updates) for cloning), from your Go project's root (the folder with `go.mod`):

```bash
~/agent-base/install.sh go
```

```bash
make tools
```

`make tools` pins `staticcheck` and `govulncheck` in `go.mod` as tool dependencies, so `make check` works without global installs.

The Go instructions are installed to `.agent-base/go.md` and imported from a managed section at the top of your `AGENTS.md`. To upgrade later, see [Upgrade](../README.md#upgrade).

## Testing layout it expects

- Unit tests next to the code: `make test-area AREA=internal/billing`.
- E2E tests tagged `//go:build e2e`, named `TestE2E<Area><Feature>`: `make e2e AREA=Billing`.
- E2E artifacts in `<package>/testdata/e2e/`, committed. Create or refresh with `make e2e-update AREA=Billing`, review the diff, commit.

## Using it with Claude Code

- "Add X" or "change how Y works" → Claude uses **go-feature**.
- "Review this" or before finishing → **go-review** runs the fix loop.
- Type `/go-feature` or `/go-review` to run one directly.
