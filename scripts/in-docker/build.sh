#!/usr/bin/env bash
# Container side of scripts/build.sh: builds the WhatsApp module for the Move.
# Also used directly by `SKIP_DOCKER=1 scripts/build.sh` with a local Go 1.26+.
set -euo pipefail

cd "$(dirname "$0")/../.."
MODULE_ID="whatsapp"
OUTPUT_BASENAME="${OUTPUT_BASENAME:-whatsapp-module}"

rm -rf "dist/$MODULE_ID"
mkdir -p "dist/$MODULE_ID"

echo "Building wa-service (linux/arm64, static, pure Go)..."
# -buildvcs=false: inside the container the bind-mounted repo belongs to another
# user, so git refuses ("dubious ownership") and VCS stamping fails.
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -buildvcs=false -trimpath -ldflags="-s -w" \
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

echo "==> dist/$MODULE_ID/"
echo "==> dist/${OUTPUT_BASENAME}.tar.gz"
