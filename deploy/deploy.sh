#!/usr/bin/env bash
# Deploy a backend image on the VM: ./deploy/deploy.sh <image tag>
# The tag is a full commit SHA of a main build, or vX.Y.Z. If the new server
# does not come up, the previous tag is started again (the schema stays:
# migrations work with the previous server, docs/adr/0005). To go back to
# an older version by hand, run it again with that tag.
# CI runs it through ci-deploy.sh after every main image build; a lock keeps
# CI and manual deploys from running at the same time.
# Pulls only the backend image; Postgres and Caddy are updated on purpose
# (deploy/README.md › Ažuriranje Postgres-a i Caddy-ja).
set -Eeuo pipefail

tag=${1:?usage: deploy.sh <image tag>}
cd "$(dirname "$0")"

# The lock is on the deploy folder itself: no lock file whose owner could
# lock out a later deploy.
exec 9<.
if ! flock -w 600 9; then
  echo "another deploy has held the lock for 10 minutes; nothing changed" >&2
  exit 1
fi

. ./lib.sh
prev=${BACKEND_IMAGE_TAG:-}
echo "current tag: ${prev:-<none>}"
trap 'echo "deploy of $tag failed at line $LINENO, nothing changed: ${prev:-no version} is still running" >&2' ERR

git pull --ff-only
compose=(docker compose -f compose.prod.yaml)
# lib.sh exported the old tag, and compose prefers the environment over .env.
export BACKEND_IMAGE_TAG=$tag
"${compose[@]}" pull migrate server
trap - ERR

# start: migrations first, the server only if they succeed; then /health.
start() {
  "${compose[@]}" up -d --remove-orphans || return 1
  for _ in {1..30}; do
    if curl -fs -m 5 "https://$API_DOMAIN/health"; then echo; return 0; fi
    sleep 2
  done
  return 1
}

if start; then
  sed -i "s/^BACKEND_IMAGE_TAG=.*/BACKEND_IMAGE_TAG=$tag/" .env
  echo "deployed $tag (previous: ${prev:-none})"
  exit 0
fi

"${compose[@]}" ps -a >&2
if [[ -z $prev ]]; then
  echo "deploy of $tag failed, and there is no previous version to roll back to" >&2
  exit 1
fi
echo "deploy of $tag failed; rolling back to $prev" >&2
export BACKEND_IMAGE_TAG=$prev
if start; then
  echo "deploy of $tag failed; rolled back to $prev, which is healthy" >&2
else
  "${compose[@]}" ps -a >&2
  echo "deploy of $tag failed, and the rollback to $prev failed too: the API may be down (try by hand: ./deploy/deploy.sh <tag>)" >&2
fi
exit 1
