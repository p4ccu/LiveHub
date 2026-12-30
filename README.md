# LiveHub（实况中枢）

<p align="center">
  <img src="https://raw.githubusercontent.com/p4ccu/LiveHub/main/assets/logo-512.png" width="140" alt="LiveHub Logo">
</p>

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
│ /livehub/ -> :10099            │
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

## 🚀 快速开始（Docker Compose）

前置条件：已部署小红书解析服务与 dtk 5.x，macOS 端已启动 `livehub-macos`。新建 `docker-compose.yml`：

```yaml
services:
  livehub-router:
    image: your-dockerhub-user/livehub-router:1.0.0
    container_name: livehub-router
    restart: unless-stopped
    ports:
      - "10099:8080" # 左侧宿主端口可按需修改，右侧容器端口勿动
    environment:
      TZ: Asia/Shanghai
      LIVEHUB_AUTH_TOKEN: "CHANGE_ME"
      LIVEHUB_XHS_API: "http://<NAS_IP>:7776/getXhsPicUrl"
      LIVEHUB_DOUYIN_API: "http://<NAS_IP>:10088/api/v1/douyin/video"
      LIVEHUB_DOUYIN_API_KEY: "CHANGE_ME"
      LIVEHUB_MACOS_ENDPOINT: "http://<MAC_IP>:9090/api/v1/tasks"
      LIVEHUB_MACOS_TOKEN: "CHANGE_ME"
```

```bash
docker compose up -d
curl http://<NAS_IP>:10099/healthz
```

启动后，iOS 快捷指令调用 `https://<DOMAIN>/livehub/api/v1/dispatch`（Nginx 子路径反代）。完整变量、权限与发布流程见下文。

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
│   ├── scripts/package-release.sh # .app + zip（可选 dmg）发布打包
│   ├── scripts/test.sh          # Swift Testing（自动适配 CLT/Xcode）
│   ├── scripts/render-launchd.sh # 从 .env 渲染带真实 Token 的 launchd plist
│   └── launchd/
│       └── com.livehub.macos.plist  # macOS 开机自启守护进程配置
├── assets/                      # LiveHub 品牌 Logo（SVG/多尺寸 PNG/favicon）
├── Dockerfile                   # 根构建上下文：Go Router 多阶段镜像
├── docker-compose.yml           # 仅编排 Router，复用已部署的上游服务
├── nginx.yaml                   # 本地 Nginx 部署参考（已 gitignore，不入库）
├── nginx-livehub.conf           # 可直接 include 的 LiveHub 反代片段
├── .env.example                 # 镜像发布 + 部署变量模板（真实值写入 .env）
├── build-and-push.sh            # 版本 patch+1、双标签、push 成功才回写 .env
├── build-and-push.bat           # Windows 等价实现
├── build-and-push.ps1           # PowerShell 等价实现
├── .vscode/tasks.json           # build-push / build-only / macos-test / macos-package
├── .vscode/settings.json        # Task Buttons 按钮（需安装 Task Buttons 扩展）
├── .vscode/extensions.json      # 推荐安装 Task Buttons 扩展
├── .githooks/pre-commit         # Dockerfile/hadolint 提交门禁（make hooks 启用）
├── scripts/run-router-local.sh  # 用 .env 在宿主机直接跑 Router
├── scripts/remote-macos-build.sh # SSH 同步 livehub-macos 到 Mac 并远程编译
├── scripts/remote-macos-package.sh # SSH 远程打包 zip/dmg 并拉回 dist/macos/
├── scripts/run-tests.sh         # 五层测试闭环 + tests/test-report.md
├── scripts/test-backend.sh      # Go 后端静态/单元/功能/回归入口
├── tests/test-points.md         # 测试点矩阵
├── tests/test-report.md         # 测试执行报告（由 run-tests.sh 生成）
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
  "author": "作者昵称",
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
* `author`: 可选。上游解析出的作者昵称；macOS 端写入图片 `IPTC By-line` + `IPTC Keywords` + `IPTC Caption`（同时设置 `EXIF/TIFF Artist`，部分容器会自动归并）和视频 `QuickTime Artist` + `Comment`（Live Photo 同时写入静帧与动态视频），相册入库和本地保存都会带上。macOS 27+ 通过 PhotoKit 额外把作者写入相册资源的**关键词**（作者名）和**说明**（`作者：xxx`），可在新版「照片」中按关键词/说明查找；旧系统仅保留文件内嵌元数据。
* `type`: 枚举值，仅允许 `"live_photo"` | `"image"` | `"video"`。
* `headers`: 可选。部分 CDN 防盗链需要特定的 `Referer` 或 `User-Agent`，macOS 下载器需透传此字典。
* `save_to_photos`: 为 `true` 时通过 PhotoKit 写入系统相册；为 `false` 时仅保存至本地配置目录。

