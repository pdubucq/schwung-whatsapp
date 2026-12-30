#!/usr/bin/env bash
# Builds the WhatsApp module for the Ableton Move (aarch64), in Docker.
#
# Usage:  ./scripts/build.sh
#         SKIP_DOCKER=1 ./scripts/build.sh   # with a local Go 1.26+ toolchain
#
# Output:
#   dist/whatsapp/              the directory that goes onto the Move
#     module.json  ui.js  help.json  service.sh  wa-service
#   dist/whatsapp-module.tar.gz the same, for a GitHub release
set -euo pipefail

cd "$(dirname "$0")/.."
REPO="$(pwd)"

if [ -n "${SKIP_DOCKER:-}" ]; then
    exec bash scripts/in-docker/build.sh
fi

. scripts/docker.sh
IMAGE="$(builder_image "$REPO")"
run_docker run --rm -v "$(docker_path "$REPO")":/build "$IMAGE" bash /build/scripts/in-docker/build.sh
