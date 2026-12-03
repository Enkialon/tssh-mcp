#!/usr/bin/env bash
# Install tssh-mcp from GitHub Releases.
#
# Usage:
#   ./scripts/install.sh                 # install the latest release
#   ./scripts/install.sh 1.0.0           # install a specific version
#   TSSH_MCP_INSTALL_DIR=~/.local/bin ./scripts/install.sh
#
# Environment:
#   TSSH_MCP_VERSION       release version (without the leading "v")
#   TSSH_MCP_INSTALL_DIR   target directory (default: ~/.local/bin)
set -euo pipefail

REPO="Enkialon/tssh-mcp"
VERSION="${1:-${TSSH_MCP_VERSION:-}}"
INSTALL_DIR="${TSSH_MCP_INSTALL_DIR:-$HOME/.local/bin}"

die() { echo "error: $*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "missing required command: $1"; }

need curl
need tar

case "$(uname -s)" in
  Linux) os="linux" ;;
  *)
    die "no prebuilt archive for $(uname -s); build from source with: go build -o tssh-mcp ./cmd/tssh-mcp"
    ;;
esac

case "$(uname -m)" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *) die "unsupported architecture: $(uname -m)" ;;
esac

if [[ -z "$VERSION" ]]; then
  latest="$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")"
  VERSION="${latest##*/}"
fi
VERSION="${VERSION#v}"
[[ -n "$VERSION" ]] || die "could not determine the latest version"

name="tssh-mcp_${VERSION}_${os}_${arch}"
base="https://github.com/${REPO}/releases/download/v${VERSION}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "==> downloading ${name}"
curl -fsSL "${base}/${name}.tar.gz" -o "${tmp}/${name}.tar.gz"
curl -fsSL "${base}/SHA256SUMS.txt" -o "${tmp}/SHA256SUMS.txt"

echo "==> verifying checksum"
if command -v sha256sum >/dev/null 2>&1; then
  (cd "$tmp" && grep -F "${name}.tar.gz" SHA256SUMS.txt | sha256sum -c -)
elif command -v shasum >/dev/null 2>&1; then
  (cd "$tmp" && grep -F "${name}.tar.gz" SHA256SUMS.txt | shasum -a 256 -c -)
else
  die "missing sha256sum or shasum"
fi

tar -xzf "${tmp}/${name}.tar.gz" -C "$tmp"
[[ -f "${tmp}/${name}/tssh-mcp" ]] || die "binary not found in archive"

mkdir -p "$INSTALL_DIR"
install -m 0755 "${tmp}/${name}/tssh-mcp" "${INSTALL_DIR}/tssh-mcp"

echo "==> installed ${INSTALL_DIR}/tssh-mcp"
"${INSTALL_DIR}/tssh-mcp" -version || true

case ":$PATH:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    echo
    echo "note: ${INSTALL_DIR} is not on your PATH. Add it with:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac
