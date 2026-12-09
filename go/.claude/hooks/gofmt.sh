#!/bin/sh
# PostToolUse hook: gofmt any .go file Claude just edited or wrote.
file=$(jq -r '.tool_input.file_path // empty')
case "$file" in
  *.go) [ -f "$file" ] && gofmt -w "$file" ;;
esac
exit 0
