KNIGHT_TEMPLES_ROOT = $(shell pwd)

# 项目配置
PROJECT_NAME = android-root-ui-platform
VERSION = v1.0.0
GO_VERSION = 1.21
NODE_VERSION = 22

# Docker配置
DOCKER_REGISTRY = your-registry.com
DOCKER_TAG = $(VERSION)

# 环境变量
export GOPATH = $(HOME)/go
export PATH := $(GOPATH)/bin:$(PATH)
export NODE_ENV = development

.PHONY: help setup dev build test clean deploy docker-build k8s-deploy

# 默认目标
help: ## 显示帮助信息
	@echo "Android Root设备UI分析平台 - 可用命令："
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 环境搭建
setup: ## 设置开发环境
	@echo "🚀 设置Android Root设备UI分析平台开发环境..."
	@./scripts/setup/setup_docker.sh
	@./scripts/setup/install_android_sdk.sh
	@./scripts/setup/init_database.sh
	@echo "✅ 开发环境设置完成"

setup-backend: ## 设置Go后端环境
	@echo "🔧 设置Go后端环境..."
	cd backend && go mod download
	cd backend && go install github.com/air-verse/air@latest
	cd backend && go install github.com/swaggo/swag/cmd/swag@latest
	@echo "✅ Go后端环境设置完成"

setup-frontend: ## 设置React前端环境
	@echo "🎨 设置React前端环境..."
	cd frontend && npm install
	@echo "✅ React前端环境设置完成"

setup-sources: ## 编译第三方源码(scrcpy/uiautomator2)
	@echo "📦 编译Android Root集成源码..."
	@./scripts/build/build_sources.sh
	@echo "✅ 源码编译完成"

# 开发环境
dev: ## 启动开发环境
	@echo "🏃 启动Android Root设备UI分析平台开发环境..."
	docker-compose -f docker-compose.dev.yml up -d
	@echo "✅ 开发环境已启动"
	@echo "📱 Android设备管理: http://localhost:8080"
	@echo "🎨 前端界面: http://localhost:3000"
	@echo "📊 监控面板: http://localhost:9090"

dev-backend: ## 启动后端开发服务器
	@echo "🔧 启动Go后端热重载..."
	cd backend && air -c .air.toml

dev-frontend: ## 启动前端开发服务器
	@echo "🎨 启动React前端热重载..."
	cd frontend && npm run dev

dev-stop: ## 停止开发环境
	@echo "🛑 停止开发环境..."
	docker-compose -f docker-compose.dev.yml down
	@echo "✅ 开发环境已停止"

# 构建
build: build-backend build-frontend build-docker ## 构建整个项目

build-backend: ## 构建Go后端
	@echo "🔧 构建Go后端服务..."
	@./scripts/build/build_backend.sh
	@echo "✅ 后端构建完成"

build-frontend: ## 构建React前端
	@echo "🎨 构建React前端..."
	@./scripts/build/build_frontend.sh
	@echo "✅ 前端构建完成"

build-docker: ## 构建Docker镜像
	@echo "🐳 构建Docker镜像..."
	@./scripts/build/build_docker.sh
	@echo "✅ Docker镜像构建完成"

# 测试
test: test-backend test-frontend test-integration ## 运行所有测试

test-backend: ## 运行Go后端测试
	@echo "🧪 运行Go后端测试..."
	cd backend && go test -v -race -cover ./...
	@echo "✅ 后端测试完成"

test-frontend: ## 运行React前端测试
	@echo "🧪 运行React前端测试..."
	cd frontend && npm test
	@echo "✅ 前端测试完成"

test-integration: ## 运行集成测试
	@echo "🧪 运行Android Root设备集成测试..."
	@./scripts/test/integration_test.sh
	@echo "✅ 集成测试完成"

test-e2e: ## 运行端到端测试
	@echo "🧪 运行端到端测试..."
	cd frontend && npm run test:e2e
	@echo "✅ 端到端测试完成"

# 代码质量
lint: ## 检查代码规范
	@echo "🔍 检查代码规范..."
	cd backend && golangci-lint run ./...
	cd frontend && npm run lint
	@echo "✅ 代码规范检查完成"

