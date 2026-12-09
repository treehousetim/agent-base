# Agent instructions (Go)

Instructions for any coding agent working in this repository. Tool-specific extras live in `CLAUDE.md` and `.claude/`.

## Commands

Use the Makefile targets; they are what CI runs.

| Task | Command |
| --- | --- |
| Build | `make build` |
| All unit tests (with race detector) | `make test` |
| Tests for one area | `make test-area AREA=internal/billing` |
| E2E tests | `make e2e` or `make e2e AREA=Billing` |
| Update E2E golden artifacts | `make e2e-update AREA=Billing` |
| Format | `make fmt` |
| Everything CI checks | `make check` |

`make check` runs format check, `go vet`, `staticcheck`, `govulncheck`, and `go test -race`. Run it before saying work is done.

## Testing rules

These apply whenever writing or changing code.

- Always write unit tests before writing code.
- E2E tests are important and should be used to verify complex features are working.
- At the end of E2E tests, produce a verifiable and repeatable artifact.
- If you must test a system in isolation, FIRST write all the ways it could fail, THEN write the code.
- Update tests before modifying the way a feature works.
- Group E2E and unit tests in a way that we can limit the number of tests required to be run when modifying or adding to an area of the system.

### How that works in Go

- **Unit tests** live next to the code (`foo_test.go` in the same package), so `make test-area AREA=internal/<area>` runs only that area.
- **E2E tests** carry `//go:build e2e` at the top of the file and are named `TestE2E<Area><Feature>`, so `make e2e AREA=<Area>` selects one area.
- **E2E artifacts** are golden files under `testdata/e2e/`, written by the `testkit.Golden` helper (see `templates/testkit/`). Output is deterministic: no timestamps, random IDs or map-order dependence. Rerunning produces the same file, and `git diff` verifies it. Regenerate only on purpose with `make e2e-update`.
- **Failure modes first:** for a component tested in isolation, write the failure cases as rows in a table-driven test before implementing. Watch them fail, then write the code.
- **Changing behavior:** change the test to describe the new behavior first, watch it fail, then change the code.

## Code standards (summary)

The full checklist is the `go-review` skill in `.claude/skills/go-review/SKILL.md`. The essentials:

- **Security first.** Scope every record lookup to the authenticated user (no IDOR). Placeholders for all SQL values. Decode requests into dedicated request types, not persistence models. `html/template` for HTML. No secrets in code, logs, or URLs. `crypto/rand` for tokens.
- **Errors** are never discarded, are wrapped with `%w`, and are compared with `errors.Is`/`errors.As`.
- **Context** is the first parameter of anything doing I/O and is passed through, never stored.
- **Concurrency:** every goroutine has an exit path; no data races; prefer `errgroup`.
- **Resources:** close rows, bodies, and files with `defer` right after the error check; check `rows.Err()`.
- **Layers:** handlers parse, validate, and respond; business rules live in services; SQL lives in stores/repositories.
- **No floats for money.** No `http.DefaultClient`. Config is read once at startup.

## Don'ts

- Don't add a dependency when the standard library does the job.
- Don't use `init()` with side effects or mutable package-level state.
- Don't silence a linter or skip a test to make a check pass. Fix the cause or ask.
- Don't commit generated E2E artifacts you haven't looked at.
