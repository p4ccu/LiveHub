# 测试执行报告

- 时间：2026-12-30 22:45:53
- 分支/提交：main @ 1053c53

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

## Logo 简化验证
- Logo 已改为纯色扁平样式：`#0A84FF` 圆角方底 + 单个白色圆角播放三角，无渐变/阴影/光晕
- 资源已同步：`assets/*`、`internal/webassets/assets/*`、`Resources/AppIcon.icns`（92K）、`Resources/logo.png`
- Go 测试 `go test ./...` 通过；`docker compose config -q` 通过
- 远程打包：`remote-macos-package.sh --dmg` 通过，最新 `dist/macos/LiveHubMac-1.0.0.zip`（9.2M）/ `.dmg`（11M）
- 完整五层回归通过（5/5）
