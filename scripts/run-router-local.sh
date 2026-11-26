#!/usr/bin/env bash
#
# Runs livehub-router locally using the same .env file Docker Compose uses.
# Maps the compose variable names (ROUTER_TOKEN, XHS_API, ...) to the
# LIVEHUB_* variables read by the Go service.
#
# Usage: ./scripts/run-router-local.sh [-config path]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ ! -f .env ]]; then
    echo "missing $ROOT/.env; copy .env.example and fill in the secrets" >&2
    exit 1
fi

set -a
# shellcheck disable=SC1091
. ./.env
set +a

export LIVEHUB_AUTH_TOKEN="${ROUTER_TOKEN:?ROUTER_TOKEN is required}"
export LIVEHUB_MACOS_TOKEN="${MACOS_TOKEN:?MACOS_TOKEN is required}"
export LIVEHUB_XHS_API="${XHS_API:?XHS_API is required}"
export LIVEHUB_XHS_PATH="${XHS_PATH:-/getXhsPicUrl}"
export LIVEHUB_XHS_COOKIE="${XHS_COOKIE:-}"
export LIVEHUB_DOUYIN_API="${DOUYIN_API:?DOUYIN_API is required}"
export LIVEHUB_DOUYIN_PATH="${DOUYIN_PATH:-/api/v1/douyin/video}"
export LIVEHUB_DOUYIN_API_KEY="${DOUYIN_API_KEY:?DOUYIN_API_KEY is required}"
export LIVEHUB_DOUYIN_WAIT="${DOUYIN_WAIT:-15}"
export LIVEHUB_DOUYIN_INCLUDE_RAW="${DOUYIN_INCLUDE_RAW:-true}"
export LIVEHUB_DOUYIN_MINIMAL="${DOUYIN_MINIMAL:-false}"
export LIVEHUB_MACOS_ENDPOINT="${MACOS_ENDPOINT:?MACOS_ENDPOINT is required}"
export LIVEHUB_ALBUM_NAME="${ALBUM_NAME:-LiveHub}"
export LIVEHUB_SAVE_TO_PHOTOS="${SAVE_TO_PHOTOS:-true}"
export LIVEHUB_PORT="${LIVEHUB_PORT:-${ROUTER_PORT:-8080}}"

cd "$ROOT/livehub-router"
exec go run ./cmd/server "$@"
