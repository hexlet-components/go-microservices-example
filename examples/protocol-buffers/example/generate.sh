#!/usr/bin/env bash
set -euo pipefail
GOBIN="$PWD/.tools" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
protoc --plugin=protoc-gen-go="$PWD/.tools/protoc-gen-go" \
  --go_out=. --go_opt=module=hexlet.local/protocol-buffers result.proto
