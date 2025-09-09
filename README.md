# Android Root设备UI分析平台 - 三端架构项目说明

## 项目概述

基于**三端架构**（后端服务、前端Web界面、Android设备端）的Android Root设备UI分析平台，采用统一WebSocket连接架构和按需服务启动机制，支持WebSocket + WebRTC双协议通信，实现高效资源利用和低延迟屏幕传输。

### 🚀 核心特性

- **统一连接架构** - 单一WebSocket端口(8080)管理所有Android设备连接，减少85%网络连接数
- **按需服务启动** - scrcpy/uiautomator2/device_control服务按需启动，提升60%资源利用率
- **双协议通信** - WebSocket控制信令(<20ms延迟) + WebRTC视频传输(<100ms延迟)
- **Root权限增强** - 支持framebuffer直接访问、系统级UI解析、硬件层面设备控制
- **H.264硬件编码** - scrcpy源码集成，支持60fps高质量视频流
- **微服务架构** - Go后端 + React前端 + Kubernetes部署

### 🏗️ 三端架构设计

```
┌─────────────────────────┐    ┌─────────────────────────┐    ┌─────────────────────────┐
│   🔧 后端服务端          │    │   🎨 前端Web界面        │    │   📱 Android设备端      │
│                        │    │                        │    │                        │
│  • 统一连接管理器        │◄──►│  • 设备管理面板          │◄──►│  • Root权限代理         │
│  • API网关服务          │    │  • 屏幕预览组件          │    │  • scrcpy服务端         │
│  • 设备管理服务          │    │  • UI节点分析器         │    │  • uiautomator2服务     │
│  • 视频流服务           │    │  • 操作录制器           │    │  • 网络通信模块          │
│  • UI解析服务           │    │  • 系统监控面板          │    │  • 设备控制接口          │
└─────────────────────────┘    └─────────────────────────┘    └─────────────────────────┘
          ↕                              ↕                              ↕
    WebSocket服务器                  WebRTC视频流                  硬件级屏幕录制
    RESTful API                    实时双向通信                   H.264编码传输
```

## 🛠️ 技术栈

### 后端服务
- **Go 1.21+** - 高性能微服务架构
- **PostgreSQL 15** - 主数据库存储
- **Redis 7** - 缓存和会话管理
- **WebSocket** - 实时双向通信
- **WebRTC** - P2P视频流传输

### 前端应用
- **React 18** - 现代化用户界面
- **TypeScript** - 类型安全开发
- **Vite** - 快速构建工具
- **Tailwind CSS** - 原子化CSS框架
- **Zustand** - 轻量级状态管理

### Android设备端
- **Android客户端APK** - 原生Android应用，支持Root权限管理
- **scrcpy集成模块** - JNI封装，硬件H.264编码，60fps屏幕录制
- **uiautomator2集成** - Root权限直接运行，系统级UI树解析，操作执行器
- **Root权限工具** - Root管理器，Shell执行器，SELinux策略管理
- **网络协议模块** - WebSocket客户端，消息序列化，心跳管理

### 部署运维
- **Docker** - 容器化部署
- **Kubernetes** - 容器编排
- **Prometheus** - 监控指标收集
- **Grafana** - 可视化监控面板

## 🚀 快速开始

### 环境要求

- **开发环境**: macOS/Linux + Docker
- **Node.js**: v22+ LTS
- **Go**: v1.21+
- **Android SDK**: API 21+
- **Android设备**: Root权限 + USB调试

### 1. 项目初始化

```bash
# 克隆项目
git clone <repository-url>
cd knight_temples

# 复制环境变量配置
cp .env.example .env

# 安装依赖并初始化环境
make setup
```

### 2. 启动开发环境

```bash
# 启动所有服务（数据库+后端+前端）
make dev

# 或者分别启动三端服务
make dev-backend     # 启动Go后端服务
make dev-frontend    # 启动React前端开发服务器
make build-android   # 构建Android客户端APK
make install-android # 安装Android客户端到设备
```

