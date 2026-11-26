# LiveHub（实况中枢）

> 面向 iOS 快捷指令的跨平台无水印媒体路由与 macOS 实况照片（Live Photo）合成中枢。

**LiveHub** 是一套基于 **Go + Swift** 构建的苹果生态媒体自动化方案。通过 iOS 快捷指令一键触发，路由网关自动识别小红书、抖音等平台链接，调用上游解析服务获取最高画质无水印 CDN 直链，再通过安全令牌（Token）推送至 macOS 本地服务完成统一下载、原生 Apple Live Photo 合成与相册入库。

---

## 🏗️ 系统架构 (Architecture)

```text
[iOS 快捷指令 (Shortcuts)]
       │  POST https://<DOMAIN>/livehub/api/v1/dispatch
       │  Header: Authorization: Bearer <ROUTER_TOKEN>
       ▼
┌───────────────────────────────┐
│ Nginx (<DOMAIN>)              │
│ /livehub/ -> :8080            │
└───────────────┬───────────────┘
                ▼
┌──────────────────────────────────────────────────────────┐
│                livehub-router (Go / Gin)                 │
│  1. 校验 Token 与提取分享文本中的 URL                       │
│  2. 平台路由识别 (Xiaohongshu / Douyin)                    │
│  3. 请求对应上游解析 API -> 清洗并提取最高画质无水印直链      │
└──────────────┬───────────────────────────┬───────────────┘
               │                           │
     ┌─────────▼─────────┐       ┌─────────▼─────────┐
     │ xhs_pic_download  │       │ dtk 5.x (抖音)     │
     │ <NAS_IP>:7776│       │ <NAS_IP>:10088│
     └─────────┬─────────┘       └─────────┬─────────┘
               └─────────────┬─────────────┘
                             │ 组装标准化任务 Payload
                             │ POST /api/v1/tasks (Header: Authorization: Bearer <MAC_TOKEN>)
                             ▼
┌──────────────────────────────────────────────────────────┐
│               livehub-macos (Swift / Vapor)              │
│  1. 校验 Token，接收下载与合成任务队列                      │
│  2. 下载图片/视频至本地临时目录（支持自定义 Headers/Referer）│
│  3. 调用 AVFoundation + ImageIO 写入配对 ContentIdentifier│
│  4. 调用 PhotoKit (PHAssetCreationRequest) 合成并入库相册  │
└──────────────────────────────────────────────────────────┘

```

---

## ✨ 核心特性

* **双端解耦，原生体验**：Go 负责轻量级高并发路由与解析适配；Swift 原生调用 macOS `PhotoKit` 与 `AVFoundation`，实现无损实况合成并自动同步 iCloud 照片。
* **全链路 Token 认证**：iOS 快捷指令到 Router、Router 到 macOS 端均强制启用 `Bearer Token` 鉴权，公网暴露（如通过 Tailscale / FRP / Cloudflare Tunnel）同样安全。
* **标准化上游适配**：内置适配 `nfe-w/xhs_pic_download`（小红书）与 `Evil0ctal/Douyin_TikTok_Download_API`（抖音），易于扩展其他平台。
* **多形态媒体支持**：自动区分单图、图集、纯视频以及 **Live Photo（静图 + 实况视频配对）**。

---

## 📁 目录结构 (Monorepo)

> 本目录结构同时作为 AI 辅助开发（Cursor / Cline 等）的代码生成规范。