### 4. 运维接口

* **Router 健康检查**：`GET /healthz`（无需鉴权，返回 `{"status":"ok"}`）
* **品牌资源**：`GET /logo.svg`、`GET /logo.png`、`GET /favicon.ico`、`GET /favicon.svg`；`GET /` 返回带 LiveHub Logo 的轻量品牌页（均无需鉴权）
* **Logo 资产**：源文件在 `assets/`（SVG + 16–1024 PNG + favicon.ico）；macOS App 使用 `Resources/AppIcon.icns` 与控制台 `BrandLogo`；Docker/Unraid icon 指向仓库 `assets/logo-512.png`。Docker Hub 仓库 README 会显示顶部 Logo，仓库头像可在 Docker Hub 设置中使用 `assets/logo-512.png` 上传。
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
| macOS 合成端 | `http://<MAC_IP>:9090` | 不对外暴露 | `livehub-macos`，由 Router 用 Bearer Token 调用 |

- 小红书适配器优先读取增强版返回的 `items[]`，并传 `import=0`，避免与小红书服务自带的 Live Photo worker 重复入库；只有旧版服务才回退到 `picUrlArray` 顺序配对。若上游响应没有作者字段，Router 会兜底读取分享页 HTML 中的笔记作者昵称（不影响媒体解析结果）。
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
  xhs_api: "http://<NAS_IP>:7776/getXhsPicUrl"  # 已部署的 xhs_pic_download 增强版
  xhs_cookie: ""                                # 可选，小红书 Cookie
  douyin_api: "http://<NAS_IP>:10088/api/v1/douyin/video" # 已部署的 dtk 5.x（nginx /api）
  douyin_api_key: "dtk_xxx"                     # 写入 .env，勿提交真实 Key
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

> 模板 `config.example.yaml` 使用 `<NAS_IP>` / `<MAC_IP>` 占位符，部署前请替换为实际可达地址；若 Router 与上游不在同一网络，按实际网络调整。若在本机临时跑上游，也可使用 `http://127.0.0.1:7776`。

3. 在 `<DOMAIN>` 主机上启动 Router（Compose 仅包含 Router，上游复用现有服务）：

```bash
cp .env.example .env     # 设置 ROUTER_TOKEN / MACOS_TOKEN / MACOS_ENDPOINT / DOUYIN_API_KEY
docker compose up -d --build
curl http://127.0.0.1:10099/healthz

# 公网入口（Nginx 已配置 /livehub/ 反代）
curl https://<DOMAIN>/livehub/healthz
```

> `.env` 中的 `XHS_API`、`DOUYIN_API` 需填写实际 LAN 上的完整 endpoint URL（含协议与接口路径），`MACOS_ENDPOINT` 需改成 Mac mini 的局域网完整任务地址。`DOUYIN_API_KEY` 为 dtk 5.x 的 `dtk_...` 密钥，真实值只保存在 `.env`。

Router 的所有配置均可通过环境变量覆盖。

#### 镜像发布与编排变量

