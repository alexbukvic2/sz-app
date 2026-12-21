#!/usr/bin/env bash
# Deploy a backend image on the VM: ./deploy/deploy.sh <image tag>
# The tag is a full commit SHA of a main build, or vX.Y.Z. To roll back,
# run it again with the previous tag (printed before the switch).
# Pulls only the backend image; Postgres and Caddy are updated on purpose
# (deploy/README.md › Ažuriranje Postgres-a i Caddy-ja).
set -euo pipefail

tag=${1:?usage: deploy.sh <image tag>}
cd "$(dirname "$0")"
. ./lib.sh
prev=${BACKEND_IMAGE_TAG:-}
echo "current tag: ${prev:-<none>}"

git pull --ff-only
sed -i "s/^BACKEND_IMAGE_TAG=.*/BACKEND_IMAGE_TAG=$tag/" .env
# lib.sh exported the old tag, and compose prefers the environment over .env.
export BACKEND_IMAGE_TAG=$tag

compose=(docker compose -f compose.prod.yaml)
"${compose[@]}" pull migrate server
"${compose[@]}" up -d --remove-orphans

for _ in {1..30}; do
  if curl -fs -m 5 "https://$API_DOMAIN/health"; then
    echo; echo "deployed $tag (rollback: ./deploy/deploy.sh $prev)"
    exit 0
  fi
  sleep 2
done
echo "health check failed after deploying $tag (rollback: ./deploy/deploy.sh $prev)" >&2
"${compose[@]}" ps -a >&2
exit 1
