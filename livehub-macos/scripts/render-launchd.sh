#!/usr/bin/env bash
#
# Renders a launchd plist with the real MACOS_TOKEN from the router's .env so
# the secret never has to be pasted into a tracked file.
#
# Usage: ./scripts/render-launchd.sh [path-to-.env]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${1:-$ROOT/../.env}"

if [[ ! -f "$ENV_FILE" ]]; then
    echo "missing env file: $ENV_FILE" >&2
    exit 1
fi

set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a

: "${MACOS_TOKEN:?MACOS_TOKEN is required in $ENV_FILE}"

APP_PATH="${LIVEHUB_APP_PATH:-/Applications/LiveHubMac.app}"
SAVE_DIR="${LIVEHUB_SAVE_DIR:-$HOME/Library/Application Support/LiveHub/downloads}"
LOG_DIR="${LIVEHUB_LOG_DIR:-$HOME/Library/Logs/LiveHub}"
OUT_DIR="$ROOT/.build"
OUT="$OUT_DIR/com.livehub.macos.plist"
mkdir -p "$OUT_DIR" "$LOG_DIR"

cat > "$OUT" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.livehub.macos</string>
    <key>ProgramArguments</key>
    <array>
        <string>${APP_PATH}/Contents/MacOS/LiveHubMac</string>
    </array>
    <key>EnvironmentVariables</key>
    <dict>
        <key>LIVEHUB_HOST</key>
        <string>0.0.0.0</string>
        <key>LIVEHUB_PORT</key>
        <string>9090</string>
        <key>LIVEHUB_AUTH_TOKEN</key>
        <string>${MACOS_TOKEN}</string>
        <key>LIVEHUB_SAVE_DIR</key>
        <string>${SAVE_DIR}</string>
        <key>LIVEHUB_MAX_CONCURRENCY</key>
        <string>2</string>
    </dict>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>ProcessType</key>
    <string>Interactive</string>
    <key>StandardOutPath</key>
    <string>${LOG_DIR}/livehub-macos.log</string>
    <key>StandardErrorPath</key>
    <string>${LOG_DIR}/livehub-macos.err.log</string>
</dict>
</plist>
PLIST

plutil -lint "$OUT" >/dev/null
chmod 600 "$OUT"
echo "Rendered $OUT"
echo "Install: cp \"$OUT\" ~/Library/LaunchAgents/ && launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist"