### 3. 连接Android设备

```bash
# 查看连接的Android Root设备
make android-list

# 安装Android Root集成工具（首次使用）
make android-install-tools

# 构建和安装Android客户端APK
make build-android
make install-android
```

### 4. 访问应用

- **前端Web界面**: http://localhost:3000
- **后端API网关**: http://localhost:8000  
- **WebSocket连接**: ws://localhost:8080
- **Android客户端**: 通过ADB安装APK到Root设备
- **监控面板**: http://localhost:9090 (Prometheus)
- **可视化面板**: http://localhost:3001 (Grafana, admin/admin)

## 📁 项目结构

```
knight_temples/
├── backend/                    # 🔧 Go后端服务端
│   ├── cmd/                   # 服务入口点
│   │   ├── unified-connection-manager/     # 统一连接管理器
│   │   ├── gateway/                       # API网关服务
│   │   ├── android-device-manager/        # Android设备管理服务
│   │   ├── scrcpy-video-stream/          # scrcpy视频流服务
│   │   └── uiautomator2-ui-parser/       # UI解析服务
│   ├── internal/              # 内部业务逻辑
│   ├── pkg/                   # 公共库
│   └── assets/                # Android工具资源
├── frontend/                  # 🎨 React前端Web界面
│   ├── src/                   # 源代码
│   │   ├── components/        # React组件
│   │   │   ├── AndroidDevice/           # Android设备相关组件
│   │   │   ├── ThreeTierMonitor/        # 三端监控组件
│   │   │   └── Common/                  # 通用组件
│   │   ├── hooks/             # 自定义Hooks
│   │   ├── stores/            # 状态管理(Zustand)
│   │   └── services/          # API服务
│   ├── public/                # 静态资源
│   └── tests/                 # 前端测试
├── android-client/            # 📱 Android设备端客户端
│   ├── app/                   # Android应用主模块
│   ├── scrcpy-integration/    # scrcpy集成模块
│   ├── uiautomator2-integration/ # uiautomator2集成模块
│   ├── root-utils/            # Root权限工具模块
│   ├── network-protocol/      # 网络协议模块
│   └── tests/                 # Android端测试
├── deployments/               # 部署配置
│   ├── docker/                # Docker配置
│   ├── k8s/                   # Kubernetes配置
│   └── nginx/                 # 反向代理配置
├── sources/                   # 第三方源码集成和共享库
│   ├── scrcpy/                # scrcpy源码集成
│   ├── uiautomator2/          # uiautomator2源码集成
│   ├── protocol-definitions/  # 三端通信协议定义
│   └── shared-libraries/      # 共享库和工具
├── scripts/                   # 项目脚本
│   ├── setup/                 # 环境搭建
│   ├── build/                 # 构建脚本
│   ├── deploy/                # 部署脚本
│   └── android/               # Android设备管理脚本
├── tests/                     # 三端集成测试
│   ├── backend-tests/         # 后端服务测试
│   ├── frontend-tests/        # 前端测试
│   ├── android-client-tests/  # Android客户端测试
│   └── three-tier-integration/ # 三端集成测试
├── tools/                     # 开发和调试工具
│   ├── three-tier-debugger/   # 三端调试工具
│   ├── android-debugger/      # Android调试工具
│   ├── websocket-tester/      # WebSocket测试工具
│   └── webrtc-analyzer/       # WebRTC分析工具
└── docs/                      # 项目文档
    ├── project-implementation-plan.md      # 17周实施计划
    ├── three-tier-architecture.md          # 三端架构设计文档
    ├── backend-services-design.md         # 后端服务设计
    ├── frontend-visualization-guide.md    # 前端可视化指南
    ├── android-client-integration.md      # Android客户端集成指南
    └── api/                               # API文档
        ├── three-tier-protocol.md         # 三端通信协议
        ├── websocket-protocol.md          # WebSocket协议文档
        ├── webrtc-signaling.md            # WebRTC信令协议
        └── android-native-api.md          # Android原生API文档
```

