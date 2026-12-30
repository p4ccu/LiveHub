#!/usr/bin/env bash
#
# Builds .build/LiveHubMac.app with the Info.plist required by PhotoKit (TCC
# needs NSPhotoLibrary*UsageDescription; a bare SwiftPM binary has none).
#
# Usage: ./scripts/package-app.sh [release|debug]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIGURATION="${1:-release}"

cd "$ROOT"

swift build -c "$CONFIGURATION"
BIN_DIR="$(swift build -c "$CONFIGURATION" --show-bin-path)"

APP_DIR="$ROOT/.build/LiveHubMac.app"
rm -rf "$APP_DIR"
mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Resources"

cp "$BIN_DIR/LiveHubMac" "$APP_DIR/Contents/MacOS/LiveHubMac"
cp "$ROOT/Resources/Info.plist" "$APP_DIR/Contents/Info.plist"
cp "$ROOT/Resources/AppIcon.icns" "$APP_DIR/Contents/Resources/AppIcon.icns"
cp "$ROOT/Resources/logo.png" "$APP_DIR/Contents/Resources/logo.png"
chmod +x "$APP_DIR/Contents/MacOS/LiveHubMac"

# Ad-hoc signature keeps TCC happy on locally built apps.
codesign --force --deep --sign - "$APP_DIR" >/dev/null 2>&1 || true

echo "Built $APP_DIR"
echo "Current user install (no admin): mkdir -p \"$HOME/Applications\" && cp -R \"$APP_DIR\" \"$HOME/Applications/\""
echo "System-wide install: sudo cp -R \"$APP_DIR\" /Applications/"
