#!/bin/sh
set -eu
MODULE_DIR="${SCHWUNG_MODULE_DIR:-$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)}"
BIN="$MODULE_DIR/wa-service"
# Keep the background footprint small: stay on the three non-audio cores the
# manager grants us and cap the Go heap (uploads are streamed, so usage is flat).
export GOMAXPROCS="${GOMAXPROCS:-3}"
export GOMEMLIMIT="${GOMEMLIMIT:-64MiB}"
# Archives extracted without permission bits (or copied over from Windows) can
# leave wa-service non-executable; the manager only chmods this script.
if [ ! -x "$BIN" ]; then
    chmod +x "$BIN" 2>/dev/null || true
fi
exec "$BIN"