| 变量名 | 默认值 | 必填 | 说明 |
| --- | --- | --- | --- |
| `DOCKER_USER` | `CHANGE_ME` | 是 | Docker Hub 用户/组织名，最终镜像为 `${DOCKER_USER}/${IMAGE_NAME}` |
| `IMAGE_NAME` | `livehub-router` | 是 | 镜像名 |
| `VERSION` | `1.0.0` | 是 | 严格 `X.Y.Z`；发布脚本默认 patch +1 |
| `PLATFORM` | `linux/amd64` | 否 | 构建平台；多架构时使用 `linux/amd64,linux/arm64` + buildx |
| `DOCKERFILE` | `Dockerfile` | 否 | 根目录 Dockerfile |
| `HOST_PORT` | `10099` | 否 | 宿主端口，必须落在 `10000+` 私有段 |

#### Router 运行变量

| 变量名 | 默认值 | 必填 | 说明 |
| --- | --- | --- | --- |
| `TZ` | `Asia/Shanghai` | 否 | 时区 |
| `LIVEHUB_PORT` | `8080` | 否 | 容器内监听端口，保持上游默认 |
| `LIVEHUB_AUTH_TOKEN` | 无 | 是 | iOS 快捷指令 -> Router 的 Bearer Token |
| `LIVEHUB_READ_TIMEOUT` | `15` | 否 | HTTP 服务读超时（秒） |
| `LIVEHUB_WRITE_TIMEOUT` | `90` | 否 | HTTP 服务写超时（秒） |
| `LIVEHUB_UPSTREAM_TIMEOUT` | `40` | 否 | 上游解析请求与轮询总超时（秒） |
| `LIVEHUB_MACOS_TIMEOUT` | `30` | 否 | 调用 macOS Agent 超时（秒） |
| `LIVEHUB_XHS_API` | 无 | 是 | 小红书解析完整 endpoint（含协议与路径），如 `http://<NAS_IP>:7776/getXhsPicUrl` |
| `LIVEHUB_XHS_COOKIE` | 空 | 否 | 可选小红书 Cookie |
| `LIVEHUB_DOUYIN_API` | 无 | 是 | dtk 5.x 完整 endpoint（含协议与路径），如 `http://<NAS_IP>:10088/api/v1/douyin/video` |
| `LIVEHUB_DOUYIN_API_KEY` | 无 | 是 | dtk API Key（`dtk_...`） |
| `LIVEHUB_DOUYIN_WAIT` | `15` | 否 | dtk 长轮询秒数（0–300，且不得超过 `LIVEHUB_UPSTREAM_TIMEOUT`；`0` 表示不等待） |
| `LIVEHUB_DOUYIN_INCLUDE_RAW` | `true` | 否 | 返回原始 aweme，用于抖音实况 |
| `LIVEHUB_DOUYIN_MINIMAL` | `false` | 否 | 仅经典 v4 生效 |
| `LIVEHUB_MACOS_ENDPOINT` | 无 | 是 | macOS Agent 完整任务地址，必须含协议与 `/api/v1/tasks`，如 `http://<MAC_IP>:9090/api/v1/tasks` |
| `LIVEHUB_MACOS_TOKEN` | 无 | 是 | Router -> macOS 的 Bearer Token |
| `LIVEHUB_ALBUM_NAME` | `LiveHub` | 否 | 通用默认相簿名（平台专属值未设置时回退） |
| `LIVEHUB_XHS_ALBUM_NAME` | `LiveHub 小红书`（Compose） | 否 | 小红书默认相簿；为空回退 `LIVEHUB_ALBUM_NAME` |
| `LIVEHUB_DOUYIN_ALBUM_NAME` | `LiveHub 抖音`（Compose） | 否 | 抖音默认相簿；为空回退 `LIVEHUB_ALBUM_NAME` |
| 优先级 | — | — | 请求体 `album_name` > 平台专属默认 > `LIVEHUB_ALBUM_NAME` |
| `LIVEHUB_SAVE_TO_PHOTOS` | `true` | 否 | 默认写入「照片」App |

