#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
lab=examples/asynchronous-communication/example
# Run inside the lesson so that mise stops only this project's daemons.
stop() { (cd "$lab" && mise daemons stop); }
trap stop EXIT
(
  cd "$lab"
  mise run start
  bash "$root/scripts/smoke.sh"
  mise daemons stop api reports checks site
)
mise -C "$lab" exec -- bash "$root/scripts/check.sh"
python3 scripts/package.py
python3 scripts/check_archives.py
