# 测试执行报告

- 时间：2026-12-30 21:13:29
- 分支/提交：main @ 1c48af6

| 层 | 命令 | 结果 | 耗时 | 备注 |
|---|---|---|---|---|
| L1 静态与类型 | `bash -n / JSON / compose config / dockerfile-check / hadolint / 前端 --static` | 通过 | 1s |  |
| L2 单元 | `test-backend.sh --unit / test-frontend.sh --unit` | 通过 | 1s |  |
| L3 功能 | `test-backend.sh --functional / test-frontend.sh --functional` | 通过 | 1s |  |
| L4 回归 | `test-backend.sh --regression / test-frontend.sh --regression` | 通过 | 0s |  |
| L5 环境与联动 | `compose config -q / git check-ignore .env / .dockerignore` | 通过 | 0s |  |

## 汇总
- 通过：5 ｜ 失败：0 ｜ 跳过：0
- 结论：全绿（退出码 0）

## 剩余风险
- 无（五层均实际执行）

## Swift 单元测试（macOS 真机）
- 环境：macOS arm64 真机（SSH），Swift 6.4.2 Command Line Tools
- 命令：`cd ~/Tools/livehub-macos && swift test -Xswiftc -F -Xswiftc "$FRAMEWORKS" -Xlinker -F -Xlinker "$FRAMEWORKS"`（`FRAMEWORKS=/Library/Developer/CommandLineTools/Library/Developer/Frameworks`，CLT 无 XCTest 时测试使用 Swift Testing）
- 结果：`10 tests in 4 suites passed`
- 覆盖：TaskRequest JSON 契约/校验、BearerAuthMiddleware、FileNaming 清洗与实况成对命名、TaskQueue FIFO/并发上限/提交竞态、TaskRegistry 500 条硬上限
- 说明：`package-app.sh release` 编译成功；LiveMaker 音频/偶数尺寸、Downloader 限额/临时文件、PhotoSaver 相册标识为代码级修复，仍需真机任务验证

## 额外 Go 验证
- `gofmt -l .`：无输出
- `go vet ./...`：通过
- `go test -v ./...`：通过
- `CGO_ENABLED=1 go test -race ./...`：通过
