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
| TP-023 | REQ-SWIFT | 安全 | 任务头/文件名/相册名不允许路径穿越或头注入 | 非法值被拒绝或清洗 | `livehub-macos/Sources/LiveHubMac/Models/TaskModels.swift` / `Utilities/FileNaming.swift`（需 macOS 编译验证） | 待 macOS 验证 |

## 覆盖维度自检
- [x] 正向路径
- [x] 参数 / 边界（空值、非法 JSON、非法配置、超时）
- [x] 异常 / 鉴权（401/400/502/上游失败/任务失败）
- [x] 前后端联动（Go JSON 契约、macOS 任务模型）
- [x] Bug 复现 / 回归（XHS 封面、`import=0`、dtk 信封、HTTPS 升级）
- [x] 安全 / 权限 / 环境（Token、路径穿越、.env 忽略、Compose 镜像标签）
