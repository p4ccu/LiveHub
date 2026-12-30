# 测试执行报告

- 时间：2026-12-30 22:32:13
- 分支/提交：main @ a6b7172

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

## 品牌 Logo 与按需验证
- 品牌资产：`assets/logo.svg`、16–1024 PNG、`favicon.ico`；macOS `Resources/AppIcon.icns` + `Resources/logo.png`
- Go 测试：`./livehub-router` `go test ./...` 通过，包含 `TestBrandAssetsAndLandingPage`（`/logo.svg`、`/logo.png`、`/favicon.ico`、`/favicon.svg`、`/`）
- Docker 镜像：`docker build --build-arg APP_VERSION=1.0.0` 通过（Go embed 品牌资源；Dockerfile 使用内部 `webassets`）
- macOS 构建：`package-app.sh release` 通过；App bundle 含 `AppIcon.icns`、`logo.png`，`CFBundleIconFile=AppIcon`，`codesign --verify --deep --strict` 通过
- Swift 测试：`./scripts/test.sh` → `12 tests in 5 suites passed`
- 远程打包：`./scripts/remote-macos-package.sh --dmg` 退出码 0；生成并拉回 `LiveHubMac-1.0.0.zip`（11M）/ `.dmg`（13M）
- 完整五层回归：`./scripts/run-tests.sh` 通过（5/5）
