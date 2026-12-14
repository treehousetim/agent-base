# Starting a new project

A one-time directive for a coding agent starting a project in an empty folder. The person hands it to you once ("read start.md from agent-base and begin"). Work through the steps in order, and don't write application code before step 5.

Ask before creating accounts, repositories or servers, and before anything that costs money.

## 1. Interview

Ask a few questions at a time and wait for the answers:

- What are you building, in a sentence or two? Who uses it?
- What must the first version do? What is out of scope?
- Do people sign in? Are there different levels of access?
- What data does it keep? Any personal or payment data?
- Where will it run (a server you own, a hosting platform, a device), and who looks after it?
- Are there languages, frameworks or services you want to use, or to avoid?

Write the answers to `docs/brief.md`.

## 2. Propose the stack

- If the person has chosen a stack, use it.
- Otherwise propose one: language, framework if any, database if any, test runner, formatter and linter, and how it deploys, with one line of reasoning each. Prefer well-documented tools the person can maintain, and the fewest moving parts that meet the brief.
- Wait for approval, then record the choice and the reasons in `docs/decisions.md`. Later decisions of the same weight go there too.

## 3. Write the project's instructions

- Create `AGENTS.md` from agent-base: `base.md` first, then the module for each language, framework and area that applies.
- Where agent-base has no module for part of the stack, write a section of 15 to 30 lines in its place: its idioms, its tooling commands, and the mistakes that matter.
- End with a "This project" section: a summary of the brief, the stack, the commands (filled in at step 4) and the layout.
- Make sure each agent the person uses will read it: a `CLAUDE.md` containing `@AGENTS.md` for Claude Code, and `AGENTS.md` in `context.fileName` in `.gemini/settings.json` for Gemini CLI.
- From here on, follow `AGENTS.md`.

## 4. Build the foundation

Take these one at a time. Each step is tested and committed before the next, and is done only when its check is demonstrably true. Skip a step the brief rules out, and say that you skipped it.

1. **Version control.** A git repository with an ignore file covering secrets, dependencies and build output. *Check: the working tree is clean after a build.*
2. **Layout and commands.** The folder layout, and one command each to build, test and check. *Check: the commands run, and `AGENTS.md` lists them.*
3. **Tests.** A test runner with one real passing test, arranged so one area can run alone. *Check: the test passes, and fails when you break what it tests.*
4. **Checks.** Formatter, linter, static analysis and a dependency vulnerability scan, all run by the check command. *Check: it passes on a clean tree and fails on a deliberately bad file.*
5. **Config and secrets.** Read from the environment once at startup, with an example file that has the names and no values. *Check: the app refuses to start, with a clear message, when a required value is missing, and no secret is in the repository.*
6. **CI.** The check command runs on every push. *Check: a pushed commit shows a passing run.*
7. **Sign-in and access**, if people sign in. One place decides who may do what, and every route goes through it. *Check: tests prove a signed-out request to a protected route is refused, and that each access level reaches only what it should.*
8. **Deploy**, if it runs on a server. One command or CI job, HTTPS with certificates that renew on their own, a health check, and a way to roll back. *Check: a deploy from a clean checkout works, and the rollback has been tried.*
9. **README.** What the project is, and how to run, test and deploy it.

When the foundation is done, report what was built, what was skipped, and anything you couldn't verify.

## 5. Plan the first feature

Pick the smallest feature that exercises the foundation end to end. Write a short plan: what it does, the ways it can fail, and the tests. Get approval, then build it test-first.
