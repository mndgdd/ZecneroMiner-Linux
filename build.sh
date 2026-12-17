#!/usr/bin/env bash
# Builds zecnero-miner-gui: one self-contained Linux binary with the official
# xmrig-zecnero miner and the window pages inside it.
#
#   ./build.sh              build for linux/amd64 into dist/
#   ./build.sh --refresh    download the official miner again
#   GARBLE=1 ./build.sh     obfuscate with garble (names and string literals)
#   ARCH=arm64 ./build.sh   build for another architecture (needs that miner)
set -euo pipefail
cd "$(dirname "$0")"

GO="${GO:-go}"
ARCH="${ARCH:-amd64}"
# The official publisher ships the miner for x86_64 only. For another
# architecture put a miner built from the published source at the path below.
case "$ARCH" in
  amd64)
    MINER_URL="https://downloads.zecnero.org/mainnet-v1.0.0/xmrig-zecnero-linux-x86_64.tar.xz"
    MINER_SHA256="19c2fbb3b0de29a982b2f36d881851baffaa8f3c013360ff287e40f4d4d135bd"
    ASSET="assets/xmrig-zecnero"
    ;;
  *)
    MINER_URL=""
    MINER_SHA256=""
    ASSET="assets/xmrig-zecnero-$ARCH"
    ;;
esac
# Inside the repository, not /tmp: on Windows, antivirus may block reading the
# extracted Linux miner outside the project folder.
TMP="$(mktemp -d "$(pwd)/.build.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

say() { printf '\n== %s\n' "$*"; }

if ! command -v "$GO" >/dev/null 2>&1; then
  echo "Go is required: https://go.dev/dl/ (1.21 or newer)" >&2
  exit 1
fi

if [ -n "$MINER_URL" ] && { [ "${1:-}" = "--refresh" ] || [ ! -s "$ASSET" ] || [ "$(wc -c <"$ASSET")" -lt 1048576 ]; }; then
  say "downloading the official miner"
  curl -fsSL --retry 3 -o "$TMP/miner.tar.xz" "$MINER_URL"
  got="$(sha256sum "$TMP/miner.tar.xz" | cut -d' ' -f1)"
  if [ "$got" != "$MINER_SHA256" ]; then
    echo "SHA256 mismatch for the miner tarball" >&2
    echo "  expected $MINER_SHA256" >&2
    echo "  got      $got" >&2
    exit 1
  fi
  mkdir -p "$TMP/x" "$(dirname "$ASSET")"
  tar -xJf "$TMP/miner.tar.xz" -C "$TMP/x"
  miner="$(find "$TMP/x" -type f -name 'xmrig-zecnero*' | head -1)"
  [ -n "$miner" ] || { echo "no xmrig-zecnero in the tarball" >&2; exit 1; }
  install -m 0755 "$miner" "$ASSET"
  echo "miner: $(sha256sum "$ASSET")"
fi

if [ ! -s "$ASSET" ]; then
  echo "No usable miner at $ASSET." >&2
  echo "The official publisher ships xmrig-zecnero for x86_64 Linux only." >&2
  echo "Build one from the published source for linux/$ARCH and place it at $ASSET," >&2
  echo "then run: ARCH=$ARCH ./build.sh" >&2
  exit 1
fi

VERSION="$(sed -n 's/^[[:space:]]*AppVersion = "\(.*\)"/\1/p' config.go | head -1)"
[ -n "$VERSION" ] || { echo "cannot read AppVersion from config.go" >&2; exit 1; }

mkdir -p dist
say "building linux/$ARCH v$VERSION"
BUILD=("$GO" build)
if [ "${GARBLE:-0}" = "1" ]; then
  command -v garble >/dev/null 2>&1 ||
    { echo "garble not found: GOPROXY=https://goproxy.cn go install mvdan.cc/garble@latest" >&2; exit 1; }
  BUILD=(garble -literals build)
  say "obfuscating with garble"
fi
CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" "${BUILD[@]}" -trimpath -ldflags "-s -w" -o "dist/zecnero-miner-gui" .

NAMETAR="zecnero-miner-gui-linux-$ARCH"
rm -rf "dist/$NAMETAR" && mkdir -p "dist/$NAMETAR"
chmod 0755 dist/zecnero-miner-gui
cp dist/zecnero-miner-gui install.sh README.md "dist/$NAMETAR/"
tar -C dist -czf "dist/$NAMETAR.tar.gz" "$NAMETAR"
rm -rf "dist/$NAMETAR"
( cd dist && sha256sum "zecnero-miner-gui" "$NAMETAR.tar.gz" > SHA256SUMS )

say "done"
ls -l dist
cat dist/SHA256SUMS
