# UI agents kit

Agent instructions for building user interfaces: visual patterns, status indicators and copy to avoid, and a short check before calling UI work done. Not tied to a framework or language; install it alongside a language kit such as [`go`](../go/README.md).

## What's here

| Path | What it does |
| --- | --- |
| `AGENTS.md` | UI rules for any agent: things to avoid in layout, color, status, decoration and copy, plus a done check. Installed as `.agent-base/ui.md`. |
| `manifest` | What `install.sh ui` copies, and where. |

## Add it to a project

To copy the files by hand instead, see [Manual install](../README.md#manual-install). With the installer (see [Automatic install and updates](../README.md#automatic-install-and-updates) for cloning), from your project's root:

```bash
~/agent-base/install.sh ui
```

The UI rules are installed to `.agent-base/ui.md` and imported from a managed section at the top of your `AGENTS.md`, next to any other kits. To upgrade later, see [Upgrade](../README.md#upgrade).

Claude Code loads `AGENTS.md` only when `CLAUDE.md` imports it with `@AGENTS.md`. The `go` kit's `CLAUDE.md` already does; if your project has no such import, the installer tells you how to add it.

## Credit

The "Things to avoid" list is adapted from [birep's gist](https://gist.github.com/birep/bb865b2799d3f86d55fde62d7911afbb).
