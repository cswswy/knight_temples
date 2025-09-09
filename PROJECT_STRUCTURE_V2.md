# Android Root设备UI分析平台 - 三端架构项目目录结构

## 项目概述
基于三端架构（后端服务、前端Web界面、Android设备端）的Android Root设备UI分析平台，采用统一WebSocket连接架构和按需服务启动机制，支持WebSocket + WebRTC双协议通信，实现高效资源利用和低延迟屏幕传输。

## 三端架构说明

### 🔧 后端服务端 (Backend Services)
- **统一连接管理器**: WebSocket服务器，管理所有设备连接
- **API网关**: RESTful API和WebRTC信令服务
- **设备管理服务**: Android Root设备发现、连接和控制
- **视频流服务**: scrcpy集成，H.264视频编码传输
- **UI解析服务**: uiautomator2集成，UI树解析和操作

### 🎨 前端Web界面 (Frontend Web UI)
- **设备管理面板**: 实时设备状态监控和批量操作
- **屏幕预览组件**: WebRTC视频流播放和交互
- **UI节点分析器**: UI树可视化展示和属性编辑
- **操作录制器**: 用户操作记录、回放和脚本生成
- **系统监控面板**: 性能指标和资源使用情况

### 📱 Android设备端 (Android Device Client)
- **Root权限代理**: Root权限管理和系统调用封装
- **scrcpy服务端**: 硬件级屏幕录制和H.264编码
- **uiautomator2服务**: UI自动化框架和节点解析
- **网络通信模块**: WebSocket客户端和数据传输
- **设备控制接口**: 触摸、按键、手势等输入事件处理

## 完整目录结构

