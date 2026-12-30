# 测试执行报告

- 时间：2026-12-30 22:09:20
- 分支/提交：main @ 0d27189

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
- 结果：`12 tests in 5 suites passed`
- 覆盖：TaskRequest JSON 契约/校验、BearerAuthMiddleware、FileNaming 清洗与实况成对命名、TaskQueue FIFO/并发/提交竞态、TaskRegistry 500 条上限、ConfigurationStore 文件优先级与 0600 权限
- 说明：`package-app.sh release` 编译成功（含 SwiftUI 控制台/Liquid Glass 条件编译）；LiveMaker/Downloader/PhotoSaver 仍需真机任务验证

## 额外 Go 验证
- `gofmt -l .`：无输出
- `go vet ./...`：通过
- `go test -v ./...`：通过
- `CGO_ENABLED=1 go test -race ./...`：通过

## Docker 增量与 macOS 打包验证
- Docker 热缓存构建 `elapsed=7s`；`dockerfile-check.sh` / `run-hadolint.sh` 通过；`--dry-run` 不改 `.env`
- macOS：`./scripts/test.sh` 12 tests / 5 suites 通过；`package-release.sh release --dmg` 生成 zip + dmg
- 远程打包：`remote-macos-package.sh` 在 Mac 生成 `.build/dist` 产物并成功 scp 拉回本地 `dist/macos/`（主机配置在 gitignored `.vscode/remote-macos.env`）
- VSCode：任务/按钮 JSON 校验通过；新增 `macos-test`、`macos-package`、`macos-package-dmg`、`macos-remote-package`
