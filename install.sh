#!/bin/sh
# Install the latest docker-ai release binary after checking its SHA-256.
# Usage: curl -fsSL https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/install.sh | sh
#        VERSION=v0.5.0 BINDIR=$HOME/.local/bin sh install.sh
set -eu

REPO="Aj7Ay/docker-ai"
BINDIR="${BINDIR:-/usr/local/bin}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac
case "$os" in linux|darwin) ;; *) echo "unsupported OS: $os" >&2; exit 1 ;; esac

if [ -z "${VERSION:-}" ]; then
  VERSION=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")
  VERSION=${VERSION##*/}
fi
num=${VERSION#v}
file="docker-ai_${num}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/$VERSION"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
echo "Downloading $file ($VERSION)..."
curl -fsSL -o "$tmp/$file" "$base/$file"
curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"

cd "$tmp"
grep " $file\$" checksums.txt > want.txt || { echo "no checksum for $file" >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then sha256sum -c want.txt; else shasum -a 256 -c want.txt; fi
tar -xzf "$file" docker-ai

if [ -w "$BINDIR" ]; then install -m 0755 docker-ai "$BINDIR/docker-ai"
else echo "Installing to $BINDIR (needs sudo)..."; sudo install -m 0755 docker-ai "$BINDIR/docker-ai"; fi
echo "Installed: $("$BINDIR/docker-ai" version)"
