#!/usr/bin/env bash
# Installs Zecnero Miner for Linux (x86_64).
#
#   curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
#   ./install.sh                install from this folder (needs dist/ or the binary here)
#   ./install.sh --system       install to /usr/local/bin (asks for sudo)
#   ./install.sh --uninstall    remove the program (settings are kept)
set -euo pipefail

REPO="mndgdd/ZecneroMiner-Linux"
BIN="zecnero-miner-gui"
ASSET="$BIN-linux-amd64.tar.gz"
HERE="$(cd "$(dirname "$0")" 2>/dev/null && pwd || echo .)"
MODE="auto"

for arg in "$@"; do
  case "$arg" in
    --system) MODE="system" ;;
    --uninstall) MODE="uninstall" ;;
    --user) MODE="user" ;;
    -h | --help)
      sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

say() { printf '\n== %s\n' "$*"; }
die() {
  printf '\n%s\n' "$*" >&2
  exit 1
}

install_dir() {
  case "$MODE" in
    system) echo "/usr/local/bin" ;;
    user) echo "$HOME/.local/bin" ;;
    *)
      if [ -w /usr/local/bin ] && [ "$(id -u)" = 0 ]; then
        echo "/usr/local/bin"
      else
        echo "$HOME/.local/bin"
      fi
      ;;
  esac
}

desktop_file() {
  printf '%s/.local/share/applications/zecnero-miner.desktop' "$HOME"
}

write_desktop_entry() {
  target="$1"
  df="$(desktop_file)"
  mkdir -p "$(dirname "$df")"
  cat >"$df" <<EOF
[Desktop Entry]
Type=Application
Name=Zecnero Miner
Comment=Mine Zecnero (ZMR) with a window
Exec=$target
Terminal=false
Categories=Network;
Keywords=zecnero;zmr;mining;miner;
EOF
  echo "menu entry: $df"
}

if [ "$MODE" = "uninstall" ]; then
  say "uninstalling"
  for p in /usr/local/bin/$BIN "$HOME/.local/bin/$BIN"; do
    [ -e "$p" ] && rm -f "$p" && echo "removed $p"
  done
  rm -f "$(desktop_file)"
  echo "settings and logs kept in ~/.config/zecnero-miner-gui and ~/.local/share/zecnero-miner-gui"
  exit 0
fi

case "$(uname -m)" in
  x86_64 | amd64) ;;
  *) die "This build is for x86_64. On arm64 machines run the official miner instead: https://downloads.zecnero.org/mainnet/install-miner.sh" ;;
esac

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

src=""
for cand in "$HERE/dist/$BIN" "$HERE/$BIN" "$HERE/dist/$ASSET"; do
  [ -e "$cand" ] && src="$cand" && break
done

if [ -z "$src" ]; then
  say "downloading the newest release"
  command -v curl >/dev/null || die "curl is required"
  api="https://api.github.com/repos/$REPO/releases/latest"
  url="$(curl -fsSL "$api" | grep -o "https://[^\"]*$ASSET" | head -1 || true)"
  [ -n "$url" ] || die "No release asset $ASSET yet. Build it with ./build.sh and upload it, or install from a folder that has the binary."
  curl -fL --retry 3 -o "$TMP/$ASSET" "$url"
  tar -C "$TMP" -xzf "$TMP/$ASSET"
  src="$(find "$TMP" -type f -name "$BIN" | head -1)"
fi

if [ -d "$src" ]; then
  src="$src/$BIN"
fi
[ -f "$src" ] || die "binary not found: $src"

dir="$(install_dir)"
say "installing to $dir"
mkdir -p "$dir"
if [ ! -w "$dir" ]; then
  command -v sudo >/dev/null || die "$dir is not writable and sudo is missing"
  sudo install -m 0755 "$src" "$dir/$BIN"
else
  install -m 0755 "$src" "$dir/$BIN"
fi

write_desktop_entry "$dir/$BIN"

# Make it a global command: not every distro has ~/.local/bin in PATH.
add_path() {
  f="$1"
  [ -f "$f" ] || return 1
  grep -qs 'zecnero-miner-gui PATH' "$f" && return 0
  printf '\n# zecnero-miner-gui PATH\nexport PATH="%s:$PATH"\n' "$dir" >>"$f" 2>/dev/null
}

case ":$PATH:" in
  *":$dir:"*) ;;
  *)
    added=""
    add_path "$HOME/.profile" && added="$HOME/.profile"
    case "${SHELL:-}" in
      *zsh*) add_path "$HOME/.zshrc" && added="$added $HOME/.zshrc" ;;
      *) add_path "$HOME/.bashrc" && added="$added $HOME/.bashrc" ;;
    esac
    if [ -n "$added" ]; then
      echo "PATH: $dir added to: $added"
      echo "      open a new terminal, or run: source ${added%% *}"
    else
      echo "note: $dir is not in PATH: export PATH=\"$dir:\$PATH\""
    fi
    ;;
esac

# TLS to the pool needs a CA bundle; minimal images (Alpine, some containers) ship none.
if [ ! -e /etc/ssl/certs/ca-certificates.crt ] && [ ! -d /etc/ssl/certs ]; then
  echo "warning: no CA certificates found. The pool needs TLS: install the ca-certificates package."
fi

say "done"
echo "Start it with:  $BIN"
echo "Terminal mode:  $BIN --cli"
echo "Server page:    $BIN --headless   (then open http://127.0.0.1:31337/ ; for SSH: ssh -L 31337:127.0.0.1:31337 host)"
