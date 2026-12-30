#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
MODULE_ID="whatsapp"
DIST_DIR="$REPO_ROOT/dist/$MODULE_ID"

DEVICE="${DEVICE:-move.local}"
# Default to the module owner's account (ableton). Set DEVICE_USER=root if your
# setup only allows root SSH; then the files are chowned to ableton:users.
DEVICE_USER="${DEVICE_USER:-ableton}"
REMOTE="${DEVICE_USER}@${DEVICE}"
REMOTE_DIR="/data/UserData/schwung/modules/tools/$MODULE_ID"
REMOTE_STAGE="$REMOTE_DIR/.staging"

if [ ! -d "$DIST_DIR" ]; then
  echo "Error: $DIST_DIR not found. Run ./scripts/build.sh first." >&2
  exit 1
fi

echo "=== Installing Share with WhatsApp ==="
echo "Device: $REMOTE"
echo "Remote: $REMOTE_DIR"
echo ""

ssh "$REMOTE" "set -e
  mkdir -p '$REMOTE_DIR'
  rm -rf '$REMOTE_STAGE'
  mkdir -p '$REMOTE_STAGE'"
scp -r "$DIST_DIR/"* "$REMOTE:$REMOTE_STAGE/"

# Move each file into place instead of overwriting: a running wa-service keeps
# its old (unlinked) inode, so replacing the binary never fails with "text file
# busy" and existing state (wa-session.db, config.json) is left untouched.
# Staging inside the module dir keeps the move on the same filesystem.
ssh "$REMOTE" "set -e
  for f in '$REMOTE_STAGE'/*; do mv -f \"\$f\" '$REMOTE_DIR'/; done
  rm -rf '$REMOTE_STAGE'
  chmod 755 '$REMOTE_DIR/wa-service' '$REMOTE_DIR/service.sh'
  if [ \"\$(id -u)\" = 0 ]; then chown -R ableton:users '$REMOTE_DIR'; fi"

if [ "${ENABLE_SERVICE:-1}" = "1" ]; then
  echo "Enabling and restarting the background service via Schwung Manager..."
  if ssh "$REMOTE" "wget -q -O /dev/null --post-data='' http://127.0.0.1:7700/api/services/${MODULE_ID}/enable && wget -q -O /dev/null --post-data='' http://127.0.0.1:7700/api/services/${MODULE_ID}/restart"; then
    echo "Service enabled and restarted."
  else
    echo "Could not enable the service automatically. Enable it on the module page in Schwung Manager."
  fi
fi

echo ""
echo "=== Install Complete ==="
