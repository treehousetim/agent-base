# agent-base

Always-on instructions for coding agents. One base file for every project, plus optional modules for a language or an area of work. They go in your project's `AGENTS.md`, which Codex, Grok, Gemini and Claude Code can all read.

Install them with the `base` command, which also keeps them up to date, or by hand, by copying text.

## What's here

| File | For |
| --- | --- |
| [`base.md`](base.md) | Every project: how to work, tests, verifying before claiming done, security, dependencies, commits, writing. |
| `lang/` | A language, with its framework where there is one: [Go](lang/go.md), [JavaScript with Vue](lang/javascript-vue.md), [PHP with Slim](lang/php-slim.md), [TypeScript](lang/typescript.md). |
| `stack/` | A whole application, which brings the modules it requires: [`spa-php`](stack/spa-php.md) is a Vue front end on a PHP Slim backend, and [`spa-go`](stack/spa-go.md) is the same on Go. Both use PostgreSQL. |
| `area/` | A concern that cuts across the code: [bug hunting](area/bug-hunt.md), [deployment](area/deploy.md), [PostgreSQL](area/postgres.md), [security](area/security.md), [user interfaces](area/ui.md). |
| `skills/` | A way of working: [`lean-project`](skills/lean-project/SKILL.md) runs a large task with subagents under fixed limits. Each is a folder that holds its rules and any scripts they use, and `AGENTS.md` points to it. |
| `kit/` | Rules for one kind of business software, installed as a file of its own that `AGENTS.md` points to. A kit brings the kits it builds on: [`crm`](kit/crm.md), and on top of it [`crm-b2b`](kit/crm-b2b.md) for selling to businesses and [`crm-b2c`](kit/crm-b2c.md) for selling to consumers. [`money`](kit/money.md) holds how amounts are stored, and these build on it: [`invoicing`](kit/invoicing.md), [`ledger`](kit/ledger.md), [`subscriptions`](kit/subscriptions.md), [`shop`](kit/shop.md), and [`transactions`](kit/transactions.md) for accounts, with [`budget`](kit/budget.md) on top of that. The others stand alone: [`inventory`](kit/inventory.md), [`booking`](kit/booking.md), [`jobs`](kit/jobs.md) for field service, [`projects`](kit/projects.md), [`staff`](kit/staff.md), [`helpdesk`](kit/helpdesk.md) and [`mailing`](kit/mailing.md). |
| [`start.md`](start.md) | A one-time directive for starting a new project. Not part of `AGENTS.md`. |
| [`extras/`](extras/README.md) | Optional skills, subagents, hooks and tooling for particular stacks and agents. |

## Install with `base`

`base` adds modules to your `AGENTS.md`, shows what's installed, and upgrades modules without touching your own text or your edits.

On macOS or Linux:

```bash
/bin/sh -c "$(curl -fsSL https://github.com/treehousetim/agent-base/releases/latest/download/install.sh)"
```

It downloads the latest release for your system, checks it against the release's checksums, and puts `base` in `/usr/local/bin` if you can write there, otherwise in `~/.local/bin`. Two environment variables change what it does: `BASE_VERSION` picks a release, such as `v0.0.4`, and `BASE_INSTALL_DIR` picks the folder.

On Windows, in PowerShell:

```powershell
irm https://github.com/treehousetim/agent-base/releases/latest/download/install.ps1 | iex
```

It does the same, puts `base.exe` in `%LOCALAPPDATA%\Programs\base`, and adds that folder to your `PATH`. It reads the same two settings, as environment variables.

With Go installed, `go install github.com/treehousetim/agent-base/cmd/base@latest` works on any system.

Then, from your project's root:

```bash
base init spa-php ui
```

That adds the base instructions and the modules you named to the top of `AGENTS.md`, above anything already there, and creates a `CLAUDE.md` that imports it if you have none. `spa-php` is a stack, so it also adds the modules it requires: `php-slim`, `javascript-vue` and `postgres`.

| Command | What it does |
| --- | --- |
| `base init [module...]` | Adds the base instructions, plus any modules named. |
| `base add <module...>` | Adds modules in a fixed order: base, then languages, stacks, areas, skills and kits. A stack or kit brings the modules it requires. |
| `base remove <module...>` | Removes the modules named, and refuses one you edited unless you pass `--force`. Removing a stack or kit leaves the modules it requires. |
| `base list` | Shows every module and what each stack or kit requires. Installed modules have a check mark, and are bold in a terminal. |
| `base list installed` | Shows only the installed modules. `base list -i` and any start of the word, such as `base list i`, do the same. |
| `base status` | Shows installed modules, whether each is current, edited or has an update, and whether your agents will read the file. |
| `base diff [module...]` | Compares installed modules with the ones in your version of `base`. |
| `base upgrade [module...]` | Updates modules you haven't edited. |
| `base start` | Prints the directive for starting a new project. |
| `base self-update` | Replaces `base` with the latest release, after checking the download against the release's checksums. The only command that uses the network. |
| `base help`, `base version` | Print the command list, or the version. `-h`, `--help`, `-?`, `-v` and `--version` work too. |

