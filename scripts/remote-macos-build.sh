#!/usr/bin/env bash
# =====================================================================
# remote-macos-build.sh —— 通过 SSH 把 livehub-macos 同步到 Mac 并编译
#
# 用法:
#   MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> ./scripts/remote-macos-build.sh
#   MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> ./scripts/remote-macos-build.sh --check
#
# 可选环境变量:
#   MACOS_PORT=22                 SSH 端口
#   MACOS_SSH_KEY=~/.ssh/id_ed25519
#   MACOS_REMOTE_DIR=Tools/livehub-macos  （相对于远端 $HOME，末级目录须为 livehub-macos）
#
# 前置：Mac 已开启 系统设置 -> 通用 -> 共享 -> 远程登录，并已配置免密公钥；
# 首次配置公钥可从本机执行：
#   ssh-copy-id -i ~/.ssh/id_ed25519.pub <MAC_USER>@<MAC_IP>
# =====================================================================
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MODE="build"
while [ $# -gt 0 ]; do
    case "$1" in
        --check) MODE="check" ;;
        --sync-only) MODE="sync" ;;
        -h|--help)
            sed -n '2,20p' "$0"
            exit 0
            ;;
        *) echo "[error] 未知参数: $1" >&2; exit 2 ;;
    esac
    shift
done

die() { printf '[error] %s\n' "$*" >&2; exit 1; }
log() { printf '[remote-macos] %s\n' "$*"; }

[ -n "${MACOS_HOST:-}" ] || die "缺少 MACOS_HOST（Mac 的 LAN IP 或 Tailscale IP）"
[ -n "${MACOS_USER:-}" ] || die "缺少 MACOS_USER（Mac 登录用户名；在 Mac 上执行 whoami）"
MACOS_PORT="${MACOS_PORT:-22}"
MACOS_REMOTE_DIR="${MACOS_REMOTE_DIR:-Tools/livehub-macos}"
TARGET="${MACOS_USER}@${MACOS_HOST}"

SSH_OPTS=(-p "$MACOS_PORT" -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15)
if [ -n "${MACOS_SSH_KEY:-}" ]; then
    MACOS_SSH_KEY="${MACOS_SSH_KEY/#\~/$HOME}"
    SSH_OPTS+=(-i "$MACOS_SSH_KEY")
fi

if ! ssh "${SSH_OPTS[@]}" "$TARGET" true 2>/dev/null; then
    cat >&2 <<EOF
[error] 无法 SSH 免密登录 ${TARGET}:${MACOS_PORT}
请在 Mac 上：
  1. 系统设置 -> 通用 -> 共享 -> 打开「远程登录」
     （或终端执行：sudo systemsetup -setremotelogin on）
  2. 确认用户：whoami；确认地址：ipconfig getifaddr en0
  3. 在本机配置公钥：
     ssh-copy-id -i ~/.ssh/id_ed25519.pub ${TARGET}
  4. 验证：ssh -p ${MACOS_PORT} ${TARGET} 'swift --version'
如果 Mac 不在同一局域网，可改用 Tailscale IP（同样只开放 22 端口）。
EOF
    exit 1
fi

if [ "$MODE" = "check" ]; then
    ssh "${SSH_OPTS[@]}" "$TARGET" 'swift --version && xcode-select -p'
    log "SSH 与 Swift 工具链检查通过"
    exit 0
fi

REMOTE_HOME="$(ssh "${SSH_OPTS[@]}" "$TARGET" 'printf %s "$HOME"')"
case "$MACOS_REMOTE_DIR" in
    /*) REMOTE_DIR="$MACOS_REMOTE_DIR" ;;
    *)  REMOTE_DIR="${REMOTE_HOME}/${MACOS_REMOTE_DIR}" ;;
esac
if [ "$(basename "$REMOTE_DIR")" != "livehub-macos" ]; then
    die "MACOS_REMOTE_DIR 末级目录必须是 livehub-macos，当前: $REMOTE_DIR"
fi
REMOTE_PARENT="$(dirname "$REMOTE_DIR")"

log "同步 ${ROOT}/livehub-macos -> ${TARGET}:${REMOTE_DIR}"
(
    cd "$ROOT"
    tar --exclude='livehub-macos/.build' --exclude='livehub-macos/.swiftpm' --exclude='livehub-macos/dist' -czf - livehub-macos
) | ssh "${SSH_OPTS[@]}" "$TARGET" "mkdir -p $(printf '%q' "$REMOTE_PARENT") && tar -xzf - -C $(printf '%q' "$REMOTE_PARENT")"

if [ "$MODE" = "sync" ]; then
    log "源码已同步到 ${TARGET}:${REMOTE_DIR}"
    exit 0
fi

log "在 Mac 上执行 package-app.sh release（Vapor 首次构建需联网拉取依赖）"
ssh "${SSH_OPTS[@]}" "$TARGET" bash -s -- "$REMOTE_DIR" <<'REMOTE'
set -euo pipefail
DIR="$1"
cd "$DIR"
command -v swift >/dev/null || { echo "缺少 Swift 工具链：先在 Mac 执行 xcode-select --install" >&2; exit 1; }
./scripts/package-app.sh release
printf '[remote-macos] 编译完成: %s/.build/LiveHubMac.app\n' "$DIR"
REMOTE

cat <<EOF
[remote-macos] 完成。下一步在 Mac 的图形登录会话中执行（PhotoKit/TCC 权限需要配置 .app）：
  cp -R "${REMOTE_DIR}/.build/LiveHubMac.app" /Applications/
  cd "${REMOTE_DIR}"
  # ../.env 至少包含 MACOS_TOKEN；请用 scp 安全传输后 chmod 600
  ./scripts/render-launchd.sh ../.env
  cp .build/com.livehub.macos.plist ~/Library/LaunchAgents/
  launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist
首次启动需在 Mac 上允许「完整照片访问权限」；然后用
  curl http://${MACOS_HOST}:9090/healthz
验证，并确认 Router 的 LIVEHUB_MACOS_ENDPOINT 指向该地址。
EOF
