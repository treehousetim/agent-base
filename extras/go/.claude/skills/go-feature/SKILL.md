---
name: go-feature
description: Build a new feature, fix a bug, or change existing behavior in a Go project test-first - list failure modes, write failing tests, implement, add an E2E test with a golden artifact when the feature is complex, then run the go-review loop. Use for any non-trivial Go code change.
---

# Go feature workflow

Follow these steps in order. Don't write implementation code before step 4.

## 1. Locate the area

- Find the package(s) the change belongs in, keeping business rules out of code that handles input, output or storage (in a web service: handler → service → store).
- Read the existing tests in those packages. Note how they're structured and which helpers they use; match them.
- Name the area. It's the `AREA` you'll pass to `make test-area` and `make e2e`.

## 2. List the ways it can fail

Before any code, write down every way this feature can fail or be misused. Put the list in the test file as the case names of a table-driven test. Work through:

- **Input:** empty, nil, zero, negative, too long, malformed, wrong type, duplicates, Unicode.
- **Boundaries:** first/last, off-by-one, limits, pagination edges, empty collections.
- **Authorization:** unauthenticated, wrong user (another user's record ID), wrong role.
- **Dependencies:** DB error, not found, timeout, context cancelled, partial failure mid-way, retry after partial success.
- **Concurrency:** two requests at once on the same record, if it can happen.
- **State:** invalid transitions, already-done/idempotent repeats.

If the change modifies existing behavior, update the existing tests to describe the new behavior instead of adding parallel ones.

## 3. Write failing tests

- Unit tests next to the code, table-driven, with the failure modes from step 2 plus the happy path.
- Use fakes or small interfaces at the boundary rather than mocking frameworks.
- Run `make test-area AREA=<path>` and confirm the new tests **fail for the right reason** (not a compile error or a typo). A test that passes before the code exists isn't testing the change.

## 4. Implement

- Write the smallest code that makes the tests pass.
- Run `make test-area AREA=<path>` until green.
- If you discover a failure mode you missed, add the test case first, see it fail, then handle it.

## 5. E2E test (complex features)

A feature is complex if it spans more than one layer or service, involves a multi-step flow, or would be expensive to break. For those:

- Add a file with `//go:build e2e` named for the area, with a test `TestE2E<Area><Feature>`.
- Drive the feature through its real entry point (HTTP handler via `httptest`, CLI, or public API), with real wiring where practical.
- End with a verifiable, repeatable artifact: call `testkit.GoldenJSON(t, "<area>/<feature>.json", result)` for structured output, or `testkit.Golden(t, name, bytes)` for raw output (the helper lives in `internal/testkit`). Normalize anything nondeterministic (timestamps, IDs, ordering) before writing.
- Generate it with `make e2e-update AREA=<Area>`, **read the generated file** to confirm it's correct, then run `make e2e AREA=<Area>` to confirm it reproduces.

## 6. Review

Run the `go-review` skill on the change. It loops up to 3 times fixing blocking and non-blocking issues and asks you when something can't be fixed.

## 7. Report

Say what changed, which tests were added or updated (unit and E2E), the area commands to rerun them, and anything left for the user to decide.
