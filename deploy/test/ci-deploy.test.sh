#!/usr/bin/env bash
# Tests for deploy/ci-deploy.sh, the forced command of the CI deploy key.
# Runs a copy next to a stub deploy.sh, so nothing is deployed. Needs Linux
# (setsid, GNU tail), as on the VM: bash deploy/test/ci-deploy.test.sh
set -uo pipefail

src=$(cd "$(dirname "$0")/.." && pwd)/ci-deploy.sh
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
cp "$src" "$dir/ci-deploy.sh"
cat > "$dir/deploy.sh" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$@" > "$(dirname "$0")/called"
echo "rollback: from the stub"
exit "${STUB_EXIT:-0}"
STUB
chmod +x "$dir/deploy.sh" "$dir/ci-deploy.sh"

failures=0
sha=0123456789abcdef0123456789abcdef01234567

# run <SSH_ORIGINAL_COMMAND or "-" for unset>; sets status, called and output
# shellcheck disable=SC2034 # output is read by check, through eval
run() {
  rm -f "$dir/called"
  if [[ $1 == - ]]; then
    output=$(env -u SSH_ORIGINAL_COMMAND "$dir/ci-deploy.sh" 2>&1)
  else
    output=$(SSH_ORIGINAL_COMMAND=$1 "$dir/ci-deploy.sh" 2>&1)
  fi
  status=$?
  called=$(cat "$dir/called" 2>/dev/null || echo "<not called>")
}

check() { # check <name> <condition>
  if eval "$2"; then echo "ok   $1"; else echo "FAIL $1 (status=$status, called=$called)"; failures=$((failures + 1)); fi
}

run "$sha"
check "deploys a full commit SHA" '[[ $status == 0 && $called == "$sha" ]]'

STUB_EXIT=1 run "$sha"
check "fails when the deploy fails" '[[ $status != 0 && $called == "$sha" ]]'
check "passes on the deploy output" '[[ $output == *"rollback: from the stub"* ]]'

for bad in - "" "${sha:0:39}" "${sha}0" "0123456789ABCDEF0123456789ABCDEF01234567" "v0.1.0" "$sha; id" "$sha id" "$(printf '%s\nid' "$sha")" "bash" "../deploy.sh $sha"; do
  run "$bad"
  check "rejects $(printf %q "$bad")" '[[ $status != 0 && $called == "<not called>" ]]'
done

(( failures == 0 )) || { echo "$failures failed"; exit 1; }
