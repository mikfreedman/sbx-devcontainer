#!/usr/bin/env bash
# Claude Code Stop hook: do not end a turn with failing lint or tests.
# Exit 2 blocks the stop and returns the output to the agent.
set -uo pipefail

input=$(cat)
# A stop that this hook already blocked once is allowed through, so a check
# the agent cannot fix does not loop forever.
if [ "$(printf '%s' "$input" | jq -r '.stop_hook_active // false')" = "true" ]; then
	exit 0
fi

cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}" || exit 0
# Nothing to check when no Go, module or lint config has changed.
if [ -z "$(git status --porcelain -- '*.go' go.mod go.sum .golangci.yaml)" ]; then
	exit 0
fi

if ! out=$(mise run check:fast 2>&1); then
	echo "$out" | tail -n 60 >&2
	echo "mise run check:fast failed; fix the findings above before finishing." >&2
	exit 2
fi
