<!-- when: handing work to subagents, running several agents on one codebase, or asked for a lean project or for lower usage or cost -->
# Lean project

Use this when a task is handed to subagents or several agents work on one codebase, and when the user says "lean project" or mentions usage, cost or limits.

The lead is the agent the user talks to. It plans, briefs, reviews and makes small fixes. Worker agents do the large pieces of work under the limits in their brief. If another agent started you, you are a worker: keep to your brief, and don't start agents of your own unless it says to. Where the project's own notes differ from this module, they win.

## Models

- Don't run workers on the most expensive model by default. Use the cheapest one for searches, reading and mechanical edits, and a mid-priced one for writing code.
- Ask the user before using the most expensive model, and say which part of the work needs it.
- To change a running worker's model, start a new agent with a handover note.

## Limits in every brief

Write these into each brief, with numbers that fit the task:

- **Scope:** the files or area to change, and what to leave alone.
- **Builds:** at most 2 rounds, or 3 for a large change.
- **Tests:** the tests for the area touched while working, then the project's full check once at the end.
- **Screenshots:** one run, and at most 4 images read.
- **Stop rule:** if it doesn't work after the allowed rounds, stop and report where it stands.
- **Report:** what changed, which files, what was verified and what wasn't.

Get a yes from the user before load tests, soak tests, long test loops, video recording or anything billed per run. Say roughly what it will use. A limit never removes a check the project requires: if a worker reaches its limit first, it reports the check as not run.

## Work the lead does itself

- Make a fix of a few lines directly. A new agent has to read the code before it can make the same edit.
- Search for the lines you need and read that range, not the whole file.
- Put several small fixes into one build and one test run.

## Reusing and replacing workers

- Send follow-up work on the same part of the code to the worker that already knows it. In Claude Code, use `SendMessage` with its agent ID.
- Start a new agent for a different part of the code.
- Replace a worker that gets things wrong because it lost earlier details, once its current step is saved.
- A handover note says what is done, which branch and files matter, which decisions are made, what to avoid, and the limits.
- After a worker's context has been summarized, repeat the decisions that matter in your next message. In Claude Code, `python3 agents/skills/lean-project/agent-size.py [agent-id ...]` prints each worker's context size and how many times it was summarized.

## Verification

- Prefer a check that prints text or numbers over one that needs images or a person at the screen: a unit test, a headless run, a request against a local server, a comparison of output files.
- When the look of something matters, capture only the screens that changed and read those yourself.
- Check a worker's report against its diff before you tell the user the work is done.

## Several workers at once

- Give workers that write code at the same time a git worktree and branch each. Name in each brief the files the others are changing.
- Run one build or full test run at a time on a machine. Workers check for a running one before they start theirs.
- Give each worker its own build output folder. Never build into a folder the user is running the program from.
- When you edit a file a worker is also using, tell it which file and which changes to keep.

## Interruptions

- Have workers save after each working step: a commit on their own branch if the project lets agents commit, otherwise the files on disk and a note of what is done.
- After an interruption, read each worker's branch, last commit and uncommitted files before resuming it, and put that state in the message.
- Confirm that a resume succeeded before telling the user the worker is running.
- List the paused jobs by name.

## The user's attention

- Don't ask again about something the user passed over.
- Hold follow-ups that aren't urgent until the current work is merged, then raise them together.