#### 持久化目录与权限

| 容器路径 | 用途 | 备注 |
| --- | --- | --- |
| 无 | Router 为无状态路由，不挂载宿主机目录 | 无需 `PUID/PGID`；任务状态在内存中，重启后清空 |

macOS 端的保存目录由 `LIVEHUB_SAVE_DIR`（默认 `~/Library/Application Support/LiveHub/downloads`）控制，写入系统「照片」时使用 PhotoKit 权限。

#### 端口与健康检查

- 容器监听 `8080`（`EXPOSE 8080`），Compose 默认映射到宿主 `10099`。
- 健康检查：`GET /healthz`，Dockerfile 与 Compose 均为 `30s/5s/3`，`start_period=15s`。
- 反向代理：`/livehub/` -> `http://<NAS_IP>:10099/`，片段见 `nginx-livehub.conf`。

**Nginx 路由**：本地 `nginx.yaml` 已加入 `.gitignore`（不入库），请按需把 `/livehub/` 反代到 `<NAS_IP>:10099`；仓库提供独立片段 `nginx-livehub.conf`。注意如果粘贴进 Compose 的 `configs.nginx_site.content`，`$` 要写成 `$$`（片段文件里是纯 Nginx 语法）。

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

# 生成 zip 发布包（或 --dmg 同时生成 dmg）
./scripts/package-release.sh release
./scripts/package-release.sh release --dmg
# 输出：dist/LiveHubMac-<版本>.zip / .dmg
# 也可用 make macos-package / make macos-package-dmg
```

> 仅 `swift build -c release` 得到的裸二进制没有 Info.plist，macOS 无法向用户展示照片权限说明，PhotoKit 入库会被拒绝。开发调试也必须通过 `.app` 或已嵌入 Info.plist 的可执行文件运行。
> `package-release.sh` 当前使用 ad-hoc 签名，适合本机/内部分发；公开分发需用 Developer ID Application 签名并 notarize（证书和凭据不要提交到仓库）。
> **DMG 与 ZIP**：DMG 更适合人工下载安装（内部带 `Applications` 快捷方式，拖入即安装）；ZIP 体积略小、适合自动化/脚本分发。推荐发布同时保留 zip + dmg（`--dmg` 已同时生成两者）。

2. 配置环境变量并启动（前台调试）：

```bash
export LIVEHUB_HOST=0.0.0.0
export LIVEHUB_PORT=9090
export LIVEHUB_AUTH_TOKEN="your-macos-secret-token"
# 默认即非 TCC 目录，可按需覆盖
export LIVEHUB_SAVE_DIR="$HOME/Library/Application Support/LiveHub/downloads"

.build/LiveHubMac.app/Contents/MacOS/LiveHubMac
```

| 变量名 | 默认值 | 必填 | 说明 |
| --- | --- | --- | --- |
| `LIVEHUB_HOST` | `0.0.0.0` | 否 | 监听地址；仅本机访问可设为 `127.0.0.1` |
| `LIVEHUB_PORT` | `9090` | 否 | 服务端口 |
| `LIVEHUB_AUTH_TOKEN` | 无 | 是 | 与 Router 的 `macos_agent.auth_token` 一致 |
| `LIVEHUB_SAVE_DIR` | `~/Library/Application Support/LiveHub/downloads` | 否 | `save_to_photos=false` 时的保存目录 |
| `LIVEHUB_MAX_CONCURRENCY` | `2` | 否 | 同时处理的任务数（FIFO 队列严格上限） |
| `LIVEHUB_DOWNLOAD_TIMEOUT` | `120` | 否 | 单文件下载超时（秒） |
| `LIVEHUB_MAX_DOWNLOAD_MB` | `512` | 否 | 单文件最大下载体积（MB），超限拒绝并清理临时文件 |

> **配置优先级**：`~/Library/Application Support/LiveHub/config.json`（由图形控制台写入，权限 `0600`）优先于 launchd/环境变量；不存在该文件时沿用环境变量默认值。控制台保存后会自动重启内置 Vapor 服务。

### 图形化配置（菜单栏应用 + Liquid Glass）

- 打开控制台窗口时自动在屏幕可用区域居中；右侧显示服务日志列（服务启停、任务排队/开始/成功/失败、媒体处理异常等最近 500 条）。
- macOS 服务同时提供简单 Web 管理页：`http://<MAC_IP>:<LIVEHUB_PORT>/`（或 `/admin`）。页面输入 `LIVEHUB_AUTH_TOKEN` 后可以查看服务状态、修改配置并重启服务、查看最近任务和服务日志；令牌只保存在浏览器 `sessionStorage`，管理 API 位于 `/api/v1/admin/*` 且强制 Bearer 鉴权。
- 端口在原生控制台与 Web 管理页均按十进制原样显示（例如 `11007`，不会显示 `11,007`）。

