#!/usr/bin/env bash
# Remove Darvazeh from Linux. See apps/linux/scripts/uninstall.sh.
exec "$(cd "$(dirname "$0")/.." && pwd)/apps/linux/scripts/uninstall.sh" "$@"
