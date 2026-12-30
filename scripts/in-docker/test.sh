#!/usr/bin/env bash
# Container side of scripts/test.sh: runs the Go test suite for wa-service.
# Also used directly by `SKIP_DOCKER=1 scripts/test.sh` with a local Go 1.26+.
set -euo pipefail

cd "$(dirname "$0")/../.."
go test -buildvcs=false -count=1 ./...
