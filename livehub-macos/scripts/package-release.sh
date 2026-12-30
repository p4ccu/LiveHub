#!/usr/bin/env bash
# =====================================================================
# package-release.sh —— 在 macOS 上构建 LiveHubMac.app 并生成发布包
#
# 用法:
#   ./scripts/package-release.sh [release|debug] [--dmg]
#
# 产物:
#   .build/LiveHubMac.app
#   .build/dist/LiveHubMac-<版本>.zip
#   .build/dist/LiveHubMac-<版本>.dmg   （加 --dmg 时）
#
# 说明: 当前使用 ad-hoc 签名，仅适合本机/内部分发；公开分发需 Developer ID
# 签名并 notarize（证书和 Apple ID 凭据不要提交到仓库）。
# =====================================================================
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIGURATION="release"
MAKE_DMG=0

for arg in "$@"; do
    case "$arg" in
        release|debug) CONFIGURATION="$arg" ;;
        --dmg) MAKE_DMG=1 ;;
        -h|--help)
            sed -n '2,16p' "$0"
            exit 0
            ;;
        *)
            echo "[error] 未知参数: $arg" >&2
            exit 2
            ;;
    esac
done

command -v ditto >/dev/null 2>&1 || {
    echo "[error] 需要 macOS 的 ditto 命令（请在 Mac 上运行）" >&2
    exit 1
}

cd "$ROOT"
./scripts/package-app.sh "$CONFIGURATION"

APP_DIR="$ROOT/.build/LiveHubMac.app"
[ -d "$APP_DIR" ] || {
    echo "[error] 未找到 $APP_DIR" >&2
    exit 1
}

INFO_PLIST="$APP_DIR/Contents/Info.plist"
VERSION="${APP_VERSION:-}"
if [ -z "$VERSION" ] && command -v /usr/libexec/PlistBuddy >/dev/null 2>&1; then
    VERSION="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$INFO_PLIST" 2>/dev/null || true)"
fi
VERSION="${VERSION:-1.0.0}"
SAFE_VERSION="$(printf '%s' "$VERSION" | tr -c 'A-Za-z0-9._-' '_')"

OUT_DIR="$ROOT/.build/dist"
mkdir -p "$OUT_DIR"

ZIP="$OUT_DIR/LiveHubMac-${SAFE_VERSION}.zip"
rm -f "$ZIP"
ditto -c -k --sequesterRsrc --keepParent "$APP_DIR" "$ZIP"
echo "Packaged ZIP: $ZIP"

if [ "$MAKE_DMG" -eq 1 ]; then
    command -v hdiutil >/dev/null 2>&1 || {
        echo "[error] 需要 macOS 的 hdiutil 命令" >&2
        exit 1
    }
    DMG="$OUT_DIR/LiveHubMac-${SAFE_VERSION}.dmg"
    rm -f "$DMG"
    STAGE_DIR="$(mktemp -d "${TMPDIR:-/tmp}/livehub-dmg.XXXXXX")"
    cleanup_dmg() { rm -rf "$STAGE_DIR"; }
    trap cleanup_dmg EXIT
    ditto "$APP_DIR" "$STAGE_DIR/LiveHubMac.app"
    ln -s /Applications "$STAGE_DIR/Applications"
    hdiutil create \
        -volname "LiveHubMac ${SAFE_VERSION}" \
        -srcfolder "$STAGE_DIR" \
        -ov -format UDZO "$DMG" >/dev/null
    cleanup_dmg
    trap - EXIT
    echo "Packaged DMG: $DMG"
fi

echo "Note: locally built .app is ad-hoc signed. For public distribution use Developer ID signing and notarization."