`LiveHubMac.app` 以菜单栏常驻应用（`LSUIElement`）运行，启动时不弹窗；可通过：

- 点击菜单栏 **LiveHub** 图标 → **打开 LiveHub 控制台…**；
- 或再次双击 `LiveHubMac.app` 打开控制台窗口。

控制台支持配置：监听地址、服务端口、访问令牌、保存目录（含目录选择器）、最大并发、下载超时、单文件上限；显示内置服务状态并提供「保存并应用」「恢复当前配置」「打开保存目录/日志目录」。

- 界面使用原生 SwiftUI；macOS 26+ 使用 Liquid Glass（`glassEffect`、`GlassEffectContainer`、`.glassProminent`/`.glass` 按钮），macOS 13–25 自动回退 `ultraThinMaterial`。
- 配置写入 `~/Library/Application Support/LiveHub/config.json`（`0600`），不修改 `.env`；服务重启后生效。
- 日志仍写入 `~/Library/Logs/LiveHub/livehub-macos.log` / `.err.log`。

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

> 查看日志：`tail -f ~/Library/Logs/LiveHub/livehub-macos.log ~/Library/Logs/LiveHub/livehub-macos.err.log`。修改 plist 后需 `launchctl unload` 再 `load`。

### 最小权限编译与运行（不授予完全磁盘访问）

编译和运行都**不需要**「完全磁盘访问权限（Full Disk Access）」；也不要给 Terminal / sshd / VS Code 授予该权限。

- **编译阶段**：只需要普通用户对源码与构建目录的读写权限。源码放在 `~/Tools/livehub-macos`（或 `~/Developer/livehub-macos`），不要放在 `~/Desktop`、`~/Documents`、`~/Downloads`、iCloud Drive（`~/Library/Mobile Documents`）或外接/网络卷，否则会触发 macOS 的「文件与文件夹」TCC 或 SSH 访问 `Operation not permitted`。SwiftPM 缓存位于用户 `~/Library/Caches`、`~/.swiftpm` 和 `/private/var/folders`，也不需要磁盘权限；`xcode-select --install` 仅安装工具链时需管理员操作一次。
- **运行阶段（不写「照片」）**：使用非 TCC 保存目录并关闭相册入库即可完全不申请磁盘/照片权限：
  - Router 侧：设置 `LIVEHUB_SAVE_TO_PHOTOS=false`，或单次请求传 `"save_to_photos": false`；
  - macOS 侧：`LIVEHUB_SAVE_DIR="$HOME/Library/Application Support/LiveHub/downloads"`。
- **运行阶段（写「照片」）**：必须授予系统的**照片**权限（不是磁盘权限；PhotoKit 通过系统框架访问图库，不需要完全磁盘访问）。当前 `PhotoSaver.swift` 需要查找/创建相册，使用 `.readWrite` 与 `NSPhotoLibraryUsageDescription`，无法仅靠 add-only 完成；若只需要下载文件不写相册，按上一条关闭 `save_to_photos`。
- **无管理员安装与启动**（推荐）：

