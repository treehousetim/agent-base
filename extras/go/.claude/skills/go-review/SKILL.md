---
name: go-review
description: Review and fix Go code against security, correctness and convention standards, looping up to 3 times until no blocking or non-blocking issues remain. Use when asked to review Go code, a Go diff or PR, or before committing or shipping changes in a Go project.
---

# Go review

## Process: review and fix loop

Don't just report findings. Fix them.

1. Work out what to review: the target the user named (files, branch, PR), otherwise the uncommitted diff plus commits on this branch. Review it against everything in this skill, security first. If the change touches authentication, authorization, data access, request input, file paths, or outbound requests, also run the `security-auditor` subagent on it in parallel and treat its findings as part of this pass.
2. Fix every blocking and non-blocking issue found. Notes are optional.
3. Run `make check` (format check, `go vet`, `staticcheck`, `govulncheck`, `go test -race`), plus `make e2e AREA=<Area>` for each area touched that has E2E tests. Without the Makefile, run those tools directly. Treat any failure as a blocking issue.
4. Review again from step 1, including the code you just changed.

Loop up to 3 times, until no more blocking or non-blocking issues are found. If unable to fix an issue (it needs a product decision, the fix is out of scope or risky, or it still fails after 3 passes), stop and ask the user. Say what the issue is, where it is, and what you tried.

When done, summarize what was fixed in each pass and list any remaining notes.

## Testing

Check the tests that come with the change. Missing tests are fixed in the loop like any other issue: write them, then rerun.

**Blocking:**
1. **New or changed behavior has unit tests.** Every new exported function, handler, or business rule has tests. When behavior changes, the existing tests change in the same diff to describe the new behavior. Code that changes behavior while its old tests still pass untouched means the tests don't cover it.
2. **Failure modes are covered.** Code tested in isolation (a parser, a state machine, a payment step, a client wrapper) has test cases for the ways it can fail (bad input, timeouts, partial failure, empty and boundary values), not just the happy path.
3. **Complex features have E2E tests.** A feature that spans several layers or services has an E2E test (`//go:build e2e`) that leaves a verifiable, repeatable artifact: deterministic output at a known path, with no timestamps or random values, that a rerun reproduces exactly.

**Non-blocking:**
4. **Grouping.** Tests sit next to their package so an area can be run alone (`go test ./internal/<area>/...`). E2E tests use the `e2e` build tag and are named `TestE2E<Area><Feature>` so `-run` can select one area.
5. **Test quality.** Table-driven where there are several cases, `t.Helper()` in helpers, `t.Cleanup()` for teardown, no `time.Sleep` for synchronization, no reliance on test order or shared global state.

## Weighting and severity

Order: security, business-logic invariants, correctness, style. Within each pass, fix blocking first, then non-blocking, then notes.

- **Blocking**: any security finding, anything in the invariant checklist, any code that fails `go build`, `go vet`, `staticcheck`, or `go test -race`, any secret in code, any new PII path not wired into data deletion/export.
- **Non-blocking**: convention drift, naming, package structure, missed stdlib or internal helper.
- **Note**: optional improvement. Keep short and few.

### Don't flag
- Formatting that `gofmt`/`goimports` handles, unless the file is actually unformatted.
- Idioms from other ecosystems as suggestions (getters/setters, inheritance-style hierarchies, exceptions-as-control-flow, DI containers). Idiomatic Go wins.
- Per-iteration loop variable capture (fixed in Go 1.22) when `go.mod` declares 1.22+.
- Legacy code for not matching the current pattern. Only flag NEW code written in the old style.

## Security (highest weight, all blocking)
Review security before anything else.

