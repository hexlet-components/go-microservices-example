#!/usr/bin/env bash
# Called in the lesson directory. Keep databases local and cache only tools.
set -euo pipefail
umask 077
mkdir -p .lab
cache="${XDG_CACHE_HOME:-$HOME/.cache}/hexlet-go-audit"
mkdir -p "$cache"

fetch() (
  url=$1
  expected=$2
  target="$cache/${url##*/}"
  if [ ! -d "$target" ]; then
    tmp=$(mktemp -d "$cache/download.XXXXXX")
    trap 'rm -rf "$tmp"' EXIT
    curl -fsSL --retry 3 --max-time 300 "$url" -o "$tmp/archive"
    (cd "$tmp" && echo "$expected  archive" | shasum -a "$3" -c -)
    mkdir "$tmp/unpacked"
    tar -xzf "$tmp/archive" --strip-components=1 -C "$tmp/unpacked"
    mv "$tmp/unpacked" "$target"
  fi
  ln -sfn "$target" ".lab/$4"
)

postgres_setup() (
  pg_home=$(mise where postgres@18.7)
  export PATH="$pg_home/bin:$PATH"
  [ ! -e .lab/db ] || exit 0
  # Short private socket path also works inside deeply nested checkouts.
  socket=$(mktemp -d /tmp/go-audit.XXXXXX)
  stage=$(mktemp -d "$PWD/.lab/cluster.XXXXXX")
  # shellcheck disable=SC2329 # called by the EXIT trap
  cleanup() {
    if [ -f "$stage/postmaster.pid" ]; then pg_ctl -D "$stage" -m fast -w stop; fi
    rm -rf "$socket" "$stage"
  }
  trap cleanup EXIT
  initdb -D "$stage" --locale=C -E UTF8 --auth-local=trust --auth-host=scram-sha-256 >/dev/null
  pg_ctl -D "$stage" -l "$stage/setup.log" -o "-k $socket -h '' -p 57438" -w start
  for db in requests checks reports; do
    psql -X -h "$socket" -p 57438 -v ON_ERROR_STOP=1 postgres <<SQL
CREATE ROLE $db LOGIN PASSWORD '$db-local';
CREATE DATABASE $db OWNER $db;
REVOKE CONNECT ON DATABASE $db FROM PUBLIC;
SQL
  done
  pg_ctl -D "$stage" -m fast -w stop
  mv "$stage" .lab/db
)

kafka_setup() {
  fetch https://dlcdn.apache.org/kafka/4.4.0/kafka_2.13-4.4.0.tgz \
    f5ceba8a265ab6bb2d68362b1f6859a95e15d60ef92ba83b43fdf065b557dc18e98d6383c15b9977320e25b3a2c8b6f11decb17b0fa6c0f163423793a0eb95cb 512 kafka
  cat > .lab/server.properties <<'PROPERTIES'
process.roles=broker,controller
node.id=1
controller.quorum.bootstrap.servers=127.0.0.1:19093
listeners=PLAINTEXT://127.0.0.1:19092,CONTROLLER://127.0.0.1:19093
advertised.listeners=PLAINTEXT://127.0.0.1:19092
controller.listener.names=CONTROLLER
listener.security.protocol.map=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT
log.dirs=.lab/kafka-data
offsets.topic.replication.factor=1
transaction.state.log.replication.factor=1
transaction.state.log.min.isr=1
group.initial.rebalance.delay.ms=0
PROPERTIES
  if [ ! -f .lab/kafka-data/meta.properties ]; then
    storage=.lab/kafka/bin/kafka-storage.sh
    "$storage" format --standalone -t "$("$storage" random-uuid)" -c .lab/server.properties
  fi
}

observability_setup() {
  platform="$(go env GOOS)-$(go env GOARCH)"
  case "$1-$platform" in
    jaeger-darwin-amd64) sum=adbb03574cb3cd426cde05f610a59f1b0583ac15ec5ce0448686f005e556d236 ;;
    jaeger-darwin-arm64) sum=ed4f00636e5a909cf8ce3fcdaf26a1ea7977163fe29da8fb5031b37a6a9682c4 ;;
    jaeger-linux-amd64) sum=4b7bd152ed31d2205e4e73b873d289c61cd3fabaecc86443070143448d40b753 ;;
    jaeger-linux-arm64) sum=cae0446021462a6da5e1dc2663d047450cb5974e4e398886d2adcaca05d26ab7 ;;
    prometheus-darwin-amd64) sum=4828ff9547ed628178fb21aa53f7325669cb131eeca77fda502e38b806578948 ;;
    prometheus-darwin-arm64) sum=9b104a44c145964e774e03a846a81a7021afc2647410a8d486119ca72e8523df ;;
    prometheus-linux-amd64) sum=9a73a05033c76ccec9dba2285eabdd897d347186908fa79417356f915fdb9427 ;;
    prometheus-linux-arm64) sum=149efa3659ecb9b656f49ed1c3f6527e5d069730a0f7f54e072afa8f2377ae04 ;;
    *) echo "Unsupported platform $platform" >&2; exit 1 ;;
  esac
  if [ "$1" = jaeger ]; then
    url="https://github.com/jaegertracing/jaeger/releases/download/v2.23.0/jaeger-2.23.0-$platform.tar.gz"
  else
    url="https://github.com/prometheus/prometheus/releases/download/v3.17.0/prometheus-3.17.0.$platform.tar.gz"
  fi
  fetch "$url" "$sum" 256 "$1"
}

for tool in "$@"; do
  case "$tool" in
    pg) postgres_setup ;;
    broker) kafka_setup ;;
    prometheus|jaeger) observability_setup "$tool" ;;
    audit|telemetry) go build -o ".lab/$tool" "./cmd/$tool" ;;
    topics)
      for topic in audit-created audit-checked; do
        .lab/kafka/bin/kafka-topics.sh --bootstrap-server "$KAFKA_BROKERS" \
          --create --if-not-exists --topic "$topic" --partitions "${PARTITIONS:-1}" --replication-factor 1
      done ;;
    *) echo "Unknown component $tool" >&2; exit 1 ;;
  esac
done
