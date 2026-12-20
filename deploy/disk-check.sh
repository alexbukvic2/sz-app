#!/usr/bin/env bash
# Disk usage check, run by cron every 15 minutes (host/cron). Pings
# healthchecks.io: success under the threshold, /fail above it. A missing ping
# also alerts, so this doubles as "the VM is up".
set -euo pipefail

cd "$(dirname "$0")"
. ./lib.sh
: "${HC_DISK_URL:?}"
limit=${DISK_ALERT_PERCENT:-80}

used=$(df --output=pcent / | tail -1 | tr -dc 0-9)
path=""
(( used >= limit )) && path=/fail
hc "$HC_DISK_URL" "$path" "disk / at ${used}% (limit ${limit}%)"
