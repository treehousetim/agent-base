# Starting a new project

A one-time directive for a coding agent starting a project in an empty folder. The person hands it to you once ("read start.md from agent-base and begin"). Work through the steps in order.

- Write only the code a foundation step needs. No features before step 5.
- This directive is the request to commit each foundation step in the project's own repository. It doesn't cover pushing or deploying.
- Ask before creating accounts, remote repositories or servers, and before anything that costs money.

## 1. Interview

Create the git repository first, so every file from here on is tracked. Then ask a few questions at a time and wait for the answers:

- What are you building, in a sentence or two? Who uses it?
- What must the first version do? What is out of scope?
- Do people sign in? Are there different levels of access? How is the first account created, and what happens when someone forgets a password?
- What data does it keep? Any personal or payment data?
- Where will it run (a server you own, a hosting platform, a device), under what domain, and who looks after it?
- Where will the code be hosted, and which coding agents will work on it?
- Are there languages, frameworks or services you want to use, or to avoid?

Write the answers to `docs/brief.md`.

## 2. Propose the stack

- If the person has chosen a stack, use it.
- Otherwise propose one: language, framework if any, database if any, test runner, formatter and linter, and how it deploys, with one line of reasoning each. Prefer well-documented tools the person can maintain, and the fewest moving parts that meet the brief.
- Wait for approval, then record the choice and the reasons in `docs/decisions.md`. Later decisions of the same weight go there too.

## 3. Write the project's instructions

- Create `AGENTS.md` from agent-base: `base.md` first, then the module for each language, framework and area that applies. An area is a concern that cuts across the code, such as security, interface design, databases or deployment.
- Where agent-base has no module for part of the stack, write a section of up to 30 lines in its place: its idioms, its tooling commands, and the mistakes that matter. Shorter is fine.
- End with a "This project" section: a summary of the brief, the stack, the commands (filled in at step 4) and the layout.
- Make sure each agent the person uses will read it. Codex and Grok read `AGENTS.md` on their own. Claude Code needs a `CLAUDE.md` containing `@AGENTS.md`. Gemini CLI needs `AGENTS.md` in `context.fileName` in `.gemini/settings.json`.
- From here on, follow `AGENTS.md`.

## 4. Build the foundation

Take these one at a time. Each step is tested and committed before the next, and is done only when its check is demonstrably true. Skip a step the brief rules out, and say that you skipped it. If a check needs something that doesn't exist yet, such as a remote or a server, verify locally what you can, mark the step unverified, and say what is left to check.

1. **Layout and commands.** The folder layout, an ignore file covering secrets, dependencies and build output, and one command each to build, test and check. *Check: the commands run, `AGENTS.md` lists them, and the working tree is clean after a build.*
2. **Tests.** A test runner with one real passing test, arranged so one area can run alone. *Check: the test passes, and fails when you break what it tests.*
3. **Checks.** Formatting, linting or static analysis, and a dependency vulnerability scan, all run by the check command. *Check: it passes on a clean tree and fails on a deliberately bad file.*
4. **A running start.** The smallest thing that runs: for a server, one that starts and answers a health route. Config is read from the environment once at startup, with an example file that has the names and no values. *Check: it starts, it refuses to start with a clear message when a required value is missing, and a search of the repository finds no secret values.*
5. **CI.** The check command runs on every push. *Check: a pushed commit shows a passing run.*
6. **Sign-in and access**, if people sign in. One place decides who may do what, every route goes through it, and there is a way to create the first account. *Check: tests prove a signed-out request to a protected route is refused, and that each access level reaches only what it should.*
7. **Deploy**, if it runs on a server. One command or CI job, HTTPS with certificates that renew on their own, a health check, and a way to roll back. *Check: a deploy from a clean checkout works, and the rollback has been tried.*
8. **README.** What the project is, and how to run, test and deploy it. *Check: following it from a clean clone gets the project running and its tests passing.*

When the foundation is done, report what was built, what was skipped, and anything you couldn't verify.

## 5. Plan the first feature

Pick the smallest feature that exercises the foundation end to end. Write a short plan: what it does, the ways it can fail, and the tests. Get approval, then build it test-first.
