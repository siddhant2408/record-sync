#!/usr/bin/env bash
set -euo pipefail

URL="${URL:-http://localhost:8080/sync}"
RECORD_ID="${1:-demo}"
PROVIDER="${PROVIDER:-salesforce}"
COUNT="${COUNT:-20}"
SLEEP_MS="${SLEEP_MS:-50}"

echo "Sending ${COUNT} update events to ${URL} for record_id=${RECORD_ID}"

for i in $(seq 1 "$COUNT"); do
  payload=$(cat <<JSON
{
  "record_id": "${RECORD_ID}",
  "provider": "${PROVIDER}",
  "action": "update",
  "payload": {
    "name": "User ${i}",
    "email": "user${i}@example.com"
  }
}
JSON
)
  curl -s -X POST "$URL" \
    -H 'Content-Type: application/json' \
    -d "$payload" >/dev/null
  printf "sent update %02d\r" "$i"
  sleep "$(awk "BEGIN { printf \"%.3f\", ${SLEEP_MS}/1000 }")"
done

echo
echo "Done."