```text
LiveHub/
├── livehub-router/              # Go 路由分发服务
│   ├── cmd/server/main.go       # 服务入口（优雅退出 / 健康检查）
│   ├── internal/
│   │   ├── config/              # 环境变量与 YAML 配置加载
│   │   ├── middleware/          # Bearer Token 鉴权中间件
│   │   ├── model/               # Go/Swift 共享的 JSON 任务契约
│   │   ├── parser/              # 上游解析适配器
│   │   │   ├── interface.go     # 统一 Parser 接口定义
│   │   │   ├── detect.go        # 分享文本 URL 提取与平台识别
│   │   │   ├── xhs.go           # 适配 nfe-w/xhs_pic_download
│   │   │   └── douyin.go        # 适配 Evil0ctal/Douyin_TikTok_Download_API
│   │   ├── dispatcher/          # 向 livehub-macos 推送任务的 HTTP 客户端
│   │   └── handler/             # HTTP 路由处理
│   ├── config.example.yaml      # 配置文件模板
│   ├── Dockerfile
│   ├── go.mod
│   └── (各 package 的 *_test.go)
├── livehub-macos/               # Swift macOS 下载与合成服务
│   ├── Package.swift            # SwiftPM 依赖配置 (Vapor 4)
│   ├── Sources/LiveHubMac/
│   │   ├── main.swift           # 服务启动入口
│   │   ├── AppConfig.swift      # LIVEHUB_* 环境变量
│   │   ├── Middleware/          # Bearer Token 鉴权中间件
│   │   ├── Models/              # Codable 请求/响应模型（与 Go 端严格对齐）
│   │   ├── Services/
│   │   │   ├── Downloader.swift # URLSession 下载器（透传 Headers）
│   │   │   ├── LiveMaker.swift  # 注入 ContentIdentifier 并封装 Live Photo
│   │   │   ├── PhotoSaver.swift # PhotoKit 写入系统「照片」App
│   │   │   ├── TaskProcessor.swift # 按任务逐项下载/合成/入库
│   │   │   ├── TaskQueue.swift  # 并发受控的任务队列
│   │   │   └── TaskRegistry.swift # 内存任务状态（GET /api/v1/tasks/:id）
│   │   ├── Utilities/           # 文件名清洗与去重
│   │   └── Routes.swift         # API 路由注册
│   ├── Resources/Info.plist     # PhotoKit 权限描述（打包 .app 时使用）
│   ├── scripts/package-app.sh   # 生成可获照片权限的 LiveHubMac.app
│   ├── scripts/render-launchd.sh # 从 .env 渲染带真实 Token 的 launchd plist
│   └── launchd/
│       └── com.livehub.macos.plist  # macOS 开机自启守护进程配置
├── docker-compose.yml           # 仅编排 Router，复用已部署的上游服务
├── nginx.yaml                   # <DOMAIN> 现有 Nginx 部署参考（已加入 /livehub/）
├── nginx-livehub.conf           # 可直接 include 的 LiveHub 反代片段
├── .env.example                 # Compose 环境变量模板（真实密钥写入 .env）
├── scripts/run-router-local.sh  # 用 .env 在宿主机直接跑 Router
├── Makefile                     # 常用构建/测试命令
└── README.md

```

---

## 🔌 核心接口与数据契约 (API Contracts)

> **AI 编码规范**：Go 端的 `struct` 与 Swift 端的 `Codable` 模型必须严格遵循以下 JSON 结构。

### 1. 鉴权规范 (Authentication)

`/api/v1/*` 接口均需在 HTTP Header 中携带 Token（`/healthz` 公开用于健康检查）：

```http
Authorization: Bearer <YOUR_SECRET_TOKEN>

```

鉴权失败统一返回 `HTTP 401 Unauthorized`。

### 2. iOS 快捷指令 -> Go Router

* **Endpoint**: `POST /api/v1/dispatch`
* **Request Body**:

```json
{
  "raw_text": "89 复制打开小红书，看看【xxx】的作品 https://xhslink.com/xxxxx",
  "album_name": "LiveHub",
  "save_to_photos": true
}

```

> `save_to_photos` 为可选字段；缺省时使用 Router 配置中的 `defaults.save_to_photos`。

* **Response Body (`200 OK`)**:

```json
{
  "code": 0,
  "message": "任务已分发至 macOS",
  "platform": "xiaohongshu",
  "task_id": "lh_20261126_9f8a7b"
}

```

### 3. Go Router -> macOS Swift Service

* **Endpoint**: `POST /api/v1/tasks`
* **Request Body**:

```json
{
  "task_id": "lh_20261126_9f8a7b",
  "platform": "xiaohongshu",
  "title": "作品标题",
  "album_name": "LiveHub",
  "save_to_photos": true,
  "headers": {
    "User-Agent": "Mozilla/5.0 ...",
    "Referer": "https://www.xiaohongshu.com/"
  },
  "items": [
    {
      "type": "live_photo",
      "image_url": "https://cdn.example.com/highest_quality.jpg",
      "video_url": "https://cdn.example.com/live_motion.mp4"
    },
    {
      "type": "image",
      "image_url": "https://cdn.example.com/static_pic.jpg"
    },
    {
      "type": "video",
      "video_url": "https://cdn.example.com/pure_video.mp4"
    }
  ]
}

```

