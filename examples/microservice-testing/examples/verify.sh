#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export AUDIT_TEST_REQUESTS_DSN="${AUDIT_TEST_REQUESTS_DSN:-postgres://requests:requests-local@127.0.0.1:57438/requests?sslmode=disable}"
export AUDIT_TEST_CHECKS_DSN="${AUDIT_TEST_CHECKS_DSN:-postgres://checks:checks-local@127.0.0.1:57438/checks?sslmode=disable}"
export AUDIT_TEST_REPORTS_DSN="${AUDIT_TEST_REPORTS_DSN:-postgres://reports:reports-local@127.0.0.1:57438/reports?sslmode=disable}"
export AUDIT_TEST_BROKERS="${AUDIT_TEST_BROKERS:-127.0.0.1:19092}"
export AUDIT_TEST_DATABASE_URL="$AUDIT_TEST_REQUESTS_DSN"
export OUTBOX_TEST_DATABASE_URL="$AUDIT_TEST_REQUESTS_DSN"
export DATABASE_URL="$AUDIT_TEST_REQUESTS_DSN"
export KAFKA_BROKERS="$AUDIT_TEST_BROKERS"
for lesson in basic-application synchronous-communication asynchronous-communication fault-isolation idempotent-consumer data-and-events message-failures contract-evolution database-evolution; do
  module="../../$lesson/example"
  echo "Checking $module"
  (cd "$module" && go test -count=1 -race -v ./...)
done
