#!/usr/bin/env bash
# Run from asynchronous-communication/example after mise run start.
set -euo pipefail
mise daemons stop checks
token=$(mise exec -- .lab/audit -role token)
api() { curl --max-time 15 -fsS -H "Authorization: Bearer $token" "$@"; }
id=$(api -H "Idempotency-Key: test-$(date +%s)-$$" -H 'Content-Type: application/json' \
  -d '{"url":"http://localhost:8090/"}' http://127.0.0.1:8080/audits | jq -er .audit_id)
url="http://127.0.0.1:8080/audits/$id/report"
api "$url" | jq -e --arg id "$id" '.audit_id==$id and .ready==false'
mise daemons start checks
for _ in {1..60}; do
  report=$(api "$url")
  if jq -e '.ready' <<<"$report" >/dev/null; then
    jq -e --arg id "$id" '.audit_id==$id and ([.findings[].code]|sort)==["missing-content-security-policy","missing-content-type-options"]' <<<"$report"
    exit 0
  fi
  sleep 0.5
done
echo "Report not ready: $report" >&2
exit 1
