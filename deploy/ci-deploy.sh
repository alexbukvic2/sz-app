#!/usr/bin/env bash
# Forced command of the CI deploy key (deploy/README.md › Automatski deploy):
# in ~/.ssh/authorized_keys the key may run only this script. The command CI
# sent is in SSH_ORIGINAL_COMMAND and must be a full commit SHA of a main
# build; anything else is refused before deploy.sh runs.
set -euo pipefail

sha=${SSH_ORIGINAL_COMMAND:-}
if [[ ! $sha =~ ^[0-9a-f]{40}$ ]]; then
  echo "refused: expected a full commit SHA" >&2
  exit 2
fi

# Detached from the SSH session, so a cancelled or timed-out CI job cannot
# stop the deploy half-way. Its output is streamed from the log, which stays
# in /tmp if the connection drops before the end.
log=$(mktemp /tmp/sz-deploy.XXXXXX)
setsid "$(dirname "$0")/deploy.sh" "$sha" </dev/null >"$log" 2>&1 &
pid=$!
tail -n +1 -f --pid="$pid" "$log"
status=0
wait "$pid" || status=$?
rm -f "$log"
exit "$status"