### How it keeps track

Each module sits in `AGENTS.md` between two marker lines:

```markdown
<!-- base:go v0.0.3 1a2b3c4d5e6f -->
# Go
...
<!-- /base:go -->
```

The opening marker records the version the text came from and a hash of it. Nothing else is stored, so there is no extra file to commit.

- **Text outside the markers is yours.** `base` never changes it.
- **A module you edited is kept.** `upgrade` and `remove` leave it alone and say so. `base diff` shows your changes, and `--force` overrides.
- **Markers must stay on their own lines.** If one is deleted or damaged, `base` reports the line and changes nothing until you fix it.

Kits and skills are the exception to where the text goes. A kit's rules are written to `agents/kit/<name>.md`, and its block in `AGENTS.md` holds one line that tells the agent when to read that file:

```markdown
<!-- base:crm-b2b v0.1.0 1a2b3c4d5e6f -->
- When working on companies, their contacts, or opportunities such as bids and quotes, read `agents/kit/crm.md`, then `agents/kit/crm-b2b.md` before changing anything.
<!-- /base:crm-b2b -->
```

A skill works the same way with a folder: its rules are written to `agents/skills/<name>/SKILL.md`, its scripts go beside them, and its line names each file.

The agent loads the rules only for work they apply to. Commit the `agents/` files with `AGENTS.md`. The hash covers the line and the files, so an edit to any of them is kept in the same way, and `base upgrade` puts back a file that was deleted. `base` won't overwrite a file already at that path that it didn't write.

### Update or uninstall

The modules are built into the `base` binary. To get newer ones, run `base self-update`, then run `base upgrade` in each project. Running the install line again does the same as `base self-update`. If someone else upgraded a project with a newer `base` than yours, yours tells you to update and leaves those modules alone.

`base` never checks for a new release by itself. `base self-update` is the only command that uses the network.

To uninstall, delete the `base` file. `command -v base`, or `Get-Command base` in PowerShell, shows where it is.

## Install by hand

Get the files: clone the repository, or download a release and unpack it.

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

To update, get a newer release, replace the module text with the same `cat` line, and review the change with `git diff`.

Text installed this way has no markers, so `base` doesn't know about it. Use one way or the other in a project.

## After installing

Add your project's own notes below the modules. Where they differ from the base instructions, your notes win.

Make sure your agents read the file. `base status` checks the last two for you.

| Agent | What it needs |
| --- | --- |
| Codex | Nothing. It reads `AGENTS.md`. |
| Grok Build | Nothing. It reads `AGENTS.md`. |
| Claude Code | A `CLAUDE.md` containing the line `@AGENTS.md`. |
| Gemini CLI | `AGENTS.md` listed in `context.fileName` in `.gemini/settings.json`. |

## Starting a new project

In an empty folder, run `base start` and give your agent what it prints. With a clone, tell the agent to read the file instead:

> Read ~/agent-base/start.md and begin.

It interviews you, proposes a stack and waits for your approval, writes the project's `AGENTS.md` from the modules that fit, and builds a tested foundation one checked step at a time. No application code ships with agent-base: the agent builds the foundation in the stack you choose.

## Moving from v0.0.2 or earlier

Those versions installed kits with `install.sh`. The installer and the `go` and `ui` kits are gone; their instructions are now `lang/go.md` and `area/ui.md`.

1. In your `AGENTS.md`, delete the old instructions, then run `base init go` (add `ui` if you had the `ui` kit). The old instructions are:
   - installed with v0.0.2: the section between `<!-- agent-base:start -->` and `<!-- agent-base:end -->`,
   - installed with v0.0.1: the Go instructions, or the "Linked instructions" section.
2. Delete `.agent-base/`, and `agent-rules/` if you have it.
3. Keep everything else. Your `Makefile`, `.claude/` files and `internal/testkit/golden.go` are unchanged, and now live in [`extras/go`](extras/README.md).

The old installer is still in the `v0.0.2` tag. The `install.sh` here now is a different script: it installs the `base` command.

## Writing a module

A module is one Markdown file of up to 30 lines, in `lang/`, `stack/`, `area/`, `skills/` or `kit/`. A skill is a folder, `skills/<name>/`, with its rules in `SKILL.md`, which may be longer, and its scripts beside it. A language that is used through one framework gets a module for the pair, such as `lang/php-slim.md`, of up to 70 lines. A stack's or kit's first line names the modules it requires, each by its path: `<!-- require: lang/php-slim lang/javascript-vue area/postgres -->` for a stack, `<!-- require: kit/money -->` for a kit. A kit's next line, and a skill's first, says when to read it: `<!-- when: working on companies or bids -->`. The rules for what belongs in one are in [AGENTS.md](AGENTS.md).

## Versions

Releases are tagged `v<version>` on GitHub. The version counts releases, one digit per segment: the 1st release is `0.0.1`, the 10th is `0.1.0`, and the 100th is `1.0.0`. The full rules are in [AGENTS.md](AGENTS.md#releases).

## Credit

The list in `area/ui.md` is adapted from [birep's gist](https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb).

## License

[MIT](LICENSE)