lint-fix: ## 自动修复代码规范问题
	@echo "🔧 自动修复代码规范..."
	cd backend && gofmt -s -w .
	cd backend && go mod tidy
	cd frontend && npm run lint:fix
	@echo "✅ 代码规范自动修复完成"

format: ## 格式化代码
	@echo "💅 格式化代码..."
	cd backend && gofmt -s -w .
	cd frontend && npm run format
	@echo "✅ 代码格式化完成"

# 数据库管理
db-migrate: ## 运行数据库迁移
	@echo "📊 运行数据库迁移..."
	cd backend && migrate -database "postgresql://postgres:password@localhost:5432/android_root_platform?sslmode=disable" -path migrations up
	@echo "✅ 数据库迁移完成"

db-rollback: ## 回滚数据库迁移
	@echo "↩️ 回滚数据库迁移..."
	cd backend && migrate -database "postgresql://postgres:password@localhost:5432/android_root_platform?sslmode=disable" -path migrations down 1
	@echo "✅ 数据库回滚完成"

db-reset: ## 重置数据库
	@echo "🔄 重置数据库..."
	@./scripts/setup/init_database.sh --reset
	@echo "✅ 数据库重置完成"

# Android设备管理
android-list: ## 列出连接的Android Root设备
	@echo "📱 列出Android Root设备..."
	adb devices
	@echo "💡 确保设备已开启Root权限和网络ADB"

android-install-tools: ## 安装Android Root集成工具
	@echo "🛠️ 安装Android Root集成工具..."
	@./scripts/android/install_tools.sh
	@echo "✅ Android工具安装完成"

# 部署
deploy-dev: ## 部署到开发环境
	@echo "🚀 部署到开发环境..."
	@./scripts/deploy/deploy_dev.sh
	@echo "✅ 开发环境部署完成"

deploy-prod: ## 部署到生产环境
	@echo "🚀 部署到生产环境..."
	@./scripts/deploy/deploy_prod.sh
	@echo "✅ 生产环境部署完成"

# Kubernetes
k8s-deploy: ## 部署到Kubernetes集群
	@echo "☸️ 部署到Kubernetes集群..."
	kubectl apply -f deployments/k8s/namespace.yaml
	kubectl apply -f deployments/k8s/configmaps/
	kubectl apply -f deployments/k8s/secrets/
	kubectl apply -f deployments/k8s/deployments/
	kubectl apply -f deployments/k8s/services/
	kubectl apply -f deployments/k8s/ingress/
	@echo "✅ Kubernetes部署完成"

k8s-status: ## 查看Kubernetes集群状态
	@echo "📊 Kubernetes集群状态..."
	kubectl get pods -n android-root-platform
	kubectl get svc -n android-root-platform
	kubectl get ingress -n android-root-platform

k8s-logs: ## 查看Kubernetes日志
	@echo "📋 查看应用日志..."
	kubectl logs -f deployment/unified-connection-manager -n android-root-platform

# Docker操作
docker-build-all: ## 构建所有Docker镜像
	@echo "🐳 构建所有Docker镜像..."
	docker build -f deployments/docker/gateway/Dockerfile -t $(DOCKER_REGISTRY)/gateway:$(DOCKER_TAG) backend/
	docker build -f deployments/docker/unified-connection-manager/Dockerfile -t $(DOCKER_REGISTRY)/unified-connection-manager:$(DOCKER_TAG) backend/
	docker build -f deployments/docker/android-device-manager/Dockerfile -t $(DOCKER_REGISTRY)/android-device-manager:$(DOCKER_TAG) backend/
	docker build -f deployments/docker/scrcpy-video-stream/Dockerfile -t $(DOCKER_REGISTRY)/scrcpy-video-stream:$(DOCKER_TAG) backend/
	docker build -f deployments/docker/uiautomator2-ui-parser/Dockerfile -t $(DOCKER_REGISTRY)/uiautomator2-ui-parser:$(DOCKER_TAG) backend/
	docker build -f deployments/docker/frontend/Dockerfile -t $(DOCKER_REGISTRY)/frontend:$(DOCKER_TAG) frontend/
	@echo "✅ 所有Docker镜像构建完成"

