# 测试执行报告

- 时间：2026-12-30 23:25:45
- 分支/提交：main @ a881a5c

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 2s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 0s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 0s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 1s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## 首次启动 URL 严格校验验证
- 已移除自动补全逻辑：不再自动补 `http://`，也不再自动补 `/api/v1/tasks`
- 新增 `TestLoadRejectsBareHostURLsWithClearError`：裸 `host:port` 返回含 `http://` 示例的清晰错误
- 新增 `TestValidateRejectsMacOSEndpointWithoutTaskPath`：缺失 `/api/v1/tasks` 路径被拒绝
- `docker-compose.yml` / `.env.example` / `README.md` 已加入完整 URL 样例与说明
- `go vet ./...` / `go test ./...` / `docker compose config -q` / 五层测试（5/5）均通过
