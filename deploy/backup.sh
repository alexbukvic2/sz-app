#!/usr/bin/env bash
# Nightly database backup, run by cron (host/cron). Dumps Postgres, encrypts the
# dump with age and uploads it to R2 daily/; on Sundays it is also copied to
# weekly/, on the 1st of the month to monthly/ (server-side, no second upload).
# Never deletes anything: R2 lifecycle rules expire old dumps and bucket locks
# protect them until then. Pings healthchecks.io at start, on success and on failure.
set -Eeuo pipefail

cd "$(dirname "$0")"
. ./lib.sh
: "${POSTGRES_USER:?}" "${POSTGRES_DB:?}" "${BACKUP_AGE_RECIPIENT:?}" "${BACKUP_REMOTE:?}" "${HC_BACKUP_URL:?}"

ping() { hc "$HC_BACKUP_URL" "$@" || true; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'ping /fail "backup failed at line $LINENO"' ERR

ping /start

name="sz-$(date -u +%Y-%m-%dT%H%MZ).dump.age"
docker compose -f compose.prod.yaml exec -T postgres \
  pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom \
  | age -r "$BACKUP_AGE_RECIPIENT" > "$tmp/$name"

size=$(stat -c %s "$tmp/$name")
if (( size < 1024 )); then
  echo "dump is only $size bytes" >&2
  false
fi

rclone copyto --s3-no-check-bucket "$tmp/$name" "$BACKUP_REMOTE/daily/$name"
prefixes=(daily)
[[ $(date +%u) == 7 ]] && prefixes+=(weekly)
[[ $(date +%d) == 01 ]] && prefixes+=(monthly)
for p in "${prefixes[@]:1}"; do
  rclone copyto --s3-no-check-bucket "$BACKUP_REMOTE/daily/$name" "$BACKUP_REMOTE/$p/$name"
done

echo "uploaded $name ($size bytes) to ${prefixes[*]}"
ping "" "$name $size bytes: ${prefixes[*]}"
