# 测试执行报告

- 时间：2026-12-30 21:41:50
- 分支/提交：main @ 83aeb30

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 1s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 0s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 1s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 0s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## Swift 单元测试（macOS 真机）
- 环境：macOS arm64 真机（SSH），Swift 6.4.2 Command Line Tools
- 命令：`cd ~/Tools/livehub-macos && ./scripts/test.sh`（内部自动适配 CLT 的 Testing.framework 路径）
- 结果：`10 tests in 4 suites passed`
- 覆盖：TaskRequest JSON 契约/校验、BearerAuthMiddleware、FileNaming 清洗与实况成对命名、TaskQueue FIFO/并发上限/提交竞态、TaskRegistry 500 条硬上限
- 说明：`package-app.sh release` 编译成功；LiveMaker 音频/偶数尺寸、Downloader 限额/临时文件、PhotoSaver 相册标识为代码级修复，仍需真机任务验证

## 额外 Go 验证
- `gofmt -l .`：无输出
- `go vet ./...`：通过
- `go test -v ./...`：通过
- `CGO_ENABLED=1 go test -race ./...`：通过

## Docker 增量与 macOS 打包验证
- Docker 热缓存构建：`docker build --build-arg APP_VERSION=1.0.0 -t livehub-router:speed-test .` 成功，`elapsed=7s`（Go module/build cache mount + 测试文件已从构建上下文排除）
- `dockerfile-check.sh` / `run-hadolint.sh`：通过（MANUAL 项已人工核验）
- `build-and-push.sh --dry-run`：退出码 0，`.env` sha256 前后一致
- macOS：`./scripts/test.sh` 10 tests / 4 suites 通过；`./scripts/package-release.sh release --dmg` 成功生成 `LiveHubMac-1.0.0.zip`（9.0M）和 `.dmg`（10M）
- VSCode：`.vscode/tasks.json`、`.vscode/settings.json` JSON 校验通过，已添加 `macos-test` / `macos-package` / `macos-package-dmg` 任务与按钮
