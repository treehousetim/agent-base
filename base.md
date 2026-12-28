Where the project's own notes differ from these instructions, the project's notes win.

## How to work

- Read the code around a change before making it. Match the patterns, names and structure already there.
- Make the smallest change that does the job. Don't refactor, rename or reformat what the task didn't ask for.
- Ask before deciding anything the request doesn't settle and that is costly to undo: product behavior, the data model, public interfaces, new dependencies.
- If no one can be reached to ask, take the most conservative option and record it as an open question.
- Never invent an API, flag, file or config key. Check that it exists. If you can't check, say so.
- Keep business rules out of code that handles input, output or storage, so they can be tested alone.
- Build, test and check with the project's own commands (Makefile, scripts, package tasks). If one is missing, add it instead of running tools ad hoc.
- Avoid needless disk writes: repeated builds and memory swapping wear out SSDs. Build incrementally. Don't run a clean install or a full rebuild unless an incremental build fails or you're asked for one.
- Limit parallel test workers and concurrent agents so the machine doesn't start swapping.

## Tests

- Always write unit tests before writing code.
- E2E tests are important and should be used to verify complex features are working.
- At the end of E2E tests, produce a verifiable and repeatable artifact.
- If you must test a system in isolation, FIRST write all the ways it could fail, THEN write the code.
- Update tests before modifying the way a feature works.
- Group E2E and unit tests in a way that we can limit the number of tests required to be run when modifying or adding to an area of the system.
- Never skip, delete or weaken a test, or silence a linter, to make a check pass. Fix the cause or ask.

## Done means verified

- Run the project's full check (tests, lint, format, static analysis) before saying work is done. Code that looks right isn't verified until it has run.
- Report what you ran and what happened. If something failed, wasn't run or couldn't be run, say so, and say what you did instead.
- A value shown truncated is unknown. Go back to the source and read all of it. Never complete it from memory.
- Never print an identifier truncated. A script reads its inputs from the database or a file, never retyped from console output.
- When one result disagrees sharply with the rest, suspect the method before believing the result.

## Security

- Every lookup of a record by ID is scoped to the signed-in user or tenant, on reads as well as writes.
- Check permission for the specific action on the specific record, not only that someone is signed in.
- Treat outside input as hostile. Validate it at the boundary, pass it to databases as parameters, and encode it on output. Never put it unchecked into a shell command, file path, redirect or outbound URL.
- Accept only the fields you expect from a request. Never save a request body straight into a stored record.
- Secrets come from the environment or a secret manager. Never put them in code, tests, logs, error messages, URLs or commits.
- Use the platform's cryptographic random source for tokens and a standard password-hashing function. Don't write your own crypto.
- Store money as whole minor units or a decimal type, never floating point.

## Dependencies

- Prefer the standard library and what the project already uses. Ask before adding a dependency, and say why it's needed.
- Pin versions and commit the lockfile.

## Changes and history

- One logical change per commit, with a message that says what changed and why. No AI attribution or co-author trailer.
- Never commit generated output you haven't read, or unrelated files.
- Commit only when asked. A project directive that says to commit counts as being asked.
- Don't push, deploy, or change a shared or production system or its data, migrations included, unless asked.
- Database changes go through migrations: one change each, safe to run twice.

## Writing

- No marketing language in comments, docs, commit messages or interface copy.
- Don't write "shipped", "landed", "clean" or "all green", and don't end on a punchy summary line.
- Don't say what is technically true. Be what is technically true.
- Comments explain why, not what. Update docs in the same change as the behavior they describe.
- A non-human agent must never take credit for code in comments, commit comments, etc.