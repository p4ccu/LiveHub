# LiveHub（实况中枢）

> 面向 iOS 快捷指令的跨平台无水印媒体路由与 macOS 实况照片（Live Photo）合成中枢。

**LiveHub** 是一套基于 **Go + Swift** 构建的苹果生态媒体自动化方案。通过 iOS 快捷指令一键触发，路由网关自动识别小红书、抖音等平台链接，调用上游解析服务获取最高画质无水印 CDN 直链，再通过安全令牌（Token）推送至 macOS 本地服务完成统一下载、原生 Apple Live Photo 合成与相册入库。

---

## 🏗️ 系统架构 (Architecture)

```text
[iOS 快捷指令 (Shortcuts)]
       │
       │  POST /api/v1/dispatch (Header: Authorization: Bearer <ROUTER_TOKEN>)
       ▼
┌──────────────────────────────────────────────────────────┐
│                livehub-router (Go / Gin)                 │
│  1. 校验 Token 与提取分享文本中的 URL                       │
│  2. 平台路由识别 (Xiaohongshu / Douyin)                    │
│  3. 并发请求上游解析 API -> 清洗并提取最高画质无水印直链      │
└──────────────┬───────────────────────────┬───────────────┘
               │                           │
     ┌─────────▼─────────┐       ┌─────────▼─────────┐
     │ xhs_pic_download  │       │ Douyin_TikTok_API │
     │ (小红书解析服务)    │       │  (抖音解析服务)     │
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
│   ├── cmd/server/main.go       # 服务入口
│   ├── internal/
│   │   ├── config/              # 环境变量与 YAML 配置加载
│   │   ├── middleware/          # Bearer Token 鉴权中间件
│   │   ├── parser/              # 上游解析适配器
│   │   │   ├── interface.go     # 统一 Parser 接口定义
│   │   │   ├── xhs.go           # 适配 nfe-w/xhs_pic_download
│   │   │   └── douyin.go        # 适配 Evil0ctal/Douyin_TikTok_Download_API
│   │   ├── dispatcher/          # 向 livehub-macos 推送任务的 HTTP 客户端
│   │   └── handler/             # HTTP 路由处理
│   ├── config.example.yaml      # 配置文件模板
│   ├── Dockerfile
│   └── go.mod
├── livehub-macos/               # Swift macOS 下载与合成服务
│   ├── Package.swift            # SwiftPM 依赖配置 (Vapor / Hummingbird 等)
│   ├── Sources/LiveHubMac/
│   │   ├── main.swift           # 服务启动入口
│   │   ├── Middleware/          # Bearer Token 鉴权中间件
│   │   ├── Models/              # Codable 请求/响应模型（与 Go 端严格对齐）
│   │   ├── Services/
│   │   │   ├── Downloader.swift # URLSession 并发下载器（支持自定义 Headers）
│   │   │   ├── LiveMaker.swift  # 注入 AssetIdentifier 元数据并封装 Live Photo
│   │   │   └── PhotoSaver.swift # PhotoKit 写入系统「照片」App 或指定本地目录
│   │   └── Routes.swift         # API 路由注册
│   └── launchd/
│       └── com.livehub.macos.plist  # macOS 开机自启守护进程配置
├── docker-compose.yml           # 一键编排 Router + 上游解析服务
└── README.md

```

---

## 🔌 核心接口与数据契约 (API Contracts)

> **AI 编码规范**：Go 端的 `struct` 与 Swift 端的 `Codable` 模型必须严格遵循以下 JSON 结构。

### 1. 鉴权规范 (Authentication)

所有接口均需在 HTTP Header 中携带 Token：

```http
Authorization: Bearer <YOUR_SECRET_TOKEN>

```

鉴权失败统一返回 `HTTP 401 Unauthorized`。

### 2. iOS 快捷指令 -> Go Router

* **Endpoint**: `POST /api/v1/dispatch`
* **Request Body**:

```json
{
  "raw_text": "89 复制打开小红书，看看【xxx】的作品 [https://xhslink.com/xxxxx](https://xhslink.com/xxxxx)",
  "album_name": "LiveHub"
}

```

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
    "Referer": "[https://www.xiaohongshu.com/](https://www.xiaohongshu.com/)"
  },
  "items": [
    {
      "type": "live_photo",
      "image_url": "[https://cdn.example.com/highest_quality.jpg](https://cdn.example.com/highest_quality.jpg)",
      "video_url": "[https://cdn.example.com/live_motion.mp4](https://cdn.example.com/live_motion.mp4)"
    },
    {
      "type": "image",
      "image_url": "[https://cdn.example.com/static_pic.jpg](https://cdn.example.com/static_pic.jpg)"
    },
    {
      "type": "video",
      "video_url": "[https://cdn.example.com/pure_video.mp4](https://cdn.example.com/pure_video.mp4)"
    }
  ]
}