* **字段说明**：
* `type`: 枚举值，仅允许 `"live_photo"` | `"image"` | `"video"`。
* `headers`: 可选。部分 CDN 防盗链需要特定的 `Referer` 或 `User-Agent`，macOS 下载器需透传此字典。
* `save_to_photos`: 为 `true` 时通过 PhotoKit 写入系统相册；为 `false` 时仅保存至本地配置目录。

### 4. 运维接口

* **Router 健康检查**：`GET /healthz`（无需鉴权，返回 `{"status":"ok"}`）
* **macOS 任务状态**：`GET /api/v1/tasks/:task_id`（Bearer 鉴权，返回 `queued` / `running` / `succeeded` / `failed`）
* **macOS 健康检查**：`GET /healthz`（无需鉴权）

---

## 🚀 快速部署与复原指南

### 前置依赖（已有部署直接复用）

本项目 **不重复部署上游解析服务**，直接复用 `<DOMAIN>` 主机上已在运行的两个服务：

| 服务 | 内网地址 | 公网入口 | 说明 |
| --- | --- | --- | --- |
| 小红书解析 | `http://<NAS_IP>:7776` | `https://<DOMAIN>/getXhsPicUrl` | `xhs_pic_download` 增强版，返回 `items[]`（含精确 Live Photo 配对） |
| 抖音解析 dtk 5.x | `http://<NAS_IP>:10088` | `https://<DOMAIN>/api` | 需要 `dtk_...` API Key；Router 调用 `/api/v1/douyin/video` |
| macOS 合成端 | `http://<Mac mini IP>:9090` | 不对外暴露 | `livehub-macos`，由 Router 用 Bearer Token 调用 |

- 小红书适配器优先读取增强版返回的 `items[]`，并传 `import=0`，避免与小红书服务自带的 Live Photo worker 重复入库；只有旧版服务才回退到 `picUrlArray` 顺序配对。
- 抖音适配器兼容 dtk 5.x 与经典 v4：默认走 dtk 5.x（`success/data/error/meta` 信封 + `media` 字段 + `X-API-Key`），若任务超过 `wait` 窗口则自动轮询 `GET /api/v1/tasks/{id}`；`include_raw=true` 用于获取抖音实况视频地址。
- **密钥安全**：真实 dtk Key 只写入被 `.gitignore` 忽略的 `.env`，`.env.example` / `config.example.yaml` 仅保留占位符。

### 第一步：部署 `livehub-router` (Go)

1. 复制并修改配置文件（模板见 `livehub-router/config.example.yaml`）：

```bash
cp livehub-router/config.example.yaml livehub-router/config.yaml
```

```yaml
server:
  port: 8080
  auth_token: "your-router-secret-token"   # iOS 快捷指令使用
  read_timeout_seconds: 15
  write_timeout_seconds: 90

upstreams:
  xhs_api: "http://<NAS_IP>:7776"     # 已部署的 xhs_pic_download 增强版
  xhs_path: "/getXhsPicUrl"
  xhs_cookie: ""                           # 可选，小红书 Cookie
  douyin_api: "http://<NAS_IP>:10088" # 已部署的 dtk 5.x（nginx /api）
  douyin_path: "/api/v1/douyin/video"
  douyin_api_key: "dtk_xxx"                # 写入 .env，勿提交真实 Key
  douyin_minimal: false                    # 仅经典 v4 生效
  douyin_wait_seconds: 15                  # dtk 长轮询窗口，超时后自动轮询任务
  douyin_include_raw: true                 # 获取抖音实况视频地址
  timeout_seconds: 40

macos_agent:
  endpoint: "http://<MAC_IP>:9090/api/v1/tasks"  # 按 Mac mini 实际 IP 修改
  auth_token: "your-macos-secret-token"    # 必须与 macOS 端一致
  timeout_seconds: 30

defaults:
  album_name: "LiveHub"
  save_to_photos: true
```

2. 启动服务：

```bash
# 本地运行（也可直接使用根目录的 make router-run）
cd livehub-router
go run ./cmd/server -config config.yaml
```

> 模板 `config.example.yaml` 已按 `<DOMAIN>` 主机（`<NAS_IP>`）填写；若 Router 与上游不在同一网络，改成实际可达地址即可。若在本机临时跑上游，也可使用 `http://127.0.0.1:7776`。

3. 在 `<DOMAIN>` 主机上启动 Router（Compose 仅包含 Router，上游复用现有服务）：