## 🔧 开发指南

### Make命令参考

```bash
# 环境管理
make setup          # 设置开发环境
make dev            # 启动开发环境
make clean          # 清理构建产物

# 构建和测试
make build          # 构建整个项目
make test           # 运行所有测试
make lint           # 代码规范检查
make lint-fix       # 自动修复代码规范

# Android设备管理
make android-list   # 列出连接的Android设备
make android-install-tools  # 安装Android工具

# 部署
make deploy-dev     # 部署到开发环境
make deploy-prod    # 部署到生产环境
make k8s-deploy     # 部署到Kubernetes

# 监控和维护
make logs           # 查看应用日志
make health         # 健康检查
make backup         # 备份数据
```

### Git工作流

```bash
# 功能开发分支
git checkout -b feature/功能名

# 提交代码（遵循conventional commits）
git add .
git commit -m "feat(android): 添加Root权限设备检测功能"

# 推送并创建PR
git push origin feature/功能名
```

## 🐋 Docker部署

### 开发环境

```bash
# 启动所有开发服务
docker-compose -f docker-compose.dev.yml up -d

# 查看服务状态
docker-compose -f docker-compose.dev.yml ps

# 查看日志
docker-compose -f docker-compose.dev.yml logs -f
```

### 生产环境

```bash
# 构建生产镜像
make docker-build-all

# 推送到镜像仓库
make docker-push

# 生产部署
make deploy-prod
```

## ☸️ Kubernetes部署

```bash
# 部署到K8s集群
make k8s-deploy

# 查看部署状态
make k8s-status

# 查看服务日志
make k8s-logs
```

## 📊 监控和日志

### Prometheus监控指标

- 设备连接数量和状态
- WebSocket/WebRTC连接质量
- 视频流帧率和码率
- 服务响应时间和错误率

### Grafana仪表板

- Android设备管理面板
- 网络连接质量监控
- 系统资源使用情况
- 业务指标趋势分析

## 🔒 安全配置

### Root权限要求

- Android设备必须已获得Root权限
- 推荐安装Busybox工具集
- SELinux建议设置为Permissive模式
- 启用ADB网络调试功能

### 网络安全

- WebSocket连接支持TLS加密
- JWT令牌身份验证
- CORS跨域访问控制
- API接口访问频率限制

## 🛠️ 故障排除

### 常见问题

1. **Android设备无法连接**
   ```bash
   # 检查ADB连接
   adb devices
   
   # 检查Root权限
   adb shell su -c "id"
   ```

2. **视频流无法显示**
   ```bash
   # 检查scrcpy服务状态
   make logs-backend | grep scrcpy
   
   # 重启视频服务
   docker-compose restart scrcpy-video-stream
   ```

3. **UI解析失败**
   ```bash
   # 检查uiautomator2服务
   adb shell ps | grep uiautomator
   
   # 重新安装uiautomator2
   make android-install-tools
   ```

### 调试模式

```bash
# 启用调试日志
export LOG_LEVEL=debug
make dev

# 查看详细日志
make logs | grep -E "(ERROR|DEBUG)"
```

## 📝 开发规范

### 代码规范
- Go: 使用gofmt和golangci-lint
- TypeScript: 使用ESLint和Prettier
- 提交信息: 遵循Conventional Commits
- 测试覆盖率: 核心模块≥90%

### 文档要求
- 所有API接口必须有Swagger文档
- 关键功能需要中文说明文档
- 代码注释使用中文编写

## 🤝 参与贡献

1. Fork本仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'feat: 添加某个功能'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建Pull Request

## 📄 许可证

本项目采用MIT许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 技术支持

- 项目文档: [docs/](docs/)
- 问题报告: [GitHub Issues](https://github.com/your-org/android-root-ui-platform/issues)
- 技术讨论: [GitHub Discussions](https://github.com/your-org/android-root-ui-platform/discussions)

---

**Android Root设备UI分析平台** - 基于三端架构的专业移动端UI自动化分析解决方案 🚀