```bash
# 在 Mac 上，默认保存到非 TCC 目录
export LIVEHUB_SAVE_DIR="$HOME/Library/Application Support/LiveHub/downloads"
mkdir -p "$LIVEHUB_SAVE_DIR" "$HOME/Applications"
cp -R livehub-macos/.build/LiveHubMac.app "$HOME/Applications/"
cd livehub-macos
LIVEHUB_APP_PATH="$HOME/Applications/LiveHubMac.app" ./scripts/render-launchd.sh ../.env
cp .build/com.livehub.macos.plist ~/Library/LaunchAgents/
launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist
```

- **SSH 最小权限**：建议单独使用标准（非管理员）用户负责远程编译，并在 `~/.ssh/authorized_keys` 使用 `restrict,from="<LAN_CIDR>,100.64.0.0/10"` 限制转发/来源；通过 Tailscale 或局域网访问，不向公网开放 22。若 App 需要写入当前 Apple ID 的「照片」图库，运行用户必须是该照片图库所属的桌面登录用户。

### 远程通过 SSH 编译 macOS 端

如果 `<MAC_IP>:22` 未开放，先在 Mac 上开启远程登录：

1. Mac：`系统设置 -> 通用 -> 共享 -> 远程登录` 打开；或终端执行 `sudo systemsetup -setremotelogin on`。
2. 在 Mac 上确认用户名与地址：`whoami`、`ipconfig getifaddr en0`（或使用 Tailscale IP）。
3. 在本机配置免密公钥（本工作区已有 `~/.ssh/id_ed25519.pub`）：

```bash
ssh-copy-id -i ~/.ssh/id_ed25519.pub <MAC_USER>@<MAC_IP>
ssh <MAC_USER>@<MAC_IP> 'swift --version'
```

若没有 `ssh-copy-id`，可用：

```bash
cat ~/.ssh/id_ed25519.pub | ssh <MAC_USER>@<MAC_IP> \
  'mkdir -p ~/.ssh && chmod 700 ~/.ssh && cat >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys'
```

4. 在 Mac 上准备工具链（只需一次）：`xcode-select --install`，并确认 `swift --version >= 5.9`。
5. 在本仓库根目录执行远程检查/同步编译：

```bash
MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> make macos-remote-check
MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> make macos-remote-build
```

脚本会通过 `tar | ssh` 同步 `livehub-macos/`（不包含 `.build`/`.swiftpm`），在 Mac 执行 `./scripts/package-app.sh release`，输出远端 `.build/LiveHubMac.app` 路径。也可直接调用：

```bash
MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> ./scripts/remote-macos-build.sh
```

远程发布打包（同步源码 → Mac 上生成 zip + dmg → 拉回本地 `dist/macos/`）：

```bash
# 主机信息读取 .vscode/remote-macos.env（已 gitignore），格式见 remote-macos.env.example
./scripts/remote-macos-package.sh --dmg
# 可选：--zip-only 只生成 zip；--no-fetch 不拉回本地
```

- 远端产物位置：`~/Tools/livehub-macos/dist/LiveHubMac-<版本>.zip` / `.dmg`（默认远端目录 `~/Tools/livehub-macos`）
- 本地拉回位置：`dist/macos/`（已 gitignore）
- 本地文件 `.vscode/remote-macos.env` 包含主机/用户名，已加入 `.gitignore`，不要提交真实值

6. 编译完成后，在 Mac 的图形登录会话中安装并启动（`.env` 不会自动同步到 Mac，需自行安全传输或创建远端 `~/Tools/.env`）：

```bash
# 在 Mac 上
cp -R ~/Tools/livehub-macos/.build/LiveHubMac.app /Applications/
cd ~/Tools/livehub-macos
# 远端需要 ~/Tools/.env（至少包含 MACOS_TOKEN），可直接从本机 scp（传完 chmod 600）
./scripts/render-launchd.sh ../.env
cp .build/com.livehub.macos.plist ~/Library/LaunchAgents/
launchctl load ~/Library/LaunchAgents/com.livehub.macos.plist
```

