#!/usr/bin/env bash
# Install Darvazeh for the current user (no root needed).
#   - copies the app to ~/.local/share/darvazeh/app
#   - runs the background relay as a systemd --user service (starts at login)
#   - adds the menu entry, desktop icon and a `darvazeh` command
# Upgrades from the old "IranConnect" name keep your tested server list and settings.
set -euo pipefail

SRC="$(cd "$(dirname "$0")/.." && pwd)"   # apps/linux
ROOT="$(cd "$SRC/../.." && pwd)"         # repository root (shared assets)
APP_DIR="$HOME/.local/share/darvazeh/app"
BIN_DIR="$HOME/.local/bin"
UNIT_DIR="$HOME/.config/systemd/user"
ICON_DIR="$HOME/.local/share/icons/hicolor/scalable/apps"
APPS_DIR="$HOME/.local/share/applications"

need() { command -v "$1" >/dev/null 2>&1 || { echo "Missing: $1 ($2)"; exit 1; }; }
need python3 "Python 3.10+"
need curl "used to test servers"
python3 - <<'PY' || { echo "Missing: PyGObject with GTK 4 (python3-gi, gir1.2-gtk-4.0)"; exit 1; }
import gi
gi.require_version("Gtk", "4.0")
PY
python3 -c 'import gi; gi.require_version("Adw", "1")' 2>/dev/null ||
  echo "Tip: install libadwaita (gir1.2-adw-1 / libadwaita) so the window follows your system's light/dark style."

# --- migrate from IranConnect ------------------------------------------------
if systemctl --user list-unit-files iranconnect.service >/dev/null 2>&1; then
  systemctl --user disable --now iranconnect.service >/dev/null 2>&1 || true
  rm -f "$UNIT_DIR/iranconnect.service"
fi
pkill -f "IranConnect/run.py" 2>/dev/null || true
if [ -d "$HOME/.local/share/iranconnect" ] && [ ! -e "$HOME/.local/share/darvazeh" ]; then
  mv "$HOME/.local/share/iranconnect" "$HOME/.local/share/darvazeh"
  [ -f "$HOME/.local/share/darvazeh/iranconnect.log" ] && mv "$HOME/.local/share/darvazeh/iranconnect.log" "$HOME/.local/share/darvazeh/darvazeh.log"
fi
rm -f "$APPS_DIR/iranconnect.desktop" "$HOME/Desktop/iranconnect.desktop"

# --- app ---------------------------------------------------------------------
systemctl --user stop darvazeh.service >/dev/null 2>&1 || true
mkdir -p "$APP_DIR" "$BIN_DIR" "$UNIT_DIR" "$ICON_DIR" "$APPS_DIR"
rm -rf "$APP_DIR/darvazeh"
cp -r "$SRC/src/darvazeh" "$APP_DIR/"
find "$APP_DIR" -name '__pycache__' -type d -prune -exec rm -rf {} +

cat > "$BIN_DIR/darvazeh" <<SH
#!/bin/sh
PYTHONPATH="$APP_DIR" exec /usr/bin/python3 -m darvazeh "\$@"
SH
chmod +x "$BIN_DIR/darvazeh"

APP_ID="io.github.darvazeh.Darvazeh"
ICONS="$HOME/.local/share/icons/hicolor"
cp "$ROOT/assets/logo.svg" "$ICONS/scalable/apps/$APP_ID.svg"
if command -v rsvg-convert >/dev/null; then
  for s in 16 24 32 48 64 128 256; do
    mkdir -p "$ICONS/${s}x${s}/apps"
    rsvg-convert -w "$s" -h "$s" "$ROOT/assets/logo.svg" -o "$ICONS/${s}x${s}/apps/$APP_ID.png"
  done
fi
# old names from earlier versions
rm -f "$ICONS/scalable/apps/darvazeh.svg" "$APPS_DIR/darvazeh.desktop" "$HOME/Desktop/darvazeh.desktop"
sed "s|@APP_DIR@|$APP_DIR|g" "$SRC/packaging/$APP_ID.desktop" > "$APPS_DIR/$APP_ID.desktop"
if [ -d "$HOME/Desktop" ]; then
  cp "$APPS_DIR/$APP_ID.desktop" "$HOME/Desktop/darvazeh.desktop"
  chmod +x "$HOME/Desktop/darvazeh.desktop"
fi
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -t "$ICONS" 2>/dev/null || true
command -v update-desktop-database >/dev/null && update-desktop-database -q "$APPS_DIR" 2>/dev/null || true
command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true

# --- background service ------------------------------------------------------
sed "s|@APP_DIR@|$APP_DIR|g" "$SRC/packaging/darvazeh.service" > "$UNIT_DIR/darvazeh.service"
systemctl --user daemon-reload
systemctl --user enable --now darvazeh.service

echo "Darvazeh installed."
echo "  Open it from the app menu, or run: darvazeh"
echo "  Uninstall: $ROOT/scripts/uninstall.sh"
