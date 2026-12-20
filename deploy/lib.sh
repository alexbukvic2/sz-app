# Sourced by the deploy scripts: loads deploy/.env into the environment and
# defines hc, the healthchecks.io ping.
set -a
. "$(dirname "${BASH_SOURCE[0]}")/.env"
set +a

# hc <ping URL> [/start | /fail] [message]
hc() { curl -fsS -m 10 --retry 5 -o /dev/null --data-raw "${3:-}" "$1${2:-}"; }
