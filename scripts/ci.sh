#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT
light=()
services=()
failed=()

# mise install updates shared symlinks. Finish installs before parallel tests.
for dir in examples/*/*; do
  [[ -d "$dir" ]] || continue
  if [[ ! -f "$dir/mise.toml" || ! -f "$dir/README.md" ]]; then
    echo "Missing mise.toml or README.md in $dir" >&2
    failed+=("$dir")
  elif ! mise -C "$dir" install --quiet; then
    echo "::error::Cannot install tools for $dir"
    failed+=("$dir")
  elif grep -q '^\[daemons\.' "$dir/mise.toml"; then
    services+=("$dir")
  else
    light+=("$dir")
  fi
done

if ((${#light[@]} + ${#services[@]} == 0)); then
  echo "No runnable examples" >&2
  exit 1
fi
toolchain=${light[0]:-${services[0]}}
formatted=$(find "$PWD/examples" "$PWD/scripts" \
  \( -name .tools -o -name .lab \) -prune -o \
  -name '*.go' -exec mise -C "$toolchain" exec -- gofmt -l {} +)
if [[ -n "$formatted" ]]; then
  echo "$formatted"
  failed+=("gofmt")
fi
echo "${#light[@]} standalone examples, ${#services[@]} with services"

check_example() {
  cd "$1"
  if [[ "$2" == services ]]; then
    trap 'mise daemons stop || exit 1' EXIT
  fi
  GOFLAGS=-race mise run test
  if [[ "$2" == services ]]; then
    mise run start
    mise run smoke
  fi
  if [[ -f go.mod ]]; then
    mise exec -- go vet ./...
  fi
}

# Buffer each log so parallel output never interleaves in GitHub Actions.
run_batch() {
  local kind=$1 dir pid i=0
  shift
  local pids=()
  for dir in "$@"; do
    echo "Starting $dir"
    check_example "$dir" "$kind" >"$logs/$i" 2>&1 &
    pids+=("$!")
    i=$((i+1))
  done
  i=0
  for dir in "$@"; do
    pid=${pids[$i]}
    echo "::group::$dir"
    if ! wait "$pid" || grep -q -- '--- SKIP:' "$logs/$i"; then
      failed+=("$dir")
      echo "::error::$dir failed or skipped tests"
      cat "$logs/$i"
    else
      # Kafka alone prints over 2,000 startup lines.
      grep -E '^(ok[[:space:]]|--- PASS:|\[smoke\])' "$logs/$i" || true
    fi
    echo "::endgroup::"
    i=$((i+1))
  done
}

for ((i=0; i<${#light[@]}; i+=2)); do
  run_batch standalone "${light[@]:i:2}"
done
for dir in "${services[@]}"; do
  run_batch services "$dir"
done

if ((${#failed[@]})); then
  printf 'Failed: %s\n' "${failed[@]}"
  exit 1
fi
echo "Passed $((${#light[@]} + ${#services[@]})) examples"