1. **Record ownership / IDOR.** Any record loaded by a path param, query param, or body ID must be scoped to the authenticated principal, not just fetched by primary key. `repo.GetByID(ctx, r.PathValue("id"))` with no ownership check lets any authenticated user read or mutate another user's row by changing the URL. Confirm the query filters on the owning user/tenant ID or goes through a method that does. Applies to reads, not just writes. Admin endpoints are the intended exception; confirm they sit behind the admin authorization middleware.
2. **CSRF.** State-changing endpoints use non-safe methods (POST/PUT/PATCH/DELETE), never GET. Cookie-authenticated routes are covered by CSRF protection (token middleware or `http.CrossOriginProtection`). A token rendered into a form with no server-side verification is not protection.
3. **SQL injection.** Every dynamic value goes through placeholders (`$1` / `?`) passed as query args. Flag `fmt.Sprintf`, `+`, or `strings.Builder` assembling SQL with values. Dynamic identifiers (table/column/`ORDER BY` from user input) need an allowlist, since placeholders cover values not identifiers. Same for query builders' raw-SQL escape hatches.
4. **Mass assignment.** Decoding a request body straight into a persistence model (a struct with `Role`, `Balance`, `OwnerID`, `IsAdmin`) and saving it lets callers set fields you didn't intend. Require a dedicated request type with only the accepted fields, mapped explicitly to the model. Prefer `json.Decoder.DisallowUnknownFields()` on API inputs.
5. **Authentication present.** Confirm the route is mounted behind the auth middleware before any data access. A new route or handler registered outside the protected group is reachable by anyone.
6. **Authorization on the action, not just the route.** The mutating handler/service method must re-check role and ownership for the specific record. Reaching the handler doesn't imply permission for that record.
7. **Output encoding / XSS.** HTML is rendered with `html/template`, never `text/template`. Flag user-supplied data converted to `template.HTML`, `template.JS`, `template.URL`, or written raw with `w.Write`/`fmt.Fprintf` into an HTML response. Set `Content-Type` explicitly on responses that echo input.
8. **Sensitive data in logs, errors, and URLs.** Flag passwords, tokens, SSNs, full card numbers, or full PII in `slog`/`log` fields, error messages that bubble to clients or logs, or URL query params (URLs leak via referrer headers and access logs). Logging an entire request, header map, or struct that contains secrets counts. Implement `slog.LogValuer` or redact for sensitive types.
9. **Secrets.** No key, token, or password literal, including in tests that hit real services. Secrets load from env or the secret manager through the config package. A "temporary" hardcoded sandbox key is still a finding.
10. **Redirect targets.** Any `http.Redirect` to a user-supplied value (`return_to`, `next`) must be a local path or allowlisted host. Watch for `//evil.com` and `/\evil.com` passing a naive "starts with /" check.
11. **File paths and uploads.** Paths built from user input need traversal protection: `os.Root` / `filepath.IsLocal`, not `filepath.Clean` alone. Uploads need size limits (`http.MaxBytesReader`), type validation by content (`http.DetectContentType`), and server-generated filenames.
12. **Command execution.** `exec.Command` with user input passes args as separate arguments, never through `sh -c`. Flag any shell string built from input.
13. **SSRF.** Outbound requests to user-supplied URLs need a host allowlist or a dialer that blocks private/loopback/link-local/metadata addresses (checked after DNS resolution).
14. **Crypto and tokens.** Tokens, IDs, and nonces come from `crypto/rand`, never `math/rand`. Secret comparisons use `subtle.ConstantTimeCompare`. Passwords use bcrypt/argon2/scrypt. `InsecureSkipVerify: true` outside tests is blocking.
15. **Resource limits / DoS.** `http.Server` sets `ReadHeaderTimeout` (and read/write/idle timeouts as appropriate). Request bodies are size-limited. No unbounded goroutine spawning, unbounded slices/maps keyed by user input, or unpaginated queries driven by a request.

## Fit
Beyond rule compliance: is this logic in the right layer? Handlers parse, validate, and render; business rules live in the service/domain layer; SQL lives in the repository/store layer. Flag business logic in handlers or templates, and SQL in handlers. Is it reinventing something the stdlib or an existing internal package already provides (`slices`, `maps`, `errors.Join`, `sync.OnceValue`, `context.WithTimeout`, an existing middleware, validator, or HTTP client wrapper)? Flag duplication of an existing capability.

## Blocking invariant checklist
If a hunk touches the area, confirm the rule holds.

