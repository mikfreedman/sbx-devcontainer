#!/usr/bin/env bash
# Fail when any function is unreachable from the binaries or their tests.
set -euo pipefail

out=$(deadcode -test ./...)
if [ -n "$out" ]; then
	echo "$out" >&2
	echo "deadcode: unreachable functions found" >&2
	exit 1
fi