```
knight_temples/
├── .claude/                                    # Claude AI配置
│   └── CLAUDE.md                              # 项目开发规范
│
├── docs/                                      # 项目文档
│   ├── project-implementation-plan.md         # 17周实施计划
│   ├── three-tier-architecture.md             # 三端架构设计文档
│   ├── backend-services-design.md            # 后端服务设计
│   ├── frontend-visualization-guide.md       # 前端可视化指南
│   ├── android-client-integration.md         # Android客户端集成指南
│   ├── deployment-and-scaling.md             # 部署和扩展指南
│   └── api/                                   # API文档
│       ├── three-tier-protocol.md             # 三端通信协议
│       ├── websocket-protocol.md             # WebSocket协议文档
│       ├── webrtc-signaling.md               # WebRTC信令协议
│       └── android-native-api.md             # Android原生API文档
│
├── backend/                                   # 🔧 Go后端服务端
│   ├── cmd/                                   # 服务入口点
│   │   ├── unified-connection-manager/        # 统一连接管理器
│   │   │   ├── main.go                        # 服务启动入口
│   │   │   └── config.yaml                    # 服务配置
│   │   ├── gateway/                          # API网关服务
│   │   │   ├── main.go                        # 网关启动入口
│   │   │   └── config.yaml                    # 网关配置
│   │   ├── android-device-manager/           # Android设备管理服务
│   │   │   ├── main.go                        # 设备管理启动入口
│   │   │   └── config.yaml                    # 设备管理配置
│   │   ├── scrcpy-video-stream/              # scrcpy视频流服务
│   │   │   ├── main.go                        # 视频流启动入口
│   │   │   └── config.yaml                    # 视频流配置
│   │   └── uiautomator2-ui-parser/          # UI解析服务
│   │       ├── main.go                        # UI解析启动入口
│   │       └── config.yaml                    # UI解析配置
│   │
│   ├── internal/                             # 内部包
│   │   ├── unified/                          # 统一连接架构核心
│   │   │   ├── connection_manager.go         # 统一Root连接管理器
│   │   │   ├── service_orchestrator.go      # 服务编排器
│   │   │   ├── command_dispatcher.go        # 指令分发器
│   │   │   ├── resource_monitor.go          # 资源监控
│   │   │   └── android_bridge.go            # Android端桥接器
│   │   │
│   │   ├── gateway/                          # 网关服务
│   │   │   ├── handler/                      # HTTP/WebSocket处理器
│   │   │   ├── middleware/                   # 中间件
│   │   │   ├── router/                       # 路由配置
│   │   │   ├── webrtc/                       # WebRTC信令服务器
│   │   │   └── three_tier_coordinator/       # 三端协调器
│   │   │
│   │   ├── android/                          # Android Root设备管理
│   │   │   ├── root_manager/                 # Root权限设备管理器
│   │   │   ├── device_discovery/             # 网络设备发现
│   │   │   ├── client_manager/               # Android客户端管理
│   │   │   ├── service_deployer/             # 服务部署器
│   │   │   └── protocol_handler/             # 协议处理器
│   │   │
│   │   ├── scrcpy/                          # scrcpy视频流处理
│   │   │   ├── server_integration/           # scrcpy服务器集成
│   │   │   ├── h264_decoder/                # H.264解码器
│   │   │   ├── video_streamer/              # 视频流广播器
│   │   │   ├── webrtc_publisher/            # WebRTC视频发布
│   │   │   └── android_encoder/             # Android端编码器集成
│   │   │
│   │   ├── uiautomator2/                    # uiautomator2 UI解析
│   │   │   ├── source_integration/          # uiautomator2源码集成
│   │   │   ├── ui_parser/                   # UI节点解析器
│   │   │   ├── tree_builder/                # UI树构建器
│   │   │   ├── action_executor/             # Root权限UI操作执行器
│   │   │   └── android_ui_bridge/           # Android UI桥接器
│   │   │
│   │   └── common/                          # 公共模块
│   │       ├── model/                       # 数据模型
│   │       ├── database/                    # PostgreSQL数据库
│   │       ├── redis/                       # Redis缓存管理
│   │       ├── websocket/                   # WebSocket Hub
│   │       ├── webrtc/                      # WebRTC工具
│   │       ├── protocol/                    # 三端通信协议
│   │       └── utils/                       # 工具函数
│   │
│   ├── pkg/                                 # 公共库
│   │   ├── android_protocol/               # Android通信协议
│   │   ├── three_tier_sync/                # 三端同步协议
│   │   ├── scrcpy/                         # scrcpy源码集成包
│   │   ├── uiautomator2/                   # uiautomator2源码集成包
│   │   └── video_processing/               # H.264视频处理
│   │
│   ├── assets/                             # 后端资源文件
│   │   ├── scrcpy-server/                  # 编译后的scrcpy服务器
│   │   ├── uiautomator2-apks/              # uiautomator2 APK文件
│   │   ├── android-tools/                  # Android调试工具
│   │   └── android-client/                 # Android客户端APK
│   │
│   ├── configs/                            # 配置文件
│   │   ├── gateway.yaml                    # 网关配置
│   │   ├── android-device-manager.yaml     # 设备管理配置
│   │   ├── scrcpy-video-stream.yaml        # 视频流配置
│   │   ├── uiautomator2-ui-parser.yaml     # UI解析配置
│   │   └── three-tier-protocol.yaml        # 三端协议配置
│   │
│   ├── scripts/                            # 构建和部署脚本
│   │   ├── build_scrcpy.sh                # scrcpy编译脚本
│   │   ├── build_uiautomator2.sh           # uiautomator2编译脚本
│   │   ├── setup_android_env.sh            # Android开发环境设置
│   │   ├── unified_deployment.sh           # 统一部署脚本
│   │   └── android_client_deploy.sh        # Android客户端部署脚本
│   │
│   ├── tests/                              # 测试文件
│   │   ├── integration/                    # 集成测试
│   │   ├── unit/                          # 单元测试
│   │   ├── e2e/                           # 端到端测试
│   │   └── three_tier/                    # 三端协同测试
│   │
│   ├── migrations/                         # 数据库迁移
│   │   ├── 001_initial_schema.sql          # 初始数据库结构
│   │   ├── 002_android_devices.sql         # Android设备表
│   │   ├── 003_ui_trees.sql               # UI树数据表
│   │   └── 004_three_tier_sessions.sql    # 三端会话表
│   │
│   ├── go.mod                             # Go模块定义
│   ├── go.sum                             # 依赖校验文件
│   ├── Makefile                           # 构建任务
│   └── README.md                          # 后端说明文档
│
├── frontend/                               # 🎨 React前端Web界面
│   ├── public/                            # 静态资源
│   │   ├── index.html                     # HTML模板
│   │   ├── favicon.ico                    # 网站图标
│   │   └── manifest.json                  # PWA配置
│   │
│   ├── src/                               # 源代码
│   │   ├── components/                    # React组件
│   │   │   ├── AndroidDevice/             # Android设备相关组件
│   │   │   │   ├── AndroidDeviceScreen.tsx         # 设备屏幕组件
│   │   │   │   ├── AndroidNodeInfoPanel.tsx        # UI节点信息面板
│   │   │   │   ├── AndroidControlPanel.tsx         # 控制面板
│   │   │   │   ├── AndroidScreenshotTool.tsx       # 截图工具
│   │   │   │   └── AndroidClientMonitor.tsx        # 客户端监控组件
│   │   │   │
│   │   │   ├── ThreeTierMonitor/          # 三端监控组件
│   │   │   │   ├── ConnectionStatus.tsx            # 连接状态监控
│   │   │   │   ├── PerformanceMetrics.tsx          # 性能指标展示
│   │   │   │   ├── ProtocolAnalyzer.tsx            # 协议分析器
│   │   │   │   └── SystemHealthCheck.tsx           # 系统健康检查
│   │   │   │
│   │   │   ├── Common/                    # 通用组件
│   │   │   │   ├── Layout/                # 布局组件
│   │   │   │   ├── Loading/               # 加载组件
│   │   │   │   └── ErrorBoundary/         # 错误边界
│   │   │   │
│   │   │   └── UI/                        # UI组件库
│   │   │       ├── Button/                # 按钮组件
│   │   │       ├── Modal/                 # 模态框组件
│   │   │       └── Form/                  # 表单组件
│   │   │
│   │   ├── hooks/                         # 自定义Hooks
│   │   │   ├── useThreeTierConnection.ts       # 三端连接Hook
│   │   │   ├── useDualProtocolConnection.ts    # 双协议连接Hook
│   │   │   ├── useAndroidDevice.ts             # Android设备Hook
│   │   │   ├── useAndroidClient.ts             # Android客户端Hook
│   │   │   ├── useWebSocket.ts                 # WebSocket Hook
│   │   │   ├── useWebRTC.ts                    # WebRTC Hook
│   │   │   ├── useScreenshot.ts                # 截图Hook
│   │   │   └── useUITree.ts                    # UI树Hook
│   │   │
│   │   ├── stores/                        # 状态管理(Zustand)
│   │   │   ├── threeTierStore.ts          # 三端协同状态
│   │   │   ├── androidDeviceStore.ts      # Android设备状态
│   │   │   ├── androidClientStore.ts      # Android客户端状态
│   │   │   ├── connectionStore.ts         # 连接状态
│   │   │   ├── uiTreeStore.ts            # UI树状态
│   │   │   └── appStore.ts               # 应用全局状态
│   │   │
│   │   ├── services/                      # API服务
│   │   │   ├── api.ts                     # API基础配置
│   │   │   ├── threeTierService.ts        # 三端协同服务
│   │   │   ├── androidDeviceService.ts    # Android设备服务
│   │   │   ├── androidClientService.ts    # Android客户端服务
│   │   │   ├── websocketService.ts        # WebSocket服务
│   │   │   ├── webrtcService.ts          # WebRTC服务
│   │   │   └── screenshotService.ts       # 截图服务
│   │   │
│   │   ├── types/                         # TypeScript类型定义
│   │   │   ├── threeTier.ts               # 三端架构类型
│   │   │   ├── android.ts                 # Android相关类型
│   │   │   ├── androidClient.ts           # Android客户端类型
│   │   │   ├── websocket.ts              # WebSocket类型
│   │   │   ├── webrtc.ts                 # WebRTC类型
│   │   │   ├── ui.ts                     # UI相关类型
│   │   │   └── index.ts                  # 类型导出
│   │   │
│   │   ├── utils/                         # 工具函数
│   │   │   ├── constants.ts               # 常量定义
│   │   │   ├── helpers.ts                 # 帮助函数
│   │   │   ├── validation.ts              # 验证函数
│   │   │   ├── threeTierUtils.ts          # 三端工具函数
│   │   │   └── formatters.ts              # 格式化函数
│   │   │
│   │   ├── styles/                        # 样式文件
│   │   │   ├── global.css                 # 全局样式
│   │   │   ├── variables.css              # CSS变量
│   │   │   └── components/                # 组件样式
│   │   │
│   │   ├── App.tsx                        # 主应用组件
│   │   ├── main.tsx                       # 应用入口
│   │   └── vite-env.d.ts                  # Vite类型声明
│   │
│   ├── tests/                             # 前端测试
│   │   ├── components/                    # 组件测试
│   │   ├── hooks/                         # Hook测试
│   │   ├── utils/                         # 工具函数测试
│   │   └── e2e/                          # 端到端测试(Cypress)
│   │
│   ├── .env                              # 环境变量
│   ├── .env.development                   # 开发环境变量
│   ├── .env.production                    # 生产环境变量
│   ├── package.json                       # 依赖配置
│   ├── tsconfig.json                      # TypeScript配置
│   ├── vite.config.ts                     # Vite配置
│   ├── tailwind.config.js                 # Tailwind CSS配置
│   ├── postcss.config.js                  # PostCSS配置
│   └── README.md                          # 前端说明文档
│
├── android-client/                        # 📱 Android设备端客户端
│   ├── app/                              # Android应用主模块
│   │   ├── src/main/java/com/knighttemples/client/  # Java源码
│   │   │   ├── RootProxyService.java      # Root权限代理服务
│   │   │   ├── WebSocketClient.java       # WebSocket客户端
│   │   │   ├── DeviceControlInterface.java # 设备控制接口
│   │   │   ├── NetworkManager.java        # 网络管理模块
│   │   │   └── MainActivity.java          # 主活动
│   │   ├── src/main/kotlin/               # Kotlin源码(可选)
│   │   ├── src/main/res/                  # Android资源文件
│   │   ├── src/main/assets/               # 静态资源
│   │   ├── src/main/AndroidManifest.xml   # 应用清单文件
│   │   └── build.gradle                   # 模块构建配置
│   │
│   ├── scrcpy-integration/                # scrcpy集成模块
│   │   ├── jni/                          # JNI接口层
│   │   │   ├── scrcpy_jni.c              # scrcpy JNI封装
│   │   │   ├── video_encoder.c           # H.264视频编码器
│   │   │   └── screen_capture.c          # 屏幕捕获模块
│   │   ├── native/                       # 原生C/C++代码
│   │   │   ├── scrcpy_server.c           # scrcpy服务端
│   │   │   ├── h264_encoder.c            # 硬件H.264编码
│   │   │   └── framebuffer_reader.c      # framebuffer直接读取
│   │   ├── libs/                         # 预编译库文件
│   │   └── build.gradle                  # scrcpy模块构建
│   │
│   ├── uiautomator2-integration/         # uiautomator2集成模块
│   │   ├── src/main/java/                # Java uiautomator2封装
│   │   │   ├── UITreeParser.java         # UI树解析器
│   │   │   ├── NodeInfoExtractor.java    # 节点信息提取
│   │   │   ├── ActionExecutor.java       # UI操作执行器
│   │   │   ├── RootUIService.java        # Root权限UI服务
│   │   │   └── SystemUIBridge.java       # 系统UI桥接器
│   │   ├── src/main/aidl/                # AIDL接口定义
│   │   ├── assets/uiautomator2/          # uiautomator2资源
│   │   └── build.gradle                  # uiautomator2模块构建
│   │
│   ├── root-utils/                       # Root权限工具模块
│   │   ├── src/main/java/                # Root工具Java封装
│   │   │   ├── RootManager.java          # Root权限管理
│   │   │   ├── ShellExecutor.java        # Shell命令执行
│   │   │   ├── SELinuxManager.java       # SELinux策略管理
│   │   │   └── BusyboxInstaller.java     # Busybox安装器
│   │   ├── jni/                          # Root工具JNI接口
│   │   │   ├── root_jni.c                # Root权限JNI
│   │   │   ├── shell_executor.c          # Shell执行器
│   │   │   └── selinux_utils.c           # SELinux工具
│   │   ├── native/                       # Root工具原生代码
│   │   │   ├── su_wrapper.c              # su命令封装
│   │   │   ├── busybox_utils.c           # Busybox工具
│   │   │   └── system_property.c         # 系统属性操作
│   │   └── build.gradle                  # Root工具模块构建
│   │
│   ├── network-protocol/                  # 网络协议模块
│   │   ├── src/main/java/                # 网络协议Java实现
│   │   │   ├── WebSocketProtocol.java    # WebSocket协议处理
│   │   │   ├── MessageSerializer.java     # 消息序列化
│   │   │   ├── HeartbeatManager.java     # 心跳管理
│   │   │   └── ConnectionManager.java    # 连接管理
│   │   ├── src/main/proto/               # Protobuf协议定义
│   │   │   ├── device_message.proto      # 设备消息协议
│   │   │   ├── ui_message.proto          # UI消息协议
│   │   │   └── control_message.proto     # 控制消息协议
│   │   └── build.gradle                  # 网络协议模块构建
│   │
│   ├── scripts/                          # Android端脚本
│   │   ├── setup/                        # 环境搭建脚本
│   │   │   ├── install_dependencies.sh   # 依赖安装
│   │   │   ├── setup_root_env.sh         # Root环境设置
│   │   │   └── configure_selinux.sh      # SELinux配置
│   │   ├── build/                        # 构建脚本
│   │   │   ├── build_jni.sh              # JNI编译
│   │   │   ├── build_native.sh           # 原生代码编译
│   │   │   └── package_apk.sh            # APK打包
│   │   └── deploy/                       # 部署脚本
│   │       ├── install_to_device.sh      # 设备安装
│   │       ├── setup_permissions.sh      # 权限设置
│   │       └── start_services.sh         # 服务启动
│   │
│   ├── tests/                            # Android端测试
│   │   ├── unit/                         # 单元测试
│   │   ├── integration/                  # 集成测试
│   │   └── instrumented/                 # 仪器测试
│   │
│   ├── docs/                             # Android端文档
│   │   ├── root-integration-guide.md     # Root集成指南
│   │   ├── scrcpy-integration.md         # scrcpy集成文档
│   │   ├── uiautomator2-setup.md         # uiautomator2设置
│   │   └── network-protocol.md           # 网络协议文档
│   │
│   ├── build.gradle                      # 项目构建配置
│   ├── gradle.properties                 # Gradle属性配置
│   ├── settings.gradle                   # Gradle设置
│   ├── local.properties                  # 本地属性配置
│   ├── proguard-rules.pro               # 代码混淆规则
│   └── README.md                         # Android端说明文档
│
├── deployments/                           # 部署配置
│   ├── docker/                           # Docker配置
│   │   ├── gateway/                      # 网关容器
│   │   │   └── Dockerfile
│   │   ├── unified-connection-manager/   # 统一连接管理器容器
│   │   │   └── Dockerfile
│   │   ├── android-device-manager/       # Android设备管理容器
│   │   │   └── Dockerfile
│   │   ├── scrcpy-video-stream/          # scrcpy视频流容器
│   │   │   └── Dockerfile
│   │   ├── uiautomator2-ui-parser/       # uiautomator2解析容器
│   │   │   └── Dockerfile
│   │   └── frontend/                     # 前端容器
│   │       └── Dockerfile
│   │
│   ├── k8s/                              # Kubernetes配置
│   │   ├── namespace.yaml                # 命名空间
│   │   ├── configmaps/                   # 配置映射
│   │   ├── secrets/                      # 密钥配置
│   │   ├── deployments/                  # 部署配置
│   │   ├── services/                     # 服务配置
│   │   ├── ingress/                      # 入口配置
│   │   ├── hpa/                         # 水平扩展配置
│   │   └── monitoring/                   # 监控配置
│   │
│   ├── nginx/                           # Nginx配置
│   │   ├── nginx.conf                   # 主配置文件
│   │   └── sites-enabled/               # 虚拟主机配置
│   │
│   ├── docker-compose.yml               # Docker Compose开发环境
│   ├── docker-compose.dev.yml           # 开发环境配置
│   └── docker-compose.prod.yml          # 生产环境配置
│
├── sources/                              # 第三方源码集成和共享库
│   ├── scrcpy/                          # scrcpy源码集成
│   │   ├── server/                      # scrcpy服务端C++源码
│   │   │   ├── src/                     # 核心源码
│   │   │   ├── jni/                     # JNI接口
│   │   │   ├── build/                   # 编译输出
│   │   │   └── CMakeLists.txt           # CMake配置
│   │   ├── client/                      # scrcpy客户端源码(可选)
│   │   ├── android-integration/         # Android集成适配
│   │   │   ├── jni_wrapper.c            # JNI封装层
│   │   │   ├── android_compat.c         # Android兼容层
│   │   │   └── build_android.sh         # Android构建脚本
│   │   └── build/                       # 编译输出目录
│   │
│   ├── uiautomator2/                    # uiautomator2源码集成
│   │   ├── app/                         # uiautomator2 Android应用
│   │   │   ├── src/main/java/           # Java源码
│   │   │   ├── src/main/assets/         # 资源文件
│   │   │   ├── build.gradle             # 构建配置
│   │   │   └── proguard-rules.pro       # 混淆规则
│   │   ├── server/                      # uiautomator2服务端
│   │   │   ├── python/                  # Python服务端
│   │   │   ├── java/                    # Java工具类
│   │   │   └── build/                   # 构建输出
│   │   ├── android-integration/         # Android集成适配
│   │   │   ├── ui_tree_adapter.java     # UI树适配器
│   │   │   ├── action_adapter.java      # 操作适配器
│   │   │   └── service_wrapper.java     # 服务封装
│   │   └── build/                       # 编译输出目录
│   │
│   ├── protocol-definitions/             # 三端通信协议定义
│   │   ├── protobuf/                    # Protobuf协议定义
│   │   │   ├── device_control.proto     # 设备控制协议
│   │   │   ├── ui_interaction.proto     # UI交互协议
│   │   │   ├── video_stream.proto       # 视频流协议
│   │   │   └── system_message.proto     # 系统消息协议
│   │   ├── websocket/                   # WebSocket协议规范
│   │   │   ├── message_format.json      # 消息格式定义
│   │   │   ├── command_spec.json        # 命令规范
│   │   │   └── event_spec.json          # 事件规范
│   │   └── webrtc/                      # WebRTC信令协议
│   │       ├── signaling_spec.json      # 信令规范
│   │       ├── ice_config.json          # ICE配置
│   │       └── codec_config.json        # 编解码配置
│   │
│   └── shared-libraries/                # 共享库和工具
│       ├── android-tools/               # Android开发工具
│       │   ├── adb/                     # ADB工具
│       │   ├── aapt/                    # Android资源打包工具
│       │   └── sdk-tools/               # SDK工具集
│       ├── native-libs/                 # 原生库文件
│       │   ├── arm64-v8a/               # ARM64架构库
│       │   ├── armeabi-v7a/             # ARM32架构库
│       │   └── x86_64/                  # x86_64架构库
│       └── build-tools/                 # 构建工具
│           ├── cross-compile/           # 交叉编译工具
│           ├── cmake-toolchain/         # CMake工具链
│           └── gradle-plugins/          # Gradle插件
│
├── scripts/                             # 项目脚本
│   ├── setup/                          # 环境搭建脚本
│   │   ├── install_android_sdk.sh      # 安装Android SDK
│   │   ├── setup_docker.sh             # 设置Docker环境
│   │   ├── init_database.sh            # 初始化数据库
│   │   ├── setup_android_client.sh     # 设置Android客户端环境
│   │   └── install_build_tools.sh      # 安装构建工具
│   │
│   ├── build/                          # 构建脚本
│   │   ├── build_all.sh                # 全量构建(三端)
│   │   ├── build_backend.sh            # 后端构建
│   │   ├── build_frontend.sh           # 前端构建
│   │   ├── build_android_client.sh     # Android客户端构建
│   │   ├── build_sources.sh            # 第三方源码编译
│   │   ├── build_native_libs.sh        # 原生库编译
│   │   └── package_releases.sh         # 打包发布版本
│   │
│   ├── deploy/                         # 部署脚本
│   │   ├── deploy_dev.sh               # 开发环境部署
│   │   ├── deploy_prod.sh              # 生产环境部署
│   │   ├── deploy_android_client.sh    # Android客户端部署
│   │   ├── rollback.sh                 # 回滚脚本
│   │   └── update_devices.sh           # 批量设备更新
│   │
│   ├── android/                        # Android设备管理脚本
│   │   ├── install_client_apk.sh       # 安装客户端APK
│   │   ├── setup_root_permissions.sh   # 设置Root权限
│   │   ├── configure_selinux.sh        # 配置SELinux
│   │   ├── install_tools.sh            # 安装Android工具
│   │   ├── start_services.sh           # 启动服务
│   │   └── device_discovery.sh         # 设备发现
│   │
│   ├── testing/                        # 测试脚本
│   │   ├── test_all.sh                 # 全量测试
│   │   ├── test_integration.sh         # 集成测试
│   │   ├── test_android_client.sh      # Android客户端测试
│   │   └── performance_test.sh         # 性能测试
│   │
│   └── maintenance/                    # 维护脚本
│       ├── backup.sh                   # 数据备份
│       ├── cleanup.sh                  # 清理脚本
│       ├── health_check.sh             # 健康检查
│       ├── monitor_devices.sh          # 设备监控
│       └── update_dependencies.sh      # 依赖更新
│
├── tests/                              # 三端集成测试
│   ├── backend-tests/                  # 后端服务测试
│   │   ├── unit/                       # 单元测试
│   │   ├── integration/                # 后端集成测试
│   │   └── performance/                # 性能测试
│   ├── frontend-tests/                 # 前端测试
│   │   ├── unit/                       # 单元测试
│   │   ├── e2e/                        # 端到端测试
│   │   └── visual/                     # 视觉回归测试
│   ├── android-client-tests/           # Android客户端测试
│   │   ├── unit/                       # 单元测试
│   │   ├── instrumented/               # 仪器测试
│   │   └── ui/                         # UI测试
│   ├── three-tier-integration/         # 三端集成测试
│   │   ├── connection-tests/           # 连接测试
│   │   ├── protocol-tests/             # 协议测试
│   │   ├── video-streaming-tests/      # 视频流测试
│   │   └── ui-interaction-tests/       # UI交互测试
│   ├── performance/                    # 性能测试
│   │   ├── load-tests/                 # 负载测试
│   │   ├── stress-tests/               # 压力测试
│   │   └── benchmark/                  # 基准测试
│   └── security/                       # 安全测试
│       ├── penetration/                # 渗透测试
│       ├── vulnerability/              # 漏洞测试
│       └── compliance/                 # 合规测试
│
├── tools/                              # 开发和调试工具
│   ├── three-tier-debugger/            # 三端调试工具
│   │   ├── connection-monitor/         # 连接监控器
│   │   ├── protocol-analyzer/          # 协议分析器
│   │   └── performance-profiler/       # 性能分析器
│   ├── android-debugger/               # Android调试工具
│   │   ├── root-shell-debugger/        # Root Shell调试器
│   │   ├── ui-tree-viewer/             # UI树查看器
│   │   └── device-monitor/             # 设备监控器
│   ├── websocket-tester/               # WebSocket测试工具
│   │   ├── message-sender/             # 消息发送器
│   │   ├── protocol-validator/         # 协议验证器
│   │   └── stress-tester/              # 压力测试器
│   ├── webrtc-analyzer/                # WebRTC分析工具
│   │   ├── signaling-debugger/         # 信令调试器
│   │   ├── video-quality-analyzer/     # 视频质量分析
│   │   └── bandwidth-monitor/          # 带宽监控器
│   └── build-tools/                    # 构建工具
│       ├── dependency-manager/         # 依赖管理器
│       ├── cross-compiler/             # 交叉编译器
│       └── package-generator/          # 包生成器
│
├── .github/                            # GitHub配置
│   ├── workflows/                      # CI/CD工作流
│   │   ├── backend-ci.yml              # 后端CI
│   │   ├── frontend-ci.yml             # 前端CI
│   │   ├── android-client-ci.yml       # Android客户端CI
│   │   ├── three-tier-integration.yml  # 三端集成测试
│   │   ├── docker-build.yml            # Docker构建
│   │   └── k8s-deploy.yml              # Kubernetes部署
│   │
│   ├── ISSUE_TEMPLATE/                 # Issue模板
│   └── PULL_REQUEST_TEMPLATE.md        # PR模板
│
├── .gitignore                          # Git忽略文件
├── .env.example                        # 环境变量示例
├── docker-compose.yml                  # Docker Compose主配置
├── Makefile                           # 项目构建任务
├── package.json                       # 项目根配置
├── README.md                          # 项目说明
└── LICENSE                            # 许可证
```

