#!/usr/bin/env bash
# Remove Darvazeh and give the browsers their previous proxy settings back.
# Your tested server list and settings stay in ~/.local/share/darvazeh unless you pass --purge.
set -euo pipefail
APP_DIR="$HOME/.local/share/darvazeh/app"

if [ -d "$APP_DIR/darvazeh" ]; then
  PYTHONPATH="$APP_DIR" python3 -m darvazeh off || true
fi
systemctl --user disable --now darvazeh.service >/dev/null 2>&1 || true
rm -f "$HOME/.config/systemd/user/darvazeh.service"
systemctl --user daemon-reload || true
rm -f "$HOME/.local/bin/darvazeh" \
      "$HOME/.local/share/applications/darvazeh.desktop" \
      "$HOME/Desktop/darvazeh.desktop" \
      "$HOME/.local/share/icons/hicolor/scalable/apps/darvazeh.svg" \
      "$HOME/.local/share/applications/io.github.darvazeh.Darvazeh.desktop" \
      "$HOME"/.local/share/icons/hicolor/*/apps/io.github.darvazeh.Darvazeh.*
rm -rf "$APP_DIR"
if [ "${1:-}" = "--purge" ]; then
  rm -rf "$HOME/.local/share/darvazeh"
fi
echo "Darvazeh removed."
