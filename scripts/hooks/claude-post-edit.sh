#!/usr/bin/env bash
# Claude Code PostToolUse hook: format an edited Go file and lint its package.
# Findings go to stderr with exit 2, which hands them back to the agent.
set -uo pipefail

file=$(jq -r '.tool_input.file_path // empty')
case "$file" in
*.go) ;;
*) exit 0 ;;
esac
[ -f "$file" ] || exit 0

cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}" || exit 0
case "$file" in
"$PWD"/*) ;;
*) exit 0 ;;
esac

if ! out=$(mise exec -- golangci-lint fmt "$file" 2>&1); then
	echo "$out" >&2
	exit 2
fi
if ! out=$(mise exec -- golangci-lint run --fast-only "$(dirname "$file")/..." 2>&1); then
	echo "$out" >&2
	exit 2
fi
