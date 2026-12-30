# 测试执行报告

- 时间：2026-12-31 00:07:13
- 分支/提交：main @ 81d58d3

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

## 401 与请求详情日志验证
- 鉴权失败日志包含 reason、client_ip、请求路径、Content-Type/UA/Origin/Referer、Header 名称列表、Body 预览、Authorization 方案与 Token 长度/SHA-256 指纹前缀；不打印明文 Token
- dispatch 日志记录收到的原始 Body（最多 2048 字节）、解析后的 raw_text / album_name / save_to_photos、解析出的平台与链接、媒体数量及分发结果
- 新增 `TestAuthLogsSanitizedFailureDetailsWithoutRawTokens`、`TestAuthLogsMissingHeaderAndRawTokenRedaction`、`TestDispatchLogsRequestDetailsForInvalidJSON`
- `go vet ./...` / `go test ./...` / `./scripts/run-tests.sh` 五层 5/5 均通过
- 运行时验证：`docker compose up -d --build` 重建后，容器内无 Authorization 的 `POST /api/v1/dispatch` 返回 401，日志输出 `unauthorized request reason=missing_authorization_header` 及 `body`/`header_names`/token 指纹等字段。
