#!/usr/bin/env bash
# Enforce the commit message rules in AGENTS.md.
# Usage: commit-msg.sh <path-to-commit-message>
set -euo pipefail

msg=$1
subject=$(grep -v '^#' "$msg" | head -n 1)
fail=0

complain() {
	echo "commit-msg: $1" >&2
	fail=1
}

case "$subject" in
Merge\ * | Revert\ * | fixup!\ * | squash!\ *) exit 0 ;;
esac

if [ "${#subject}" -gt 72 ]; then
	complain "subject is ${#subject} characters; keep it to 72 or fewer"
fi
if grep -Eq '^[a-z]+(\([^)]*\))?!?: ' <<<"$subject"; then
	complain "no conventional-commit prefixes; write a plain imperative subject"
fi
if grep -Eq '^[A-Z][a-z]' <<<"$subject"; then
	complain "subject starts lowercase"
fi
if grep -q '\.$' <<<"$subject"; then
	complain "subject has no trailing full stop"
fi
if ! grep -q '^Signed-off-by: ' "$msg"; then
	complain "missing DCO sign-off; commit with 'git commit -s'"
fi
if grep -Eiq '^co-authored-by:|generated with' "$msg"; then
	complain "no co-author or AI attribution lines"
fi

exit "$fail"
