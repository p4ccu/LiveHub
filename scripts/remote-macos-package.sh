#!/usr/bin/env bash
# =====================================================================
# remote-macos-package.sh —— 同步源码到 Mac，构建 .app 并打包 zip/dmg
#
# 主机信息放在 gitignore 的本地文件 .vscode/remote-macos.env 中，
# 不写入仓库。示例见 .vscode/remote-macos.env.example。
#
# 用法:
#   ./scripts/remote-macos-package.sh [--dmg] [--no-fetch]
# 默认构建 zip + dmg，并把 .build/dist 产物拉回本地 dist/macos/。
# =====================================================================
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${LIVEHUB_REMOTE_ENV:-$ROOT/.vscode/remote-macos.env}"
if [ -f "$ENV_FILE" ]; then
    set -a
    # shellcheck disable=SC1090
    . "$ENV_FILE"
    set +a
fi

PACKAGE_ARGS=(release --dmg)
FETCH=1
while [ $# -gt 0 ]; do
    case "$1" in
        --dmg) PACKAGE_ARGS=(release --dmg) ;;
        --zip-only) PACKAGE_ARGS=(release) ;;
        --no-fetch) FETCH=0 ;;
        -h|--help)
            sed -n '2,15p' "$0"
            exit 0
            ;;
        *) echo "[error] 未知参数: $1" >&2; exit 2 ;;
    esac
    shift
done

[ -n "${MACOS_HOST:-}" ] || {
    echo "[error] 缺少 MACOS_HOST；请配置 $ENV_FILE（参考 .vscode/remote-macos.env.example）" >&2
    exit 1
}
[ -n "${MACOS_USER:-}" ] || {
    echo "[error] 缺少 MACOS_USER；请配置 $ENV_FILE（参考 .vscode/remote-macos.env.example）" >&2
    exit 1
}

MACOS_PORT="${MACOS_PORT:-22}"
MACOS_REMOTE_DIR="${MACOS_REMOTE_DIR:-Tools/livehub-macos}"
TARGET="${MACOS_USER}@${MACOS_HOST}"
SSH_OPTS=(-p "$MACOS_PORT" -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15)
SCP_OPTS=(-P "$MACOS_PORT" -o BatchMode=yes -o ConnectTimeout=10)
if [ -n "${MACOS_SSH_KEY:-}" ]; then
    MACOS_SSH_KEY="${MACOS_SSH_KEY/#\~/$HOME}"
    SSH_OPTS+=(-i "$MACOS_SSH_KEY")
    SCP_OPTS+=(-i "$MACOS_SSH_KEY")
fi

log() { printf '[remote-package] %s\n' "$*"; }

log "同步源码到 ${TARGET}:${MACOS_REMOTE_DIR}"
MACOS_HOST="$MACOS_HOST" \
MACOS_USER="$MACOS_USER" \
MACOS_PORT="$MACOS_PORT" \
MACOS_REMOTE_DIR="$MACOS_REMOTE_DIR" \
MACOS_SSH_KEY="${MACOS_SSH_KEY:-}" \
    "$ROOT/scripts/remote-macos-build.sh" --sync-only

log "在 Mac 上执行 package-release.sh ${PACKAGE_ARGS[*]}"
ssh "${SSH_OPTS[@]}" "$TARGET" bash -s -- "$MACOS_REMOTE_DIR" "${PACKAGE_ARGS[@]}" <<'REMOTE'
set -euo pipefail
DIR="$1"
shift
case "$DIR" in
    /*) ;;
    *) DIR="$HOME/$DIR" ;;
esac
cd "$DIR"
./scripts/package-release.sh "$@"
printf '[remote-package] 远端产物目录: %s/.build/dist\n' "$DIR"
REMOTE

REMOTE_DIST="$MACOS_REMOTE_DIR/.build/dist"
if [ "$FETCH" -eq 1 ]; then
    FETCH_DIR="${LIVEHUB_REMOTE_DIST:-$ROOT/dist/macos}"
    mkdir -p "$FETCH_DIR"
    log "拉取产物到 ${FETCH_DIR}"
    scp "${SCP_OPTS[@]}" "$TARGET:$REMOTE_DIST/LiveHubMac-*" "$FETCH_DIR/"
    log "本地产物:"
    ls -lh "$FETCH_DIR"
fi

log "完成。远端目录：~/$MACOS_REMOTE_DIR/.build/dist"
