#!/usr/bin/env bash
# Audit workflows with zizmor. The online audits need a GitHub token; without
# one (a local run with no gh login) only the offline audits run.
set -euo pipefail

if [ -n "${GH_TOKEN:-}" ]; then
	exec zizmor --pedantic .github
fi
echo "zizmor: GH_TOKEN is not set; running offline audits only" >&2
exec zizmor --pedantic --offline .github
