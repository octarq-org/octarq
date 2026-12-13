#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${OCTARQ_DEMO_URL:-http://127.0.0.1:${OCTARQ_DEMO_PORT:-18080}}"
ADMIN_USER="${OCTARQ_DEMO_ADMIN_USER:-admin}"
ADMIN_PASSWORD="${OCTARQ_DEMO_PASSWORD:-octarq-demo-admin}"
DOMAIN_NAME="${OCTARQ_DEMO_DOMAIN:-demo.example.com}"
MAILBOX_ADDRESS="hello@${DOMAIN_NAME}"

TMP="$(mktemp -d)"
JAR="${TMP}/cookies.txt"
BODY="${TMP}/body.json"
trap 'rm -rf "${TMP}"' EXIT

die() { printf 'seed: %s\n' "$*" >&2; exit 1; }

for _ in $(seq 1 60); do
  if curl -fsS "${BASE_URL}/api/health" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
curl -fsS "${BASE_URL}/api/health" >/dev/null || die "server is not healthy at ${BASE_URL}"

STATUS="$(curl -sS -o "${BODY}" -w '%{http_code}' -c "${JAR}" \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"${ADMIN_USER}\",\"password\":\"${ADMIN_PASSWORD}\"}" \
  "${BASE_URL}/api/auth/login")"
[ "${STATUS}" = "200" ] || die "login failed with ${STATUS}: $(cat "${BODY}")"

CSRF="$(awk '$6 == "octarq_csrf" {print $7}' "${JAR}" | tail -1)"
[ -n "${CSRF}" ] || die "login did not set the octarq_csrf cookie"

api() {
  local method="$1" path="$2" data="${3:-}"
  if [ -n "${data}" ]; then
    STATUS="$(curl -sS -o "${BODY}" -w '%{http_code}' -b "${JAR}" -c "${JAR}" \
      -H 'Content-Type: application/json' -H "X-CSRF-Token: ${CSRF}" \
      -X "${method}" -d "${data}" "${BASE_URL}${path}")"
  else
    STATUS="$(curl -sS -o "${BODY}" -w '%{http_code}' -b "${JAR}" -c "${JAR}" \
      -H "X-CSRF-Token: ${CSRF}" -X "${method}" "${BASE_URL}${path}")"
  fi
}

json_field() {
  python3 -c 'import json,sys; print(json.load(sys.stdin).get(sys.argv[1], ""))' "$1" < "${BODY}"
}

expect_created() {
  case "${STATUS}" in
    200|201) ;;
    409) printf '%s already exists\n' "$1" ;;
    *) die "$1 failed with ${STATUS}: $(cat "${BODY}")" ;;
  esac
}

api GET /api/provider-accounts
[ "${STATUS}" = "200" ] || die "listing provider accounts failed with ${STATUS}: $(cat "${BODY}")"
PROVIDER_ID="$(python3 -c 'import json,sys; print(next((a["id"] for a in json.load(sys.stdin) if a.get("name") == "Demo DNS provider"), ""))' < "${BODY}")"
if [ -z "${PROVIDER_ID}" ]; then
  api POST /api/provider-accounts '{"name":"Demo DNS provider","type":"cloudflare"}'
  expect_created "demo DNS provider"
  PROVIDER_ID="$(json_field id)"
fi
[ -n "${PROVIDER_ID}" ] || die "could not resolve the demo DNS provider id"

api POST /api/domains "{\"name\":\"${DOMAIN_NAME}\",\"providerAccountId\":${PROVIDER_ID},\"note\":\"Seeded demo domain\"}"
expect_created "domain ${DOMAIN_NAME}"

api POST /api/mailboxes "{\"address\":\"${MAILBOX_ADDRESS}\",\"note\":\"Seeded demo mailbox\"}"
expect_created "mailbox ${MAILBOX_ADDRESS}"

api POST /api/links '{"slug":"octarq-demo","target":"https://octarq.org","title":"Octarq demo link"}'
expect_created "link /octarq-demo"

api POST /api/vault/items '{"name":"Demo API token","itemType":"kv_secret","environment":"dev","keyName":"demo.api_token","payload":{"value":"demo-only-not-a-real-secret"},"changeNote":"Seeded demo secret"}'
expect_created "vault item Demo API token"

printf '\nSeeded demo data on %s\n\n' "${BASE_URL}"
list() {
  local path="$1" label="$2"
  api GET "${path}"
  [ "${STATUS}" = "200" ] || die "listing ${path} failed with ${STATUS}: $(cat "${BODY}")"
  printf '%s %s\n' "${label}" "$(cat "${BODY}")"
}
list /api/domains 'domains:  '
list /api/mailboxes 'mailboxes: '
list /api/links 'links:    '
list /api/vault/items 'vault:    '