1. **Errors are handled.** No discarded errors (`_ = f()` or bare `f()` returning an error) without a comment saying why. Wrap with context using `%w`. Compare with `errors.Is`/`errors.As`, never by string. No `panic` for expected failure paths in library or handler code. A handler that writes an error response `return`s immediately after.
2. **Context.** `ctx context.Context` is the first parameter, propagated through every call that does I/O, never stored in a struct, never replaced with `context.Background()`/`TODO()` mid-request. DB and HTTP calls use the context-aware variants (`QueryContext`, `NewRequestWithContext`).
3. **Concurrency.** No data races (shared state guarded or confined). Every goroutine has a defined exit path tied to a context or channel close; no leaks. `sync.Mutex`/`WaitGroup` never copied by value. `wg.Add` happens before `go`. Only the sender closes a channel. Prefer `errgroup` for fan-out with error handling and bounded concurrency.
4. **Resource cleanup.** `rows.Close()`, `resp.Body.Close()`, file and statement handles are deferred right after the error check. `rows.Err()` is checked after iteration. No `defer` inside a loop over many items (resources held until function return).
5. **Transactions.** Multi-statement writes that must be atomic run in a transaction, with `defer tx.Rollback()` and the `Commit()` error checked. No I/O to external services while holding a transaction open unless intentional.
6. **Money and precise quantities.** Never `float64`/`float32` for currency or other exact decimal values. Use integer minor units or a decimal type. Guard division by zero and check integer conversions for overflow/truncation.
7. **Outbound HTTP** goes through the shared, configured client (timeouts, retries, logging/tracing). Never `http.DefaultClient`, `http.Get`, or a zero-value `http.Client{}` without a timeout. Response status is checked before decoding the body.
8. **PII.** A new PII column, table, or store is wired into the user data deletion/export path, and its retention is documented.
9. **Configuration.** Environment and config are read once at startup through the config package, not via scattered `os.Getenv` calls in business code. Environment checks use the typed config value, not string literals sprinkled around.
10. **Migrations.** One logical change per migration; schema and data changes in separate migrations; every step idempotent or guarded (`IF NOT EXISTS` / `IF EXISTS`); long-locking operations (index builds, column rewrites on large tables) use the non-blocking form. A half-applied migration blocks every later deploy.

## Known footguns to scan for
- `err` shadowed by `:=` in an inner scope, so the outer `err` returned is nil.
- Returning a typed nil pointer as an `error` (or other interface): `!= nil` is true.
- Writing to a nil map; dereferencing a result before checking the paired error.
- `append` to a slice that aliases another slice's backing array, then mutating.
- Struct fields that are unexported or missing tags silently skipped by `encoding/json`; `omitempty` dropping meaningful zero values (`0`, `false`).
- `time.Time` compared with `==` instead of `.Equal`; non-UTC times stored; `time.Now()` called directly in logic that needs a testable clock.
- `select` with `default` in a loop (busy spin).
- `http.Error` (or any response write) not followed by `return`.
- Range over a map assumed to be ordered.
- Integer conversion (`int64` → `int32`, `int` → `uint`) from external input without bounds checks.

## Conventions (non-blocking unless it causes a bug)
- Accept interfaces, return concrete types. Define interfaces where they're consumed, keep them small.
- Package names short, lowercase, no `util`/`common`/`helpers` dumping grounds. No stutter (`user.UserService` → `user.Service`).
- No `init()` with side effects, no mutable package-level state; pass dependencies explicitly.
- Error strings lowercase, no trailing punctuation. Sentinel errors named `ErrX`, error types named `XError`.
- Structured logging with `log/slog` and consistent keys; no `fmt.Println` in non-CLI code.
- Exported identifiers have doc comments.
- Tests: table-driven where it helps, `t.Helper()` in helpers, `t.Context()`/`t.Cleanup()` over manual teardown, no sleeps for synchronization.
- Watch for N+1 queries: a DB call inside a loop that could be a single set-based query (`IN`/`ANY($1)`, join, batch). Flag in hot paths, especially anything iterating users, accounts, or ledger rows.
