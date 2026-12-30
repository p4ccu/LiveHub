# 测试执行报告

- 时间：2026-12-30 23:21:27
- 分支/提交：main @ f7253c5

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 1s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 0s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 1s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## 首次启动 URL 兼容性验证
- 新增 `TestLoadNormalizesBareHostURLs`：裸 `host:port` 自动补 `http://`；`MACOS_ENDPOINT` 缺路径自动补 `/api/v1/tasks`
- 容器实测：使用裸 `XHS_API`/`DOUYIN_API`/`MACOS_ENDPOINT` 启动，日志 `livehub-router listening`，容器内 `/healthz` 返回 `{"status":"ok"}`
- `docker compose config -q` 通过；五层测试通过（5/5）
