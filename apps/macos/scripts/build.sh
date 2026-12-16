#!/usr/bin/env bash
# Builds Darvazeh.app (universal: Apple silicon and Intel) and a .dmg.
#
#   apps/macos/scripts/build.sh            -> apps/macos/build/Darvazeh.app and Darvazeh-<version>.dmg
#
# Needs Xcode (or its command line tools) and Go. Optional environment:
#   VERSION         defaults to the version in core/version.go
#   SIGN_IDENTITY   "Developer ID Application: ..." to sign for distribution; default "-" (ad-hoc)
#   NOTARY_PROFILE  a `xcrun notarytool store-credentials` profile; notarizes and staples the .dmg
#   DMG=0           skip the .dmg
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
VERSION="${VERSION:-$(sed -n 's/.*Version = "\(.*\)".*/\1/p' "$ROOT/core/version.go")}"
SIGN_IDENTITY="${SIGN_IDENTITY:--}"
OUT="$HERE/build"
APP="$OUT/Darvazeh.app"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

echo "==> Darvazeh $VERSION"
rm -rf "$OUT"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"

echo "==> darvazehd (Go service)"
for arch in arm64 amd64; do
  (cd "$ROOT/core" && CGO_ENABLED=0 GOOS=darwin GOARCH=$arch go build -trimpath -ldflags="-s -w" \
    -o "$TMP/darvazehd-$arch" ./cmd/darvazehd)
done
lipo -create -output "$APP/Contents/MacOS/darvazehd" "$TMP/darvazehd-arm64" "$TMP/darvazehd-amd64"

echo "==> Darvazeh (SwiftUI app)"
(cd "$HERE" && swift build -c release --arch arm64 --arch x86_64)
BIN="$(cd "$HERE" && swift build -c release --arch arm64 --arch x86_64 --show-bin-path)"
cp "$BIN/Darvazeh" "$APP/Contents/MacOS/Darvazeh"

echo "==> Resources"
sed "s/@VERSION@/$VERSION/g" "$HERE/Resources/Info.plist" > "$APP/Contents/Info.plist"
cp -R "$HERE/Resources/fa.lproj" "$HERE/Resources/en.lproj" "$HERE/Resources/Fonts" "$APP/Contents/Resources/"
ICONSET="$TMP/AppIcon.iconset"
mkdir -p "$ICONSET"
for size in 16 32 128 256 512; do
  sips -z $size $size "$ROOT/assets/logo.png" --out "$ICONSET/icon_${size}x${size}.png" >/dev/null
  double=$((size * 2))
  [ $double -le 512 ] && sips -z $double $double "$ROOT/assets/logo.png" --out "$ICONSET/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/AppIcon.icns"
plutil -lint "$APP/Contents/Info.plist" >/dev/null

echo "==> Signing ($SIGN_IDENTITY)"
codesign --force --options runtime --timestamp=none --sign "$SIGN_IDENTITY" "$APP/Contents/MacOS/darvazehd"
codesign --force --options runtime --timestamp=none --sign "$SIGN_IDENTITY" "$APP"
codesign --verify --strict --verbose=1 "$APP"

if [ "${DMG:-1}" != 0 ]; then
  echo "==> Disk image"
  STAGE="$TMP/dmg"
  mkdir -p "$STAGE"
  cp -R "$APP" "$STAGE/"
  ln -s /Applications "$STAGE/Applications"
  DMG_PATH="$OUT/Darvazeh-$VERSION.dmg"
  hdiutil create -volname "Darvazeh" -srcfolder "$STAGE" -ov -format UDZO "$DMG_PATH" >/dev/null
  if [ "$SIGN_IDENTITY" != "-" ]; then
    codesign --force --sign "$SIGN_IDENTITY" "$DMG_PATH"
  fi
  if [ -n "${NOTARY_PROFILE:-}" ]; then
    xcrun notarytool submit "$DMG_PATH" --keychain-profile "$NOTARY_PROFILE" --wait
    xcrun stapler staple "$DMG_PATH"
  fi
  echo "    $DMG_PATH"
fi
echo "    $APP"
