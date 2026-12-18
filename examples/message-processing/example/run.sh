#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
case "${1:-}" in
  token) exec mise exec -- .lab/audit -role token ;;
  api|checks|site|reports) exec mise daemons start "$1" ;;
  *) echo 'usage: bash run.sh api|checks|site|reports|token' >&2; exit 1 ;;
esac
