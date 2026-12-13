# UI agents kit

Agent instructions for building user interfaces: visual patterns, status indicators and copy to avoid, and a short check before calling UI work done. Not tied to a framework or language; install it alongside a language kit such as [`go`](../go/README.md).

## What's here

| Path | What it does |
| --- | --- |
| `AGENTS.md` | UI rules for any agent: things to avoid in layout, color, status, decoration and copy, plus a done check. |
| `manifest` | What `install.sh ui` copies, and where. |

## Add it to a project

See the [main README](../README.md) for cloning. From your project's root:

```bash
~/agent-base/install.sh ui
```

If the project already has an `AGENTS.md` (for example from the `go` kit), the UI rules go to `agent-rules/ui.md` and are linked from your `AGENTS.md`.

Claude Code loads `AGENTS.md` only when `CLAUDE.md` imports it with `@AGENTS.md`. The `go` kit's `CLAUDE.md` already does; otherwise add that line yourself.

## Credit

The "Things to avoid" list is adapted from [birep's gist](https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb).
