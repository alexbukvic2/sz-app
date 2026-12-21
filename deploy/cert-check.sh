#!/usr/bin/env bash
# TLS certificate check, run by cron once a day (host/cron). Caddy renews the
# certificate about 30 days before it expires; fewer than CERT_ALERT_DAYS left
# means renewal is failing. Pings healthchecks.io: success, or /fail when the
# certificate is too close to expiry or cannot be read. Better Stack's free
# plan has no certificate expiry alert, so this one covers it.
set -euo pipefail

cd "$(dirname "$0")"
. ./lib.sh
: "${HC_CERT_URL:?}"
days=${CERT_ALERT_DAYS:-14}

cert=$(openssl s_client -connect "$API_DOMAIN:443" -servername "$API_DOMAIN" </dev/null 2>/dev/null |
  openssl x509 2>/dev/null) || cert=""
if [[ -z $cert ]]; then
  hc "$HC_CERT_URL" /fail "no certificate from $API_DOMAIN:443"
  exit 1
fi

expiry=$(openssl x509 -noout -enddate <<<"$cert")
path=""
openssl x509 -noout -checkend $((days * 86400)) <<<"$cert" >/dev/null || path=/fail
hc "$HC_CERT_URL" "$path" "certificate expires ${expiry#notAfter=} (limit ${days} days)"
