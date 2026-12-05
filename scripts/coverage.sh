#!/usr/bin/env bash
# Fail when statement coverage of internal/ is below the floor.
# Usage: coverage.sh <profile> <minimum-percent>
set -euo pipefail

profile=$1
floor=$2

filtered=$(mktemp)
trap 'rm -f "$filtered"' EXIT
grep -E '^mode:|/internal/' "$profile" >"$filtered"

total=$(go tool cover -func="$filtered" | awk '/^total:/ { sub("%", "", $3); print $3 }')
if [ -z "$total" ]; then
	echo "coverage: no internal/ packages in $profile" >&2
	exit 1
fi

if awk -v total="$total" -v floor="$floor" 'BEGIN { exit !(total < floor) }'; then
	echo "coverage: internal/ is at ${total}%, below the ${floor}% floor" >&2
	exit 1
fi
echo "coverage: internal/ is at ${total}% (floor ${floor}%)"
