#!/usr/bin/env bash
# Build Darvazeh.exe (tray app) and darvazehd.exe (service) for Windows x64
# and arm64 into apps/windows/dist/<arch>/. Works from Linux, macOS or Windows.
#
#   ./build.sh [version]
set -euo pipefail
cd "$(dirname "$0")"
ver="${1:-0.0.0}"

go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json \
  --arch amd64,arm64 --product-version "$ver" --file-version "$ver"

for pair in amd64:x64 arm64:arm64; do
  goarch=${pair%:*}; arch=${pair#*:}
  out="dist/$arch"
  mkdir -p "$out"
  GOOS=windows GOARCH=$goarch CGO_ENABLED=0 go build -trimpath -ldflags="-H=windowsgui -s -w" -o "$out/Darvazeh.exe" .
  (cd ../../core && GOOS=windows GOARCH=$goarch CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
    -o "../apps/windows/$out/darvazehd.exe" ./cmd/darvazehd)
done
rm -f rsrc_windows_*.syso
ls -l dist/*/