## 三端架构核心特性

### 🔧 后端服务端特性
- **统一连接管理**: 单端口(8080)管理所有Android设备WebSocket连接
- **微服务架构**: 服务按需启动，支持水平扩展和负载均衡
- **双协议支持**: WebSocket控制信令 + WebRTC视频传输
- **资源监控**: 实时监控连接数、CPU、内存使用情况
- **API网关**: 统一API入口，支持认证、限流、日志记录

### 🎨 前端Web界面特性  
- **实时设备管控**: 多设备状态监控和批量操作管理
- **高质量屏幕预览**: WebRTC低延迟(<100ms)视频流播放
- **可视化UI分析**: UI树结构展示、节点属性编辑和操作录制
- **响应式设计**: 支持桌面和移动端浏览器访问
- **状态管理**: Zustand轻量级状态管理，支持持久化

### 📱 Android设备端特性
- **Root权限深度集成**: 系统级权限管理和SELinux策略控制
- **硬件级屏幕录制**: scrcpy集成，H.264硬件编码，60fps高帧率
- **Root权限UI解析**: uiautomator2直接以Root权限运行，系统级UI树解析，操作准确率>98%
- **网络通信优化**: WebSocket长连接，支持断线重连和心跳检测
- **多架构支持**: ARM64/ARM32/x86_64原生库适配

