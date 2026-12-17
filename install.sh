#!/usr/bin/env bash
# Installs Zecnero Miner for Linux (x86_64).
#
#   curl -fsSL https://github.com/mndgdd/ZecneroMiner-Linux/releases/latest/download/install.sh | bash
#   ./install.sh                install from this folder (needs dist/ or the binary here)
#   ./install.sh --system       install to /usr/local/bin (asks for sudo)
#   ./install.sh --desktop-icon also drop a launcher on the desktop (on by default
#                               when a desktop session is detected)
#   ./install.sh --no-desktop-icon   skip the desktop launcher
#   ./install.sh --uninstall    remove the program (settings are kept)
set -euo pipefail

REPO="mndgdd/ZecneroMiner-Linux"
BIN="zecnero-miner-gui"
ASSET="$BIN-linux-amd64.tar.gz"
HERE="$(cd "$(dirname "$0")" 2>/dev/null && pwd || echo .)"
MODE="auto"
DESKTOP_ICON="auto"

for arg in "$@"; do
  case "$arg" in
    --system) MODE="system" ;;
    --uninstall) MODE="uninstall" ;;
    --user) MODE="user" ;;
    --desktop-icon) DESKTOP_ICON="yes" ;;
    --no-desktop-icon) DESKTOP_ICON="no" ;;
    -h | --help)
      sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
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

is_system_install() {
  case "$(install_dir)" in /usr/local/*) return 0 ;; *) return 1 ;; esac
}

applications_dir() {
  if is_system_install; then echo "/usr/share/applications"; else printf '%s/.local/share/applications' "$HOME"; fi
}

icons_dir() {
  if is_system_install; then echo "/usr/share/icons/hicolor/scalable/apps"; else printf '%s/.local/share/icons/hicolor/scalable/apps' "$HOME"; fi
}

desktop_file() {
  printf '%s/zecnero-miner.desktop' "$(applications_dir)"
}

ICON_SVG='<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#F7931A"/><stop offset="1" stop-color="#B45309"/></linearGradient></defs><rect width="256" height="256" rx="56" fill="#101826"/><circle cx="128" cy="128" r="78" fill="none" stroke="url(#g)" stroke-width="10" opacity=".55"/><path d="M84 88h88l-56 80h56" fill="none" stroke="url(#g)" stroke-width="18" stroke-linecap="round" stroke-linejoin="round"/></svg>'

write_icon() {
  mkdir -p "$(icons_dir)"
  printf '%s\n' "$ICON_SVG" >"$(icons_dir)/zecnero-miner.svg"
}

# desktop_exec: build the Exec= value. Paths with spaces (e.g. /opt/My Miner/)
# break the menu entry unless they are quoted; a literal "%" must be doubled
# because "%" starts a field code in .desktop files.
desktop_exec() {
  p="$(printf '%s' "$1" | sed 's/%/%%/g')"
  printf '"%s"' "$p"
}

write_desktop_entry() {
  target="$1"
  exec_line="$(desktop_exec "$target")"
  df="$(desktop_file)"
  mkdir -p "$(dirname "$df")"
  write_icon
  cat >"$df" <<EOF
[Desktop Entry]
Type=Application
Name=Zecnero Miner
Comment=Mine Zecnero (ZMR) with a window
Exec=$exec_line
Icon=zecnero-miner
Terminal=false
StartupNotify=true
Categories=Network;
Keywords=zecnero;zmr;mining;miner;
EOF
  command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$(applications_dir)" >/dev/null 2>&1 || true
  echo "menu entry: $df"
  echo "icon: $(icons_dir)/zecnero-miner.svg"
}

desktop_dir() {
  d=""
  command -v xdg-user-dir >/dev/null 2>&1 && d="$(xdg-user-dir DESKTOP 2>/dev/null || true)"
  if [ -z "$d" ] || [ "$d" = "$HOME" ]; then d="$HOME/Desktop"; fi
  printf '%s' "$d"
}

write_desktop_icon() {
  [ "$DESKTOP_ICON" = "no" ] && return 0
  dd="$(desktop_dir)"
  if [ ! -d "$dd" ]; then
    # "auto" only touches real desktop sessions; --desktop-icon creates it anyway.
    if [ "$DESKTOP_ICON" = "auto" ] && [ -z "${XDG_CURRENT_DESKTOP:-}" ]; then return 0; fi
    mkdir -p "$dd" 2>/dev/null || return 0
  fi
  if cp "$(desktop_file)" "$dd/zecnero-miner.desktop" 2>/dev/null; then
    chmod +x "$dd/zecnero-miner.desktop" 2>/dev/null || true
    # GNOME asks "Allow launching" until the launcher is marked trusted.
    command -v gio >/dev/null 2>&1 && gio set "$dd/zecnero-miner.desktop" metadata::trusted true 2>/dev/null || true
    echo "desktop icon: $dd/zecnero-miner.desktop"
  fi
}

if [ "$MODE" = "uninstall" ]; then
  say "uninstalling"
  for p in /usr/local/bin/$BIN "$HOME/.local/bin/$BIN"; do
    [ -e "$p" ] && rm -f "$p" && echo "removed $p"
  done
  for df in /usr/share/applications/zecnero-miner.desktop \
            "$HOME/.local/share/applications/zecnero-miner.desktop" \
            /root/.local/share/applications/zecnero-miner.desktop; do
    [ -e "$df" ] && rm -f "$df" && echo "removed $df"
  done
  for ic in /usr/share/icons/hicolor/scalable/apps/zecnero-miner.svg \
            "$HOME/.local/share/icons/hicolor/scalable/apps/zecnero-miner.svg" \
            /root/.local/share/icons/hicolor/scalable/apps/zecnero-miner.svg; do
    [ -e "$ic" ] && rm -f "$ic" && echo "removed $ic"
  done
  for di in "$(desktop_dir)/zecnero-miner.desktop" "$HOME/Desktop/zecnero-miner.desktop" /root/Desktop/zecnero-miner.desktop; do
    [ -e "$di" ] && rm -f "$di" && echo "removed $di"
  done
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
write_desktop_icon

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
