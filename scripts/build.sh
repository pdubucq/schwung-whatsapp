#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
MODULE_ID="whatsapp"
IMAGE_NAME="schwung-whatsapp-builder"
OUTPUT_BASENAME="${OUTPUT_BASENAME:-whatsapp-module}"

if [ -z "${IN_BUILD_CONTAINER:-}" ] && [ -z "${SKIP_DOCKER:-}" ]; then
  echo "=== Share with WhatsApp Module Build (via Docker) ==="
  if ! command -v docker >/dev/null 2>&1; then
    echo "docker is not available; set SKIP_DOCKER=1 to build with a local Go toolchain" >&2
    exit 1
  fi
  if ! docker image inspect "$IMAGE_NAME" >/dev/null 2>&1; then
    docker build -t "$IMAGE_NAME" -f "$SCRIPT_DIR/Dockerfile" "$REPO_ROOT"
  fi
  docker run --rm \
    -v "$REPO_ROOT:/build" \
    -u "$(id -u):$(id -g)" \
    -w /build \
    -e IN_BUILD_CONTAINER=1 \
    -e OUTPUT_BASENAME="$OUTPUT_BASENAME" \
    "$IMAGE_NAME" \
    bash ./scripts/build.sh
  exit 0
fi

cd "$REPO_ROOT"
rm -rf "dist/$MODULE_ID"
mkdir -p "dist/$MODULE_ID"

echo "Building wa-service (linux/arm64, static, pure Go)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags="-s -w" \
  -o "dist/$MODULE_ID/wa-service" ./cmd/wa-service
chmod +x "dist/$MODULE_ID/wa-service"

cp module.json ui.js help.json service.sh "dist/$MODULE_ID/"
chmod +x "dist/$MODULE_ID/service.sh"

if tar --version 2>/dev/null | grep -q 'GNU tar'; then
  # chmod is a no-op on some Windows drives, so set the archive modes
  # explicitly instead of trusting the filesystem modes.
  (
    cd dist
    rm -f "${OUTPUT_BASENAME}.tar" "${OUTPUT_BASENAME}.tar.gz"
    tar -cf "${OUTPUT_BASENAME}.tar" --no-recursion --mode='u=rwx,go=rx' "$MODULE_ID"
    tar -rf "${OUTPUT_BASENAME}.tar" --mode='u=rw,go=r' \
      "$MODULE_ID/module.json" "$MODULE_ID/ui.js" "$MODULE_ID/help.json"
    tar -rf "${OUTPUT_BASENAME}.tar" --mode='u=rwx,go=rx' \
      "$MODULE_ID/service.sh" "$MODULE_ID/wa-service"
    gzip -f "${OUTPUT_BASENAME}.tar"
  )
else
  (
    cd dist
    rm -f "${OUTPUT_BASENAME}.tar" "${OUTPUT_BASENAME}.tar.gz"
    tar -czf "${OUTPUT_BASENAME}.tar.gz" "$MODULE_ID/"
  )
fi

echo "=== Build Complete ==="
echo "Module dir: dist/$MODULE_ID"
echo "Tarball: dist/${OUTPUT_BASENAME}.tar.gz"
