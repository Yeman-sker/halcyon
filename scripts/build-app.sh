#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APP_DIR="$ROOT/build/Halcyon.app"
BIN_PATH="$APP_DIR/Contents/MacOS/Halcyon"
RES_DIR="$APP_DIR/Contents/Resources"
ICON_PNG="$ROOT/resources/icon.png"

mkdir -p "$APP_DIR/Contents/MacOS" "$RES_DIR"

echo "Building Halcyon (CGO_ENABLED=0)..."
(
  cd "$ROOT"
  CGO_ENABLED=0 go build -trimpath -tags mygo_noinspector \
    -ldflags "-s -w -X github.com/egoist/mygo.production=1" \
    -o "$BIN_PATH" .
)

# Convert resources/icon.png into macOS .icns if available.
if [[ -f "$ICON_PNG" ]] && command -v iconutil >/dev/null 2>&1 && command -v sips >/dev/null 2>&1; then
  ICONSET="$(mktemp -d)/Halcyon.iconset"
  mkdir -p "$ICONSET"
  for sz in 16 32 128 256 512; do
    sips -z "$sz" "$sz" "$ICON_PNG" --out "$ICONSET/icon_${sz}x${sz}.png" >/dev/null
    sz2=$((sz * 2))
    sips -z "$sz2" "$sz2" "$ICON_PNG" --out "$ICONSET/icon_${sz}x${sz}@2x.png" >/dev/null
  done
  iconutil -c icns "$ICONSET" -o "$RES_DIR/Halcyon.icns"
  rm -rf "$(dirname "$ICONSET")"
fi

cat > "$APP_DIR/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleExecutable</key>
  <string>Halcyon</string>
  <key>CFBundleIconFile</key>
  <string>Halcyon</string>
  <key>CFBundleIdentifier</key>
  <string>com.halcyon.journal</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Halcyon</string>
  <key>CFBundleDisplayName</key>
  <string>Halcyon</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>0.1.0</string>
  <key>CFBundleVersion</key>
  <string>1</string>
  <key>LSMinimumSystemVersion</key>
  <string>13.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSSupportsAutomaticGraphicsSwitching</key>
  <true/>
</dict>
</plist>
PLIST

if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "$APP_DIR" >/dev/null 2>&1 || true
fi

echo "Built bundle: $APP_DIR"
