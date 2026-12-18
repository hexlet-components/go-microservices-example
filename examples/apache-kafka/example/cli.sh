#!/usr/bin/env bash
set -euo pipefail
bin=.lab/kafka/bin
topic="first-audit-$$-$(date +%s)"
"$bin/kafka-topics.sh" --bootstrap-server "$KAFKA_BROKERS" --create --topic "$topic" --partitions 1 --replication-factor 1
printf 'a1\tAuditCreated\n' | "$bin/kafka-console-producer.sh" --bootstrap-server "$KAFKA_BROKERS" --topic "$topic" --property parse.key=true
"$bin/kafka-console-consumer.sh" --bootstrap-server "$KAFKA_BROKERS" --topic "$topic" --from-beginning --max-messages 1 --timeout-ms 15000 --property print.key=true
