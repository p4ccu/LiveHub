# 测试点清单（Test Points）

> 维护方式：新增需求 / 修 Bug 时先补本表，再写用例；用例与测试点编号一一对应。
> 执行入口：`scripts/run-tests.sh`（五层闭环），后端明细 `scripts/test-backend.sh`。

| 编号 | 来源（需求/Bug） | 类型 | 测试点描述 | 预期结果 | 用例位置 | 状态 |
|---|---|---|---|---|---|---|
| TP-001 | REQ-DISPATCH | 正向 | 合法 XHS 分享文本经 Router 分发 | 200，`code=0`，返回 `platform/task_id` | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-002 | REQ-DISPATCH | 正向 | 合法 Douyin 分享文本经 Router 分发 | 200，任务 `platform=douyin` | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-003 | REQ-DISPATCH | 正向 | 请求可覆盖 `album_name` 与 `save_to_photos` | 下游任务使用覆盖值 | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-004 | REQ-XHS | 正向 | 增强版 `items[]` 精确配对 Live Photo | 生成 `live_photo`，图/视频 URL 正确 | `livehub-router/internal/parser/xhs_test.go` | 已覆盖 |
| TP-005 | BUG-COVER | 回归 | XHS `isVideoCover/isRedundantCover` 不再单独入库 | 封面被跳过，仅保留真实媒体 | `livehub-router/internal/parser/xhs_test.go` | 已覆盖 |
| TP-006 | BUG-IMPORT | 回归 | XHS 请求携带 `import=0` | 避免小红书自带 worker 重复入库 | `livehub-router/internal/parser/xhs_test.go` | 已覆盖 |
| TP-007 | REQ-DTK | 正向 | dtk 5.x `success/data/media` 信封 | 解析标题与最高码率非水印视频 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-008 | REQ-DTK | 正向 | dtk `media.images` 图集 | 全部图片按顺序生成 `image` | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-009 | REQ-DTK | 正向 | dtk `include_raw` 中抖音实况 | 生成 `live_photo`，动态视频正确 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-010 | REQ-DTK | 异常 | dtk 202 后轮询任务 | 轮询 `done` 并返回结果 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-011 | REQ-DTK | 异常 | dtk `success=false` 错误信封 | 返回上游错误信息 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-012 | REQ-SEC | 异常 | 无 Token / 错误 Token / 空 Token 配置 | 401，且不进入业务处理 | `livehub-router/internal/middleware/auth_test.go` | 已覆盖 |
| TP-013 | REQ-VALID | 边界 | 空 `raw_text`、无链接、非法 JSON | 400 | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-014 | REQ-VALID | 边界 | 不支持平台 / 上游无媒体 | 400 / 502 | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-015 | REQ-DISPATCH | 异常 | macOS Agent 不可达 | 502，且不误报成功 | `livehub-router/internal/handler/handler_test.go` | 已覆盖 |
| TP-016 | REQ-CONFIG | 正向 | YAML + 环境变量覆盖与默认值 | 环境变量优先，默认值正确 | `livehub-router/internal/config/config_test.go` | 已覆盖 |
| TP-017 | REQ-CONFIG | 异常 | 缺少 Token/Endpoint、非法端口/布尔值/等待窗口 | 启动前校验失败 | `livehub-router/internal/config/config_test.go` | 已覆盖 |
| TP-018 | REQ-SEC | 安全 | 已知 CDN 的 http 链接升级为 https | `xhscdn/douyinpic` 等 URL 使用 https | `livehub-router/internal/parser/http_test.go` | 已覆盖 |
| TP-019 | REQ-CONTRACT | 联动 | Go 任务 JSON 字段与 Swift Codable 契约一致 | `task_id/platform/album_name/items` 等字段完整 | `livehub-router/internal/model/model_test.go` | 已覆盖 |
| TP-020 | REQ-FUNC | 功能 | 公共 HTTP 契约（鉴权/状态码/任务交接） | 200/401/400 与下游任务字段正确 | `livehub-router/internal/handler/functional_test.go` | 已覆盖 |
| TP-021 | REQ-LIVE | 联动 | 真实 XHS/dtk 上游解析（opt-in） | 均返回可下载媒体，URL 为 https | `livehub-router/internal/parser/live_integration_test.go`（`-tags=integration`） | 已手动执行 |
| TP-022 | REQ-ENV | 环境 | `.env` 被 git/docker 忽略，Compose 无 `:latest`，镜像非 root | 校验命令全部通过 | `tests/test-report.md` L1/L5 | 已覆盖 |
| TP-023 | REQ-SWIFT | 安全 | 任务头/文件名/相册名不允许路径穿越或头注入 | 非法值被拒绝或清洗 | `livehub-macos/Tests/LiveHubMacTests/TaskRequestTests.swift` / `FileNamingTests.swift` | 已覆盖 |
| TP-024 | REQ-TZ | 环境 | Alpine 无 tzdata 镜像中 `ENV TZ=Asia/Shanghai` 生效 | 嵌入 `time/tzdata`，编译通过 | `livehub-router/cmd/server/main.go` + 镜像构建 | 已覆盖（编译验证） |
| TP-025 | BUG-XHS-HTTP | 回归 | XHS 旧版 `picUrlArray` 返回 `http://` CDN 链接 | 自动升级为 `https://` | `livehub-router/internal/parser/xhs_test.go` | 已覆盖 |
| TP-026 | BUG-DOUYIN-VIDEO | 回归 | 抖音图集/实况携带 `media.video` / `media.streams` / payload 视频字段 | 只输出图片/实况，不附加多余视频 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-027 | BUG-SHARE-LINK | 边界 | URL 紧贴中文/`【标题】`/Emoji；多 URL 分享文本 | 不吞入非 URL 字符；优先匹配首个被支持的平台链接 | `livehub-router/internal/parser/detect_test.go` / `handler_test.go` | 已覆盖 |
| TP-028 | REQ-CONFIG-TIMEOUT | 边界 | 超时环境变量覆盖；`douyin_wait_seconds > timeout_seconds` | 覆盖生效；校验拒绝非法组合 | `livehub-router/internal/config/config_test.go` | 已覆盖 |
| TP-029 | BUG-DTK-WAIT | 回归 | `wait=0` 显式生效；轮询 `canceled/cancelled/timeout/expired` | 发送 `wait=0`；终态立即失败不空轮询 | `livehub-router/internal/parser/douyin_test.go` | 已覆盖 |
| TP-030 | REQ-SEC | 安全 | Gin 不信任代理头 | `SetTrustedProxies(nil)` 已调用 | `livehub-router/internal/handler/handler.go` | 已覆盖（代码检查） |
| TP-031 | REQ-SWIFT-CONTRACT | 联动 | Swift `TaskRequest` 解码/默认值/校验与 Go JSON 契约一致 | 合法 JSON 解码正确；非法任务/URL/头被拒绝 | `livehub-macos/Tests/LiveHubMacTests/TaskRequestTests.swift` | 已覆盖（macOS `swift test`） |
| TP-032 | REQ-SWIFT-AUTH | 安全 | BearerAuthMiddleware 缺失/错误/正确 Token | 401 / 401 / 200 | `livehub-macos/Tests/LiveHubMacTests/BearerAuthMiddlewareTests.swift` | 已覆盖（macOS `swift test`） |
| TP-033 | REQ-SWIFT-NAMING | 边界 | 文件名清洗与实况成对命名去重 | 非法字符被替换；图片/视频共享同一无冲突 baseName | `livehub-macos/Tests/LiveHubMacTests/FileNamingTests.swift` | 已覆盖（macOS `swift test`） |
| TP-034 | BUG-SWIFT-QUEUE | 回归 | 提交后立即查询不 404；FIFO 并发上限；注册表 500 条硬上限 | 状态立即存在；最大并发=2；淘汰最旧记录 | `livehub-macos/Tests/LiveHubMacTests/TaskQueueTests.swift` | 已覆盖（macOS `swift test`） |
| TP-035 | REQ-SWIFT-ROBUST | 功能 | 优雅关闭、LiveMaker 偶数尺寸/音频参数、Downloader 清理/限额、PhotoSaver 相册标识 | 编译通过，任务链路逻辑正确 | `livehub-macos/Sources/LiveHubMac/**`（需 macOS 编译/真机任务验证） | 已编译验证，待真机任务验证 |
| TP-036 | REQ-SWIFT-CONFIG | 边界 | 图形配置写入 config.json 0600；文件优先于环境变量；非法字段被拒绝 | 权限 0600；配置覆盖正确；非法值报错 | `livehub-macos/Tests/LiveHubMacTests/ConfigurationStoreTests.swift` | 已覆盖（macOS `swift test`） |
| TP-037 | REQ-SWIFT-UI | 功能 | 菜单栏 + SwiftUI 控制台；macOS 26+ Liquid Glass，旧系统 Material 回退 | macOS 真机 `package-app.sh release` 编译通过；控制台可配置并重启服务 | `livehub-macos/Sources/LiveHubMac/UI/*` / `LiveHubMacApp.swift` | 已编译验证，待界面人工验收 |
| TP-038 | REQ-REMOTE-PKG | 功能 | 远程打包脚本读取 gitignored `.vscode/remote-macos.env`，生成 zip/dmg 并拉回 `dist/macos/` | 远端 `dist/`（非隐藏）产物正确；本地拉回成功；主机信息不入库 | `scripts/remote-macos-package.sh` / `.vscode/tasks.json` | 已手动验证 |
| TP-039 | REQ-DOCKER-SPEED | 性能 | BuildKit cache mount + 测试文件排除 + `-buildvcs=false` | 热缓存构建 7s；dry-run 不改 `.env` | `Dockerfile` / `.dockerignore` / `build-and-push.*` | 已手动验证 |
| TP-040 | REQ-BRAND | 功能 | Router 品牌资源 `/logo.svg` `/logo.png` `/favicon.ico` `/favicon.svg` 与 `/` 品牌页 | 200、Content-Type 正确、HTML 引用 Logo | `livehub-router/internal/handler/handler_test.go`（`TestBrandAssetsAndLandingPage`） | 已覆盖 |
| TP-041 | REQ-BRAND | 功能 | macOS AppIcon 与 SwiftUI 控制台品牌 Logo；Docker/Unraid 图标 label | 构建产物含 `AppIcon.icns`/`logo.png`，控制台显示 Logo，Compose icon 指向仓库 Logo | `livehub-macos/Resources/*` / `UI/BrandLogo.swift` / `docker-compose.yml` | 已编译验证 |
| TP-042 | REQ-ALBUM | 功能 | 小红书/抖音平台默认相簿；请求 `album_name` 覆盖 | XHS 用 `xhs_album_name`、抖音用 `douyin_album_name`；为空回退通用名；显式请求最高优先 | `livehub-router/internal/config/config_test.go` / `handler_test.go` | 已覆盖 |
| TP-043 | REQ-FIRST-BOOT | 边界 | 首次启动配置裸 `host:port` / `MACOS_ENDPOINT` 缺路径 | 严格拒绝并给出含 `http://`/`/api/v1/tasks` 示例的清晰错误；Compose/.env.example 提供样例 | `livehub-router/internal/config/config_test.go`（`TestLoadRejectsBareHostURLsWithClearError` / `TestValidateRejectsMacOSEndpointWithoutTaskPath`） | 已覆盖 |
| TP-044 | REQ-ENDPOINT-MERGE | 功能 | `XHS_PATH`/`DOUYIN_PATH` 合并到 `XHS_API`/`DOUYIN_API` | 完整 endpoint URL 含路径；缺路径被拒绝；解析器不重复拼接 | `livehub-router/internal/config/config_test.go` / `parser/douyin_test.go` | 已覆盖 |
| TP-045 | REQ-MACOS-WINDOW | 功能 | macOS 控制台默认打开窗口适配内容且右侧无滚动条 | 窗口尺寸按屏幕可用区域限制；紧凑布局放下默认内容；滚动条隐藏 | `livehub-macos/Sources/LiveHubMac/UI/AppWindowManager.swift` / `ConfigView.swift` | 已编译验证 |
| TP-046 | REQ-REQUEST-LOG | 异常 | 401 鉴权失败与 dispatch 请求日志 | 打印 reason、请求头名称/Body 预览/Token 指纹，不打印明文 Token；非法 JSON 记录原始 Body | `livehub-router/internal/middleware/auth_test.go` / `handler_test.go` | 已覆盖 |
| TP-047 | REQ-AUTHOR-META | 功能 | 上游作者名透传并写入媒体元数据 | XHS/dtK 多种 author 结构提取，XHS 上游缺字段时从分享页兜底提取笔记作者；图片写 IPTC Byline/Keywords/Caption + TIFF Artist；视频写 QuickTime Artist/Comment；macOS 27+ PhotoKit 写入相册关键词与说明 | `livehub-router/internal/parser/*_test.go` / `livehub-macos/Tests/LiveHubMacTests/MediaMetadataWriterTests.swift` | Go 测试通过；Swift 15 tests / 6 suites 通过 |
| TP-048 | REQ-SHORTCUT-TEMPLATE | 安全 | iCloud 快捷指令模板脱敏检查与 README 收录 | 模板不含真实 Token/域名/内网地址；仅含占位示例与手动填写提示 | `README.md`（快捷指令模板链接） | 已检查并收录 |
| TP-049 | REQ-MACOS-ADMIN | 功能 | macOS Web 管理页、原生 UI 居中与右侧日志列、端口无千分位逗号 | `/` 提供管理页，`/api/v1/admin/*` Bearer 鉴权；原生窗口每次打开居中；右侧显示最近 500 条日志；端口显示 `11007` 而非 `11,007` | `WebAdmin.swift` / `Routes.swift` / `ConfigView.swift` / `AppWindowManager.swift` / `AppLogStore.swift` | Swift 编译与 18 tests / 7 suites 通过；JS 语法检查通过 |

## 覆盖维度自检
- [x] 正向路径
- [x] 参数 / 边界（空值、非法 JSON、非法配置、超时）
- [x] 异常 / 鉴权（401/400/502/上游失败/任务失败）
- [x] 前后端联动（Go JSON 契约、macOS 任务模型）
- [x] Bug 复现 / 回归（XHS 封面、`import=0`、dtk 信封、HTTPS 升级）
- [x] 安全 / 权限 / 环境（Token、路径穿越、.env 忽略、Compose 镜像标签）
