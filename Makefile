ROUTER_DIR := livehub-router
MACOS_DIR := livehub-macos

.PHONY: help hooks router-tidy router-fmt router-test router-test-race router-build router-run test release-dry-run release docker-up docker-down docker-logs macos-build macos-app macos-test macos-package macos-package-dmg macos-remote-check macos-remote-build

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*## "}; /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

hooks: ## 启用仓库 .githooks/pre-commit（Dockerfile/hadolint 门禁）
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit

router-tidy: ## 整理 Go 依赖
	cd $(ROUTER_DIR) && go mod tidy

router-fmt: ## 格式化 Go 代码
	cd $(ROUTER_DIR) && gofmt -w .

router-test: ## 运行 Go 单元测试
	cd $(ROUTER_DIR) && go test ./...

router-test-race: ## 运行 Go 单元测试（需要 cgo/gcc）
	cd $(ROUTER_DIR) && CGO_ENABLED=1 go test -race ./...

router-build: ## 编译 Router 到 livehub-router/bin/
	cd $(ROUTER_DIR) && mkdir -p bin && CGO_ENABLED=0 go build -trimpath -o bin/livehub-router ./cmd/server

router-run: ## 使用 config.yaml 本地启动 Router
	cd $(ROUTER_DIR) && go run ./cmd/server -config config.yaml

test: ## 五层测试闭环（生成 tests/test-report.md）
	./scripts/run-tests.sh

release-dry-run: ## 打印构建/推送命令，不回写 .env
	./build-and-push.sh --dry-run

release: ## patch +1 构建并推送 :<版本> 与 :latest
	./build-and-push.sh

docker-up: ## 构建并启动 Router（复用已部署上游）
	docker compose up -d --build

docker-down: ## 停止并删除容器
	docker compose down

docker-logs: ## 跟踪 Router 日志
	docker compose logs -f livehub-router

macos-build: ## 编译 macOS 服务（release）
	cd $(MACOS_DIR) && swift build -c release

macos-app: ## 打包带 Info.plist 的 LiveHubMac.app（PhotoKit 需要）
	cd $(MACOS_DIR) && ./scripts/package-app.sh release

macos-test: ## 运行 livehub-macos Swift 单元测试
	cd $(MACOS_DIR) && ./scripts/test.sh

macos-package: ## 生成 LiveHubMac.app + zip 发布包
	cd $(MACOS_DIR) && ./scripts/package-release.sh release

macos-package-dmg: ## 生成 LiveHubMac.app + zip + dmg 发布包
	cd $(MACOS_DIR) && ./scripts/package-release.sh release --dmg

macos-remote-check: ## 检查 Mac SSH/Swift（需 MACOS_HOST、MACOS_USER）
	MACOS_HOST="$(MACOS_HOST)" MACOS_USER="$(MACOS_USER)" ./scripts/remote-macos-build.sh --check

macos-remote-build: ## 同步 livehub-macos 到 Mac 并远程编译（需 MACOS_HOST、MACOS_USER）
	MACOS_HOST="$(MACOS_HOST)" MACOS_USER="$(MACOS_USER)" ./scripts/remote-macos-build.sh