docker-push: ## 推送Docker镜像到仓库
	@echo "📤 推送Docker镜像..."
	docker push $(DOCKER_REGISTRY)/gateway:$(DOCKER_TAG)
	docker push $(DOCKER_REGISTRY)/unified-connection-manager:$(DOCKER_TAG)
	docker push $(DOCKER_REGISTRY)/android-device-manager:$(DOCKER_TAG)
	docker push $(DOCKER_REGISTRY)/scrcpy-video-stream:$(DOCKER_TAG)
	docker push $(DOCKER_REGISTRY)/uiautomator2-ui-parser:$(DOCKER_TAG)
	docker push $(DOCKER_REGISTRY)/frontend:$(DOCKER_TAG)
	@echo "✅ Docker镜像推送完成"

# 监控和日志
logs: ## 查看应用日志
	@echo "📋 查看应用日志..."
	docker-compose -f docker-compose.dev.yml logs -f

logs-backend: ## 查看后端日志
	docker-compose -f docker-compose.dev.yml logs -f unified-connection-manager android-device-manager

logs-frontend: ## 查看前端日志
	docker-compose -f docker-compose.dev.yml logs -f frontend

monitor: ## 启动监控面板
	@echo "📊 启动监控面板..."
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3001 (admin/admin)"

# 维护
clean: ## 清理构建产物
	@echo "🧹 清理构建产物..."
	cd backend && go clean -cache -modcache -testcache
	cd frontend && rm -rf node_modules dist
	docker system prune -f
	@echo "✅ 清理完成"

clean-docker: ## 清理Docker资源
	@echo "🧹 清理Docker资源..."
	docker-compose -f docker-compose.dev.yml down -v --remove-orphans
	docker system prune -f --volumes
	@echo "✅ Docker资源清理完成"

backup: ## 备份数据
	@echo "💾 备份数据..."
	@./scripts/maintenance/backup.sh
	@echo "✅ 数据备份完成"

health: ## 健康检查
	@echo "🏥 系统健康检查..."
	@./scripts/maintenance/health_check.sh
	@echo "✅ 健康检查完成"

# 开发工具
generate-api-docs: ## 生成API文档
	@echo "📚 生成API文档..."
	cd backend && swag init -g cmd/gateway/main.go -o api/swagger
	@echo "✅ API文档生成完成"

generate-types: ## 生成TypeScript类型定义
	@echo "⚡ 生成TypeScript类型..."
	@./scripts/tools/generate_types.sh
	@echo "✅ TypeScript类型生成完成"

dev-tools: ## 启动开发工具
	@echo "🛠️ 启动开发工具..."
	@echo "WebSocket测试器: http://localhost:8888"
	@echo "性能监控器: http://localhost:8889"

# 安全检查
security-scan: ## 安全扫描
	@echo "🔒 运行安全扫描..."
	cd backend && gosec ./...
	cd frontend && npm audit
	@echo "✅ 安全扫描完成"

# Git钩子
setup-git-hooks: ## 设置Git钩子
	@echo "🪝 设置Git钩子..."
	cp scripts/git-hooks/* .git/hooks/
	chmod +x .git/hooks/*
	@echo "✅ Git钩子设置完成"

# 版本管理
version: ## 显示版本信息
	@echo "📋 Android Root设备UI分析平台版本信息："
	@echo "项目版本: $(VERSION)"
	@echo "Go版本: $(GO_VERSION)"
	@echo "Node版本: $(NODE_VERSION)"

# 快速开始
quick-start: setup dev ## 快速启动开发环境
	@echo "🎉 Android Root设备UI分析平台开发环境启动完成！"
	@echo ""
	@echo "📱 Android设备管理: http://localhost:8080"
	@echo "🎨 前端界面: http://localhost:3000"
	@echo "📊 监控面板: http://localhost:9090"
	@echo "📚 API文档: http://localhost:8080/swagger/index.html"
	@echo ""
	@echo "💡 使用 'make android-list' 查看连接的Android Root设备"
	@echo "💡 使用 'make logs' 查看应用日志"
	@echo "💡 使用 'make help' 查看所有可用命令"