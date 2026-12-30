# 测试执行报告

- 时间：2026-12-31 01:50:38
- 分支/提交：main @ be81c7b

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 2s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 1s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 0s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## macOS Web 管理页 / UI 改造验证
- Web 管理页：`GET /` 与 `/admin` 返回内嵌 HTML；`/api/v1/admin/status|config|logs|tasks` 均在 Bearer 鉴权下；配置保存写入 config.json 后延迟重启服务
- SwiftUI 控制台：窗口每次打开按屏幕 visibleFrame 居中；右侧新增服务日志列（最近 500 条，自动滚动、可清空）；服务/队列/任务/媒体事件写入 AppLogStore
- 端口输入使用 `.number.grouping(.never)`，Web 页使用 `String(port)`，显示 `11007` 而非 `11,007`
- 远端 Mac Release 构建成功（LiveHubMac 项目代码无警告）；Swift 测试 18 tests / 7 suites 通过；Web 管理页 JS `node --check` 通过；Go 五层测试 5/5 通过

## 端口号无逗号修正（Vapor 状态卡）
- SwiftUI `Text` 的本地化插值会对整数加千分组分隔符；状态卡 URL 改为 `Text(verbatim:)` + `String(config.port)`，同时修正并发/上限/日志计数等数字 Text 插值
- 端口输入继续使用 `.number.grouping(.never)`；Web 管理页使用 `String(port)`；Release 编译成功，Swift 测试 18 tests / 7 suites 通过