### 🌐 三端协同特性
- **统一协议标准**: Protobuf消息序列化，确保三端通信一致性
- **智能负载均衡**: 后端服务自动分配设备连接，避免单点过载
- **实时同步**: 设备状态变更实时推送到前端界面
- **故障恢复**: 支持设备断线重连、服务故障转移
- **安全传输**: TLS加密通信、JWT身份认证、CORS跨域控制

## 环境要求

### 开发环境
- **系统**: macOS/Linux + Docker Desktop
- **后端开发**: Go v1.21+, PostgreSQL 15, Redis 7
- **前端开发**: Node.js v22+ LTS, React 18, TypeScript 5+
- **Android开发**: Android SDK API 21+, NDK r25+, JDK 11+
- **构建工具**: CMake 3.20+, Gradle 8+, Vite 4+

### 生产环境
- **容器编排**: Kubernetes v1.21+, Docker v20.10+
- **硬件要求**: CPU 8核心+, 内存 16GB+, 存储 200GB+
- **网络要求**: 带宽 100Mbps+, 延迟 <50ms
- **Android设备**: Root权限, Android 5.0+(API 21+)
- **监控系统**: Prometheus + Grafana, ELK Stack

## 三端开发快速开始

### 1. 环境搭建
```bash
# 克隆项目
git clone <repository-url>
cd knight_temples

# 搭建三端开发环境
make setup-all          # 搭建所有三端环境
make setup-backend      # 搭建Go后端环境
make setup-frontend     # 搭建React前端环境  
make setup-android      # 搭建Android客户端环境
```

