#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mise run setup
mise daemons start pg broker
mise run topics