```bash
cp .env.example .env     # 设置 ROUTER_TOKEN / MACOS_TOKEN / MACOS_ENDPOINT / DOUYIN_API_KEY
docker compose up -d --build
curl http://127.0.0.1:8080/healthz

# 公网入口（Nginx 已配置 /livehub/ 反代）
curl https://<DOMAIN>/livehub/healthz
```

> `.env` 中的 `XHS_API`、`DOUYIN_API` 默认指向 `<NAS_IP>`，`MACOS_ENDPOINT` 需改成 Mac mini 的局域网地址。`DOUYIN_API_KEY` 为 dtk 5.x 的 `dtk_...` 密钥，真实值只保存在 `.env`。

Router 的所有配置均可通过环境变量覆盖：`LIVEHUB_AUTH_TOKEN`、`LIVEHUB_PORT`、`LIVEHUB_XHS_API`、`LIVEHUB_XHS_PATH`、`LIVEHUB_XHS_COOKIE`、`LIVEHUB_DOUYIN_API`、`LIVEHUB_DOUYIN_PATH`、`LIVEHUB_DOUYIN_API_KEY`、`LIVEHUB_DOUYIN_MINIMAL`、`LIVEHUB_DOUYIN_WAIT`、`LIVEHUB_DOUYIN_INCLUDE_RAW`、`LIVEHUB_MACOS_ENDPOINT`、`LIVEHUB_MACOS_TOKEN`、`LIVEHUB_ALBUM_NAME`、`LIVEHUB_SAVE_TO_PHOTOS`。

**Nginx 路由**：`nginx.yaml` 已加入 `/livehub/` 反代到 `<NAS_IP>:8080`；独立片段见 `nginx-livehub.conf`。注意如果粘贴进 Compose 的 `configs.nginx_site.content`，`$` 要写成 `$$`（片段文件里是纯 Nginx 语法）。

上线 Nginx 改动时，在 `<DOMAIN>` 主机更新 nginx Compose 项目（`configs.nginx_site`）并重新 `docker compose up -d`，然后验证：

```bash
docker exec nginx-nginx nginx -t
docker exec nginx-nginx nginx -s reload
curl https://<DOMAIN>/livehub/healthz
```

### 第二步：部署 `livehub-macos` (Swift)

> **系统要求**：macOS 13.0+，Xcode Command Line Tools (`swift --version` >= 5.9)。

1. 打包带 `Info.plist` 的 `.app`（**推荐**，PhotoKit 的权限弹窗依赖 `NSPhotoLibraryAddUsageDescription`）：

```bash
cd livehub-macos
./scripts/package-app.sh release
# 输出：.build/LiveHubMac.app
```

> 仅 `swift build -c release` 得到的裸二进制没有 Info.plist，macOS 无法向用户展示照片权限说明，PhotoKit 入库会被拒绝。开发调试也必须通过 `.app` 或已嵌入 Info.plist 的可执行文件运行。

2. 配置环境变量并启动（前台调试）：

```bash
export LIVEHUB_HOST=0.0.0.0
export LIVEHUB_PORT=9090
export LIVEHUB_AUTH_TOKEN="your-macos-secret-token"
export LIVEHUB_SAVE_DIR="$HOME/Downloads/LiveHub"

.build/LiveHubMac.app/Contents/MacOS/LiveHubMac
```

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `LIVEHUB_HOST` | `0.0.0.0` | 监听地址；仅本机访问可设为 `127.0.0.1` |
| `LIVEHUB_PORT` | `9090` | 服务端口 |
| `LIVEHUB_AUTH_TOKEN` | 无（必填） | 与 Router 的 `macos_agent.auth_token` 一致 |
| `LIVEHUB_SAVE_DIR` | `~/Downloads/LiveHub` | `save_to_photos=false` 时的保存目录 |
| `LIVEHUB_MAX_CONCURRENCY` | `2` | 同时处理的任务数 |
| `LIVEHUB_DOWNLOAD_TIMEOUT` | `120` | 单文件下载超时（秒） |

3. **授予相册权限**：首次触发入库时，macOS 会弹窗请求访问「照片」权限，请点击**允许**并选择**完整访问权限**（创建相册、写入 Live Photo 需要读写权限；也可在 `系统设置 -> 隐私与安全性 -> 照片` 中手动授权）。
4. **后台常驻（可选）**：

