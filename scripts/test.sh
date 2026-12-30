#!/usr/bin/env bash
# Runs the Go test suite for wa-service, in the build image (or with a local Go
# toolchain when SKIP_DOCKER=1).
#
# Usage:  ./scripts/test.sh
#         SKIP_DOCKER=1 ./scripts/test.sh
set -euo pipefail

cd "$(dirname "$0")/.."
REPO="$(pwd)"

if [ -n "${SKIP_DOCKER:-}" ]; then
    exec bash scripts/in-docker/test.sh
fi

. scripts/docker.sh
IMAGE="$(builder_image "$REPO")"
run_docker run --rm \
    -v "$(docker_path "$REPO")":/build \
    -v schwung-whatsapp-gomod:/tmp/go-mod-cache \
    -v schwung-whatsapp-gocache:/tmp/go-cache \
    "$IMAGE" bash /build/scripts/in-docker/test.sh
