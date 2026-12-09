@AGENTS.md

# Claude Code

## Skills

- **go-feature**: build a feature or change behavior test-first (failure modes, failing tests, code, E2E artifact, then review). Use it for any non-trivial code change.
- **go-review**: review and fix a change in a loop, up to 3 passes, until no blocking or non-blocking issues remain. Run it before calling work done.

## Subagents

- **security-auditor**: read-only security pass that reports findings without fixing them. `go-review` calls it for changes touching auth, data access, input handling, or outbound requests, so the security read isn't anchored on the code's author.

## Hooks

Every `.go` file you edit or write is run through `gofmt -w` automatically. Don't spend effort on formatting.