```bash
cd livehub-macos
cp -R .build/LiveHubMac.app /Applications/

# 从根目录 .env 读取 MACOS_TOKEN，渲染出真实 token 的 plist（不写入仓库）
./scripts/render-launchd.sh ../.env
cp .build/com.livehub.macos.plist ~/Library/LaunchAgents/
launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist
launchctl list | grep com.livehub.macos
```

> 查看日志：`tail -f /tmp/livehub-macos.log /tmp/livehub-macos.err.log`。修改 plist 后需 `launchctl unload` 再 `load`。

### 第三步：配置 iOS 快捷指令 (Shortcuts)

1. 新建快捷指令，命名为 **「保存到实况中枢」**，在详情中开启 **「在共享表单中显示」**（接收类型：URL、文本）。
2. 添加操作 **「获取 URL 内容」**：
* **URL**：`https://<DOMAIN>/livehub/api/v1/dispatch`
* **方法**：`POST`
* **头部 (Headers)**：
* `Authorization`: `Bearer your-router-secret-token`
* `Content-Type`: `application/json`


* **请求体 (JSON)**：
* `raw_text` (文本): 选择 `快捷指令输入`
* `album_name` (文本): `LiveHub`




3. 添加操作 **「显示通知」**，内容填入上一步返回的 `message` 字段。

---

## 🛠️ macOS Live Photo 合成实现要点（供开发者 / AI 参考）

在 `livehub-macos/Sources/LiveHubMac/Services/LiveMaker.swift` 中，合成原生 Live Photo 需遵循 Apple 规范：

1. 生成唯一的 UUID 字符串作为 `assetIdentifier`。
2. **处理静图 (JPG/HEIC/WebP)**：`ImageIO` 解码并烘焙方向后重编码为 JPEG，在 `kCGImagePropertyMakerAppleDictionary` 下写入键 `"17"`（同时兼容数字 `17`），写入后**读回校验**。
3. **处理视频 (MOV/MP4)**：不使用不可靠的 passthrough，而是用 `AVAssetReader` 解码为 BGRA、`AVAssetWriter` 重编码 H.264（8 Mbps），截取前 3 秒；写入 `com.apple.quicktime.content.identifier`，并补一条 `mdta` key space 的 `com.apple.quicktime.still-image-time` 定时元数据轨（标记在视频中段）。完成后校验 MOV 确实包含视频轨与元数据轨。
4. **写入相册**：使用 `PHPhotoLibrary.shared().performChanges` 配合 `PHAssetCreationRequest`，分别以 `.photo` 和 `.pairedVideo` 类型添加上述两个文件，系统将自动识别并合成为标准 Live Photo。

---

## 🧪 本地开发与验证

```bash
# Router：格式化、测试、编译（装有 gcc 时可运行 make router-test-race）
make router-fmt
make router-test
make router-build          # 产物：livehub-router/bin/livehub-router
./scripts/run-router-local.sh   # 直接读取 .env 在宿主机启动（无需 config.yaml）

# macOS（需在 Mac 上执行）
make macos-build           # swift build -c release
make macos-app             # 生成 .build/LiveHubMac.app
```

### 端到端冒烟测试

```bash
# 1. 前台启动 macOS 端
cd livehub-macos
LIVEHUB_AUTH_TOKEN=mac-token .build/LiveHubMac.app/Contents/MacOS/LiveHubMac

# 2. 调用 Router（公网入口；也可用 http://<NAS_IP>:8080）
curl -sS -X POST https://<DOMAIN>/livehub/api/v1/dispatch \
  -H 'Authorization: Bearer <ROUTER_TOKEN>' \
  -H 'Content-Type: application/json' \
  -d '{"raw_text":"https://xhslink.com/xxxxx","album_name":"LiveHub"}'

# 3. 查询 macOS 任务状态（task_id 来自上一步响应）
curl -sS http://127.0.0.1:9090/api/v1/tasks/<task_id> \
  -H 'Authorization: Bearer mac-token'
```

> **小红书实况配对说明**：已部署的 `xhs_pic_download` 增强版返回 `items[]`，Router 直接使用 `isLivePhoto` / `livePhotoVideoUrl` 的精确配对，并跳过视频封面；只有旧版仅返回 `picUrlArray` 时才回退到顺序配对启发式。Router 会传 `import=0`，确保入库只由 LiveHub 的 macOS 端执行一次。

---

## 📄 License

MIT License