### 2. 启动开发环境
```bash
# 启动所有服务
make dev                # 启动后端+前端+数据库服务

# 分别启动各端
make dev-backend        # 启动Go后端服务(热重载)
make dev-frontend       # 启动React前端(热重载)
make build-android      # 构建Android客户端APK
make install-android    # 安装Android客户端到设备
```

### 3. 测试和构建
```bash
# 运行三端测试
make test-all           # 运行所有测试
make test-integration   # 运行三端集成测试

# 构建发布版本
make build-all          # 构建所有三端
make package-release    # 打包发布版本
```

### 4. 访问应用
- **前端Web界面**: http://localhost:3000
- **后端API网关**: http://localhost:8000  
- **WebSocket连接**: ws://localhost:8080
- **Android客户端**: 通过ADB安装APK到Root设备
- **监控面板**: http://localhost:9090 (Prometheus)

## 开发优先级和里程碑

### 阶段一：基础架构(1-2周)
- [ ] 创建三端基础项目结构
- [ ] 搭建开发环境和构建工具链
- [ ] 实现基础的WebSocket连接管理
- [ ] 开发简单的Android客户端Root权限检测

### 阶段二：核心通信(2-3周) 
- [ ] 实现三端WebSocket通信协议
- [ ] 集成scrcpy视频流传输
- [ ] 开发前端设备管理界面
- [ ] 实现Android客户端服务发现

### 阶段三：UI解析和操作(3-4周)
- [ ] 集成uiautomator2 UI解析功能
- [ ] 开发前端UI树可视化组件
- [ ] 实现Android端精确UI操作
- [ ] 添加操作录制和回放功能

### 阶段四：优化和部署(2-3周)
- [ ] 性能优化和压力测试
- [ ] 完善监控和日志系统
- [ ] Docker和Kubernetes部署
- [ ] 文档完善和用户指南

这个三端架构支持Android Root设备UI分析平台的完整开发和部署需求，通过统一WebSocket连接管理和双协议通信机制，实现高效的资源利用和低延迟通信。前端Web界面提供可视化操作，Android客户端提供Root级别的设备控制能力，后端服务提供稳定的连接管理和数据处理。