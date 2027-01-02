"""Print each subagent's context size and how often it was summarized.

Usage: python3 agent-size.py [agent-id ...]
With no ID, shows the 10 most recently active subagents.

Reads Claude Code's transcripts under ~/.claude, or CLAUDE_CONFIG_DIR if set.
Their format isn't documented and can change between versions.
"""
import json
import os
import pathlib
import sys

USAGE_KEYS = ("input_tokens", "cache_read_input_tokens", "cache_creation_input_tokens")


def measure(path):
    """Return the tokens in the latest request and the number of summaries."""
    tokens = summaries = 0
    with open(path, encoding="utf-8", errors="replace") as transcript:
        for line in transcript:
            try:
                entry = json.loads(line)
            except ValueError:  # the last line may be half written
                continue
            if not isinstance(entry, dict):
                continue
            if entry.get("subtype") == "compact_boundary":
                summaries += 1
            if entry.get("type") == "assistant":
                usage = (entry.get("message") or {}).get("usage") or {}
                tokens = sum(usage.get(key) or 0 for key in USAGE_KEYS) or tokens
    return tokens, summaries


def main(ids):
    config = os.environ.get("CLAUDE_CONFIG_DIR") or pathlib.Path.home() / ".claude"
    files = list((pathlib.Path(config) / "projects").rglob("agent-*.jsonl"))
    files.sort(key=lambda path: path.stat().st_mtime, reverse=True)
    if ids:
        files = [path for path in files if any(i in path.name for i in ids)]
    else:
        files = files[:10]
    if not files:
        sys.exit("no subagent transcript found")
    for path in files:
        tokens, summaries = measure(path)
        print(f"{path.stem.removeprefix('agent-')}  {tokens:>9,} tokens  {summaries:>2} summaries")


if __name__ == "__main__":
    main(sys.argv[1:])
