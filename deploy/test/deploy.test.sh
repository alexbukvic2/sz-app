#!/usr/bin/env bash
# Tests for deploy/deploy.sh: what runs after a deploy, a failed one included.
# Runs a copy with stub docker, git and curl, so nothing is deployed. Needs
# Linux (flock), as on the VM: bash deploy/test/deploy.test.sh
#
# The stubs read the image tag compose would start (BACKEND_IMAGE_TAG):
#   docker  logs each call; `up` fails for tags in STUB_UP_FAILS
#   curl    /health fails for tags in STUB_UNHEALTHY
#   git     fails if STUB_GIT_FAILS is set
set -uo pipefail

src=$(cd "$(dirname "$0")/.." && pwd)
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT

mkdir "$root/bin"
cat > "$root/bin/docker" <<'STUB'
#!/usr/bin/env bash
echo "$*" | grep -q ' up ' && echo "up $BACKEND_IMAGE_TAG" >> "$STUB_LOG"
[[ " $* " == *" up "* && " ${STUB_UP_FAILS:-} " == *" $BACKEND_IMAGE_TAG "* ]] && exit 1
exit 0
STUB
cat > "$root/bin/curl" <<'STUB'
#!/usr/bin/env bash
[[ " ${STUB_UNHEALTHY:-} " == *" $BACKEND_IMAGE_TAG "* ]] && exit 22
echo ok
STUB
cat > "$root/bin/git" <<'STUB'
#!/usr/bin/env bash
[[ -z ${STUB_GIT_FAILS:-} ]]
STUB
printf '#!/bin/sh\n' > "$root/bin/sleep"
chmod +x "$root/bin/"*

failures=0

# deploy <tag in .env, empty for none> <tag to deploy> [VAR=value ...]
# Sets status, env_tag (tag in .env afterwards), started (tags `up` started,
# in order) and last (last line of the output).
deploy() {
  local prev=$1 tag=$2; shift 2
  local dir=$root/run
  rm -rf "$dir"; mkdir "$dir"
  cp "$src/deploy.sh" "$src/lib.sh" "$dir/"
  printf 'BACKEND_IMAGE_TAG=%s\nAPI_DOMAIN=api.example\n' "$prev" > "$dir/.env"
  : > "$root/log"
  output=$(env -i HOME="$HOME" PATH="$root/bin:$PATH" STUB_LOG="$root/log" "$@" \
    "$dir/deploy.sh" "$tag" 2>&1)
  status=$?
  env_tag=$(sed -n 's/^BACKEND_IMAGE_TAG=//p' "$dir/.env")
  started=$(sed -n 's/^up //p' "$root/log" | paste -sd' ' -)
  last=$(tail -n 1 <<<"$output")
}

check() { # check <name> <condition>
  if eval "$2"; then
    echo "ok   $1"
  else
    echo "FAIL $1 (status=$status, .env=$env_tag, started=[$started], last=$last)"
    failures=$((failures + 1))
  fi
}

deploy old new
check "a healthy deploy switches .env to the new tag" \
  '[[ $status == 0 && $env_tag == new && $started == new ]]'

deploy old new STUB_UNHEALTHY=new
check "a failed health check rolls back to the previous tag" \
  '[[ $status != 0 && $env_tag == old && $started == "new old" && $last == *"rolled back to old, which is healthy"* ]]'

deploy old new STUB_UP_FAILS=new
check "a failed up -d (e.g. a migration) rolls back to the previous tag" \
  '[[ $status != 0 && $env_tag == old && $started == "new old" && $last == *"rolled back to old, which is healthy"* ]]'

deploy old new STUB_UNHEALTHY="new old"
check "a failed rollback says the API may be down" \
  '[[ $status != 0 && $env_tag == old && $started == "new old" && $last == *"rollback to old failed too"* ]]'

deploy old new STUB_GIT_FAILS=1
check "a failed git pull changes nothing" \
  '[[ $status != 0 && $env_tag == old && -z $started && $last == *"nothing changed: old is still running"* ]]'

deploy "" new STUB_UNHEALTHY=new
check "a failed first deploy has nothing to roll back to" \
  '[[ $status != 0 && -z $env_tag && $started == new && $last == *"no previous version"* ]]'

(( failures == 0 )) || { echo "$failures failed"; exit 1; }
