# 测试执行报告

- 时间：2026-12-31 00:46:59
- 分支/提交：main @ f5de464

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 1s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 1s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 1s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## 作者元数据功能验证
- Go：`TestXHSAuthorAliases`、`TestDouyinNormalizedAuthorObject`、`TestDispatchSuccessUsesDefaults`、`TestTaskRequestJSONContract` 覆盖作者字段提取与透传；`./scripts/run-tests.sh` 五层 5/5 通过
- Swift：`MediaMetadataWriterTests` 覆盖图片属性与写入后 IPTC By-line 读回；远端 Mac 执行 `swift test` 通过（15 tests / 6 suites）；`remote-macos-build.sh` 曾成功完成 Release 编译
- 写入规则：图片设置 IPTC By-line（同时设置 TIFF Artist，部分 ImageIO 容器合并为 By-line）；视频写 QuickTime Artist；Live Photo 静帧与动态视频都写入；相册与本地保存路径一致

## 快捷指令模板脱敏检查
- 下载并解析 iCloud 模板（Livehub 媒体下载）内容：无真实 Token、Cookie、API Key、域名或内网地址；仅包含「请填写Livehub接口地址 / 服务通信密钥」提示与注释中的示例占位地址
- 模板未包含真实密钥；已在 README「第三步：配置 iOS 快捷指令」加入链接和导入后替换说明

## macOS 编译警告清理
- 将 LiveMaker 的 `tracks(withMediaType:)` / `asset.duration` / `track.naturalSize` / `preferredTransform` / `asset.metadata` 迁移到 macOS 13 async `loadTracks(...)` 与 `load(...)` API
- 使用 Sendable box 包装 `AVAssetExportSession`，消除 Swift 并发捕获警告
- 远端 Mac Release 构建：LiveMaker 0 warning；Swift 测试 15 tests / 6 suites 通过
- 剩余提示仅为 Command Line Tools 链接路径与 Testing.framework 版本环境提示，以及打包时 Apple 的 hdiutil 弃用提示，不属于项目代码警告

## macOS 发布产物目录调整
- `package-release.sh` 输出目录由 `.build/dist` 改为项目根目录 `dist/`（非隐藏目录）
- `remote-macos-package.sh` 拉取远端 `dist/LiveHubMac-*`；`remote-macos-build.sh` 同步时排除 `livehub-macos/dist`
- 远端验证 `./scripts/remote-macos-package.sh --zip-only --no-fetch` 成功：产物位于 `~/Tools/livehub-macos/dist/LiveHubMac-1.0.0.zip`
- `.gitignore` 的 `dist/` 规则已覆盖 `livehub-macos/dist/`，不会入库；旧远端 `.build/dist` 未删除
