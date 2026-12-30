# 测试执行报告

- 时间：2026-12-30 22:43:59
- 分支/提交：main @ 256d9bd

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 1s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 1s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 0s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## 平台相簿默认值验证
- Go：`gofmt` / `go vet` / `go test ./...` 通过；新增 `TestPlatformAlbumDefaults` 与 `TestDispatchUsesPlatformSpecificAlbumDefaults`
- Compose：`docker compose config -q` 通过；解析结果
  - `LIVEHUB_ALBUM_NAME=LiveHub`
  - `LIVEHUB_XHS_ALBUM_NAME=LiveHub 小红书`
  - `LIVEHUB_DOUYIN_ALBUM_NAME=LiveHub 抖音`
- 优先级验证：请求 `album_name` > 平台专属默认 > 通用 `LIVEHUB_ALBUM_NAME`
- Router 为无状态服务、无 host volume；`PUID/PGID` 未启用（Dockerfile 固定 `USER 10001:10001`）
