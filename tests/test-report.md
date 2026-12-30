# 测试执行报告

- 时间：2026-12-30 23:29:54
- 分支/提交：main @ 4535e1b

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

## API 地址与路径变量合并验证
- `LIVEHUB_XHS_PATH` 合并入 `LIVEHUB_XHS_API`（完整 endpoint，如 `http://<NAS_IP>:7776/getXhsPicUrl`）
- `LIVEHUB_DOUYIN_PATH` 合并入 `LIVEHUB_DOUYIN_API`（完整 endpoint，如 `http://<NAS_IP>:10088/api/v1/douyin/video`）
- `config.Validate()` 要求两个上游 URL 必须包含端点路径；`NewDouyin` 不再重复拼接或覆盖完整 URL 的路径
- Compose / `.env.example` / `config.example.yaml` / README / `scripts/run-router-local.sh` 已移除 `*_PATH` 变量并给出完整地址样例
- `go vet ./...` / `go test ./...` / `go test -race ./...` / `docker compose config -q` / 五层测试（5/5）均通过