```

* **字段说明**：
* `type`: 枚举值，仅允许 `"live_photo"` | `"image"` | `"video"`。
* `headers`: 可选。部分 CDN 防盗链需要特定的 `Referer` 或 `User-Agent`，macOS 下载器需透传此字典。
* `save_to_photos`: 为 `true` 时通过 PhotoKit 写入系统相册；为 `false` 时仅保存至本地配置目录。



---

## 🚀 快速部署与复原指南

### 前置依赖（上游解析服务）

本项目依赖以下两个开源解析服务，请先部署（推荐使用 Docker）：

1. **小红书解析**：[nfe-w/xhs_pic_download](https://github.com/nfe-w/xhs_pic_download)
2. **抖音解析**：[Evil0ctal/Douyin_TikTok_Download_API](https://github.com/Evil0ctal/Douyin_TikTok_Download_API)

### 第一步：部署 `livehub-router` (Go)

1. 复制并修改配置文件 `livehub-router/config.yaml`：

```yaml
server:
  port: 8080
  auth_token: "your-router-secret-token"

upstreams:
  xhs_api: "http://xhs-parser:5000"
  douyin_api: "http://douyin-parser:80"

macos_agent:
  endpoint: "http://your-mac-ip-or-tailscale:9090/api/v1/tasks"
  auth_token: "your-macos-secret-token"
  timeout_seconds: 30

```

2. 启动服务（Docker Compose 或本地编译）：

```bash
# 本地运行
cd livehub-router
go run ./cmd/server/main.go -config config.yaml

```

### 第二步：部署 `livehub-macos` (Swift)

> **系统要求**：macOS 13.0+，Xcode Command Line Tools (`swift --version` >= 5.9)。

1. 编译 Release 版本：

```bash
cd livehub-macos
swift build -c release

```

2. 配置环境变量并启动：

```bash
export LIVEHUB_PORT=9090
export LIVEHUB_AUTH_TOKEN="your-macos-secret-token"
export LIVEHUB_SAVE_DIR="$HOME/Downloads/LiveHub"

.build/release/LiveHubMac

```

3. **授予相册权限**：首次触发入库时，macOS 会弹窗请求访问「照片」权限，请点击**允许**（或在 `系统设置 -> 隐私与安全性 -> 照片` 中手动授权）。
4. **后台常驻（可选）**：修改 `launchd/com.livehub.macos.plist` 中的路径与 Token，加载守护进程：

```bash
cp launchd/com.livehub.macos.plist ~/Library/LaunchAgents/
launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist

```

### 第三步：配置 iOS 快捷指令 (Shortcuts)

1. 新建快捷指令，命名为 **「保存到实况中枢」**，在详情中开启 **「在共享表单中显示」**（接收类型：URL、文本）。
2. 添加操作 **「获取 URL 内容」**：
* **URL**：`https://你的Router域名/api/v1/dispatch`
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
2. **处理静图 (JPG/HEIC)**：使用 `ImageIO` (`CGImageDestination`) 在 `kCGImagePropertyMakerAppleDictionary` 下写入键 `"17": assetIdentifier`。
3. **处理视频 (MOV/MP4)**：使用 `AVAssetWriter` / `AVAssetExportSession` 将视频封装为 `.mov`，并在 QuickTime Metadata 中写入 `com.apple.quicktime.content.identifier` = `assetIdentifier`，同时确保包含 `com.apple.quicktime.still-image-time` 轨道标记。
4. **写入相册**：使用 `PHPhotoLibrary.shared().performChanges` 配合 `PHAssetCreationRequest`，分别以 `.photo` 和 `.pairedVideo` 类型添加上述两个文件，系统将自动识别并合成为标准 Live Photo。

---

## 📄 License

MIT License

```

<ElicitationsGroup message="基于这份 README，我们可以直接进入代码生成阶段：">
  <Elicitation label="生成 livehub-router (Go) 的核心代码框架与鉴权中间件" query="根据上面 LiveHub 的 README 规范，帮我用 Go (Gin) 写出 livehub-router 的目录框架、config 加载、Bearer Token 中间件以及 dispatcher 推送模块的代码。"/>
  <Elicitation label="生成 livehub-macos (Swift) 的 Live Photo 合成与 PhotoKit 入库代码" query="根据上面 LiveHub 的 README 规范，帮我用 Swift 写出 LiveMaker.swift（写入 ContentIdentifier 元数据）和 PhotoSaver.swift（使用 PHAssetCreationRequest 写入相册）的核心实现代码。"/>
  <Elicitation label="编写包含上游解析服务的 docker-compose.yml 编排文件" query="帮我写一份 LiveHub 的 docker-compose.yml，把 livehub-router、nfe-w/xhs_pic_download 和 Evil0ctal/Douyin_TikTok_Download_API 编排在同一个内网中。"/>
</ElicitationsGroup>

```
