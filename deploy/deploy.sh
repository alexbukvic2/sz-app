#!/usr/bin/env bash
# Deploy a backend image on the VM: ./deploy/deploy.sh <image tag>
# The tag is a full commit SHA of a main build, or vX.Y.Z. To roll back,
# run it again with the previous tag (printed on success and on failure).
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
rollback="rollback: ./deploy/deploy.sh $prev"
[[ -n $prev ]] || rollback="rollback: none, this was the first deploy"
trap 'echo "deploy of $tag failed at line $LINENO, nothing changed: ${prev:-no version} is still running" >&2' ERR

git pull --ff-only
# lib.sh exported the old tag, and compose prefers the environment over .env.
export BACKEND_IMAGE_TAG=$tag

compose=(docker compose -f compose.prod.yaml)
"${compose[@]}" pull migrate server
# Migrations run first; if they fail, the server is not replaced.
trap 'echo "deploy of $tag failed at line $LINENO; the server may already run $tag ($rollback)" >&2' ERR
"${compose[@]}" up -d --remove-orphans
# Only now: until the server is switched, .env keeps naming the running tag.
sed -i "s/^BACKEND_IMAGE_TAG=.*/BACKEND_IMAGE_TAG=$tag/" .env
trap - ERR

for _ in {1..30}; do
  if curl -fs -m 5 "https://$API_DOMAIN/health"; then
    echo; echo "deployed $tag ($rollback)"
    exit 0
  fi
  sleep 2
done
echo "health check failed after deploying $tag ($rollback)" >&2
"${compose[@]}" ps -a >&2
exit 1
