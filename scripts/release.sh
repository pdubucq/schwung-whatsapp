#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
cd "$REPO_ROOT"

json_value() {
  sed -n "s/.*\"$1\"[[:space:]]*:[[:space:]]*\"\([^\"]*\)\".*/\1/p" "$2" | head -n1
}

VERSION="$(json_value version module.json)"
REL_VERSION="$(json_value version release.json)"
REL_URL="$(json_value download_url release.json)"

if [ -z "$VERSION" ]; then
  echo "Cannot read version from module.json" >&2
  exit 1
fi
if [ "$VERSION" != "$REL_VERSION" ]; then
  echo "module.json version ($VERSION) does not match release.json version ($REL_VERSION)" >&2
  exit 1
fi
case "$REL_URL" in
  */v"$VERSION"/whatsapp-module.tar.gz) ;;
  *)
    echo "release.json download_url ($REL_URL) does not point at v$VERSION/whatsapp-module.tar.gz" >&2
    exit 1
    ;;
esac
if [ -n "$(git status --porcelain)" ]; then
  echo "Working tree is not clean; commit before releasing." >&2
  exit 1
fi

TAG="v$VERSION"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
  echo "Tag $TAG already exists." >&2
  exit 1
fi

git tag -a "$TAG" -m "Release $TAG"
echo "Created $TAG. Push it to start the release build:"
echo "  git push origin $TAG"
