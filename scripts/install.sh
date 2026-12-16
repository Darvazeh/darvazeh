#!/usr/bin/env bash
# Install Darvazeh on Linux. Kept at the repository root so `./scripts/install.sh` keeps working;
# the Linux app lives in apps/linux.
exec "$(cd "$(dirname "$0")/.." && pwd)/apps/linux/scripts/install.sh" "$@"