> `PhotoKit` 权限属于 macOS 图形会话/TCC；通过 SSH 直接执行 `LiveHubMac` 可能无法正常弹窗授权，请用 `.app` + launchd 在已登录桌面会话中运行。VS Code 也可用 **Remote - SSH** 打开 `<MAC_USER>@<MAC_IP>` 后在 Mac 上直接执行命令。

### 第三步：配置 iOS 快捷指令 (Shortcuts)

> **快捷指令模板**：[Livehub 媒体下载](https://www.icloud.com/shortcuts/215fb6d6ad8944e5b00f572f5a305723)
>
> 模板已优化共享表单数据范围（URL、富文本、文本）；不包含真实 Token、域名或内网地址，仅有注释中的示例占位地址。导入后请把「请填写Livehub接口地址」和「请填写Livehub服务通信密钥」替换为你自己的完整 dispatch URL 与 `ROUTER_TOKEN`（保留 `Bearer ` 前缀）。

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

> **401 排查**：Router 日志会记录 `unauthorized request`，包含 `reason`（`missing_authorization_header` / `unsupported_authorization_scheme` / `empty_bearer_token` / `token_mismatch`）、请求路径、客户端 IP、请求头名称、Body 预览、Token 长度与 SHA-256 指纹前缀；明文 Token 不会写入日志。查看日志：
>
> ```bash
> docker compose logs -f livehub-router
> ```

---

## 🛠️ macOS Live Photo 合成实现要点（供开发者 / AI 参考）

在 `livehub-macos/Sources/LiveHubMac/Services/LiveMaker.swift` 中，合成原生 Live Photo 需遵循 Apple 规范：

1. 生成唯一的 UUID 字符串作为 `assetIdentifier`。
2. **处理静图 (JPG/HEIC/WebP)**：`ImageIO` 解码并烘焙方向后重编码为 JPEG，在 `kCGImagePropertyMakerAppleDictionary` 下写入键 `"17"`（同时兼容数字 `17`），写入后**读回校验**。
3. **处理视频 (MOV/MP4)**：不使用不可靠的 passthrough，而是用 `AVAssetReader` 解码为 BGRA、`AVAssetWriter` 重编码 H.264（8 Mbps），截取前 3 秒；写入 `com.apple.quicktime.content.identifier`，并补一条 `mdta` key space 的 `com.apple.quicktime.still-image-time` 定时元数据轨（标记在视频中段）。完成后校验 MOV 确实包含视频轨与元数据轨。
4. **写入相册**：使用 `PHPhotoLibrary.shared().performChanges` 配合 `PHAssetCreationRequest`，分别以 `.photo` 和 `.pairedVideo` 类型添加上述两个文件，系统将自动识别并合成为标准 Live Photo。

---

## 📦 构建与发布

`.env` 中的 `DOCKER_USER` / `IMAGE_NAME` / `VERSION` 同时供发布脚本与 Compose 使用：

```bash
# 首次部署才复制；已存在 .env 时请先备份，避免覆盖已有密钥
cp .env.example .env
# 首次发布前确认 DOCKER_USER、IMAGE_NAME、VERSION=X.Y.Z
./build-and-push.sh --dry-run     # 只打印命令，不构建、不推送、不回写 .env
./build-and-push.sh               # patch +1，推送 :<NEW_VER> 与 :latest
./build-and-push.sh --no-push     # 只构建
```

- Windows 使用 `build-and-push.bat`；PowerShell 使用 `build-and-push.ps1`。
- VS Code 的 Task Buttons 提供 **Build & Push / Build Only / Dry Run / macOS Package / macOS Tests / Remote Package** 按钮（`.vscode/settings.json`）；需在扩展市场安装 **Task Buttons** 扩展（设置键 `VsCodeTaskButtons.*`）并重载窗口，未安装时可用 `Terminal -> Run Task` 运行同名任务。远程打包任务使用本地 `.vscode/remote-macos.env`（已 gitignore，示例见 `.vscode/remote-macos.env.example`）保存主机/用户信息，不把真实 IP 或用户名写入仓库。
- 只有两个标签都 push 成功后才回写 `.env` 的 `VERSION`；`--dry-run` / `--no-push` 永不回写。
- 多架构：`PLATFORM=linux/amd64,linux/arm64` 时脚本自动使用 `docker buildx build --push`（需 buildx + QEMU/binfmt）。
- Docker 提速：构建脚本强制 `DOCKER_BUILDKIT=1`，Dockerfile 使用 Go module/build cache mount 与依赖优先 COPY；`.dockerignore` 排除 `livehub-macos/`、测试文件和本地配置，改测试不会击穿镜像层缓存。首次构建仍需拉取基础镜像和 Go 依赖，后续增量构建明显更快；如网络访问官方 GOPROXY 慢，可对 Dockerfile 传入 `--build-arg GOPROXY=https://goproxy.cn,direct`（或在 CI 中设置）。

## 🧪 本地开发与验证

```bash
# Router：格式化、测试、编译（装有 gcc 时可运行 make router-test-race）
make router-fmt
make router-test
make router-build          # 产物：livehub-router/bin/livehub-router
./scripts/run-router-local.sh   # 直接读取 .env 在宿主机启动（无需 config.yaml）
LIVEHUB_PORT=18080 ./scripts/run-router-local.sh   # 与已在跑的 Compose 并存时换端口

# macOS（需在 Mac 上执行，或通过 SSH 远程）
make macos-build           # swift build -c release
make macos-app             # 生成 .build/LiveHubMac.app
make macos-package         # 生成 .app + zip 到 dist/
make macos-package-dmg     # 生成 .app + zip + dmg
MACOS_HOST=<MAC_IP> MACOS_USER=<MAC_USER> make macos-remote-build

# macOS Swift 单元测试（Swift Testing；不依赖 PhotoKit）
make macos-test            # 等价 ./livehub-macos/scripts/test.sh，自动适配 CLT/Xcode
# 也可手动：cd livehub-macos && swift test
# 仅安装 Command Line Tools（无 Xcode/XCTest）时需显式提供 Testing.framework：
FRAMEWORKS=/Library/Developer/CommandLineTools/Library/Developer/Frameworks
swift test -Xswiftc -F -Xswiftc "$FRAMEWORKS" -Xlinker -F -Xlinker "$FRAMEWORKS"

# 可选门禁：提交前自动校验 Dockerfile
make hooks
```

### 五层测试闭环

```bash
./scripts/test-backend.sh --gen-points   # 生成 tests/test-points.md（已存在则不覆盖）
./scripts/test-backend.sh --static       # gofmt
./scripts/test-backend.sh --unit         # go test -short ./...
./scripts/test-backend.sh --functional   # HTTP 契约/接口测试
./scripts/test-backend.sh --regression   # go test ./...

# 推荐：一次性执行 L1~L5 并生成 tests/test-report.md
./scripts/run-tests.sh
```

真实上游联调（可选，需提供地址与 Key）：

```bash
cd livehub-router
LIVEHUB_TEST_XHS_URL="http://<NAS_IP>:7776" \
LIVEHUB_TEST_XHS_LINK="https://xhslink.com/xxxxx" \
LIVEHUB_TEST_DTK_URL="http://<NAS_IP>:10088" \
LIVEHUB_TEST_DTK_KEY="dtk_xxx" \
LIVEHUB_TEST_DOUYIN_LINK="https://v.douyin.com/xxxxx/" \
go test -tags=integration ./internal/parser -run TestLiveUpstreams -v
```

### 端到端冒烟测试

```bash
# 1. 前台启动 macOS 端
cd livehub-macos
LIVEHUB_AUTH_TOKEN=mac-token .build/LiveHubMac.app/Contents/MacOS/LiveHubMac

# 2. 调用 Router（公网入口；也可用 http://<NAS_IP>:10099）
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
