#!/usr/bin/env bash
# Build tssh-mcp release archives for Linux and Windows locally.
#
# Usage:
#   ./scripts/build.sh              # version from git describe (e.g. v1.0.0 -> 1.0.0)
#   ./scripts/build.sh 1.0.0        # explicit version
#
# Output: dist/tssh-mcp_<version>_<os>_<arch>.{tar.gz,zip} + dist/SHA256SUMS.txt
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${1:-}"
if [[ -z "$VERSION" ]]; then
  VERSION="$(git describe --tags --always --dirty 2>/dev/null || true)"
  VERSION="${VERSION#v}"
  [[ -z "$VERSION" ]] && VERSION="0.0.0-dev"
fi

if [[ "$VERSION" != *dev* ]]; then
  # keep release versions clean, e.g. 1.0.0
  VERSION="${VERSION%%-*}"
fi

OUT="dist"
TARGETS=("linux/amd64" "linux/arm64" "windows/amd64" "windows/arm64")

rm -rf "$OUT"
mkdir -p "$OUT"

for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  ext=""
  [[ "$GOOS" == "windows" ]] && ext=".exe"

  name="tssh-mcp_${VERSION}_${GOOS}_${GOARCH}"
  stage="$OUT/$name"
  mkdir -p "$stage"

  echo "==> building $name"
  CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o "$stage/tssh-mcp${ext}" ./cmd/tssh-mcp

  cp README.md INSTALL.md "$stage/"

  if [[ "$GOOS" == "windows" ]]; then
    (cd "$OUT" && zip -qr "${name}.zip" "$name")
  else
    (cd "$OUT" && tar -czf "${name}.tar.gz" "$name")
  fi
  rm -rf "$stage"
done

(cd "$OUT" && sha256sum tssh-mcp_*.tar.gz tssh-mcp_*.zip > SHA256SUMS.txt)
echo
echo "done: $OUT/"
ls -lh "$OUT"
