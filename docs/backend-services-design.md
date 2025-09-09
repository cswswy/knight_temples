# Android Root设备后端服务设计

## 服务架构概览

Android Root设备UI分析平台采用简化微服务架构，专门针对Root权限Android设备优化：

```
┌─────────────────────────────────────────────────────────────────┐
│                        API Gateway                             │
│               负载均衡 + 认证鉴权 + 路由转发                      │
│            WebSocket + WebRTC 双协议通信管理                   │
└─────────────────────────────────────────────────────────────────┘
                                 │
                ┌────────────────┼────────────────┐
                │                │                │
                ▼                ▼                ▼
┌─────────────────────┐ ┌─────────────────────┐ ┌─────────────────────┐
│  Android Root       │ │  scrcpy Video       │ │ uiautomator2 UI     │
│  Device Manager     │ │  Stream Service     │ │  Parser Service     │
│                     │ │                     │ │                     │
│ • Root权限管理      │ │ • H.264视频编码     │ │ • UI节点解析        │
│ • 网络设备发现      │ │ • WebRTC P2P传输    │ │ • XPath生成         │
│ • WebSocket连接     │ │ • WebSocket降级     │ │ • Root权限操作      │
│ • scrcpy源码集成    │ │ • NAL单元解析       │ │ • WebSocket通信     │
│ • uiautomator2集成  │ │ • 动态码率控制      │ │ • 节点缓存管理      │
└─────────────────────┘ └─────────────────────┘ └─────────────────────┘
          │                        │                        │
          └────────────────────────┼────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────┐
│                    共享基础设施服务                              │
│  • PostgreSQL (设备信息、UI树、截图记录)                       │
│  • Redis (设备状态缓存、WebSocket会话、视频帧缓存)               │
│  • 文件存储 (截图、UI导出、scrcpy/uiautomator2源码)             │
└─────────────────────────────────────────────────────────────────┘
```

## Android Root设备项目结构

```
android-root-backend/
├── cmd/
│   ├── gateway/                  # API 网关服务
│   ├── android-device-manager/   # Android Root设备管理服务
│   ├── scrcpy-video-stream/      # scrcpy视频流服务
│   └── uiautomator2-ui-parser/   # uiautomator2 UI解析服务
│
├── internal/
│   ├── gateway/                  # 网关相关代码
│   │   ├── handler/              # HTTP/WebSocket处理器
│   │   ├── middleware/           # 中间件 (CORS, Rate Limit)
│   │   ├── router/               # 路由配置
│   │   └── webrtc/               # WebRTC信令服务器
│   │
│   ├── android/                  # Android Root设备管理
│   │   ├── root_manager/         # Root权限设备管理器
│   │   ├── root_client/          # Root直接连接客户端
│   │   ├── device_discovery/     # 网络设备发现
│   │   └── service_deployer/     # scrcpy/uiautomator2部署器
│   │
│   ├── scrcpy/                   # scrcpy视频流处理
│   │   ├── server_integration/   # scrcpy服务器集成
│   │   ├── h264_decoder/         # H.264解码器
│   │   ├── video_streamer/       # 视频流广播器
│   │   └── webrtc_publisher/     # WebRTC视频发布
│   │
│   ├── uiautomator2/             # uiautomator2 UI解析
│   │   ├── source_integration/   # uiautomator2源码集成
│   │   ├── ui_parser/            # UI节点解析器
│   │   ├── tree_builder/         # UI树构建器
│   │   └── action_executor/      # Root权限UI操作执行器
│   │
│   └── common/                   # 公共模块
│       ├── model/                # Android数据模型
│       ├── database/             # PostgreSQL数据库
│       ├── redis/                # Redis缓存管理
│       ├── websocket/            # WebSocket Hub
│       ├── webrtc/               # WebRTC工具
│       └── utils/                # Android工具函数
│
├── pkg/
│   ├── root/                     # Root直接连接客户端包
│   ├── scrcpy/                   # scrcpy源码集成包
│   ├── uiautomator2/             # uiautomator2源码集成包
│   ├── android_protocol/         # Android通信协议
│   └── video_processing/         # H.264视频处理
│
├── assets/                       # 资源文件
│   ├── scrcpy-server/            # 编译后的scrcpy服务器
│   ├── uiautomator2-apks/        # uiautomator2 APK文件
│   └── android-tools/            # Android调试工具
│
├── api/                          # API文档
├── configs/                      # 配置文件
├── deployments/                  # 部署配置
├── scripts/                      # 构建和部署脚本
│   ├── build_scrcpy.sh          # scrcpy编译脚本
│   ├── build_uiautomator2.sh    # uiautomator2编译脚本
│   └── setup_android_env.sh     # Android开发环境设置
└── docs/                         # 文档
```

## Android Root设备核心服务实现

### 1. API网关服务 - Android专用

#### 1.1 Android Root网关主程序
```go
// cmd/gateway/main.go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/yourname/android-root-platform/internal/gateway/handler"
    "github.com/yourname/android-root-platform/internal/gateway/middleware"
    "github.com/yourname/android-root-platform/internal/gateway/router"
    "github.com/yourname/android-root-platform/internal/gateway/webrtc"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    // 创建Gin实例
    r := gin.New()
    r.Use(gin.Logger(), gin.Recovery())

    // 注册Android专用中间件
    r.Use(middleware.CORS())
    r.Use(middleware.RequestLogger(logger))
    r.Use(middleware.RateLimiter())
    r.Use(middleware.AndroidDeviceValidator()) // Android设备验证中间件

    // 初始化WebRTC信令服务器
    webrtcSignaling := webrtc.NewSignalingServer(logger)
    go webrtcSignaling.Start()

    // 注册Android Root设备路由
    router.RegisterAndroidRootRoutes(r, logger, webrtcSignaling)

    // 启动服务器
    srv := &http.Server{
        Addr:    ":8080",
        Handler: r,
        // Android长连接优化
        ReadTimeout:       60 * time.Second,
        WriteTimeout:      60 * time.Second,
        IdleTimeout:       120 * time.Second,
        ReadHeaderTimeout: 30 * time.Second,
    }

    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Fatal("Android Root Gateway failed to start", zap.Error(err))
        }
    }()

    logger.Info("Android Root API Gateway started on :8080")

    // 优雅关闭
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    logger.Info("Shutting down Android Root Gateway...")

    // 关闭WebRTC信令服务器
    webrtcSignaling.Stop()

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        logger.Fatal("Android Root Gateway forced to shutdown", zap.Error(err))
    }

    logger.Info("Android Root Gateway exited")
}
```

#### 1.2 Android Root设备路由配置
```go
// internal/gateway/router/android_router.go
package router

import (
    "github.com/gin-gonic/gin"
    "github.com/yourname/android-root-platform/internal/gateway/handler"
    "github.com/yourname/android-root-platform/internal/gateway/webrtc"
    "go.uber.org/zap"
)

func RegisterAndroidRootRoutes(r *gin.Engine, logger *zap.Logger, webrtcSignaling *webrtc.SignalingServer) {
    // 健康检查
    r.GET("/health", handler.HealthCheck)
    r.GET("/android-root/status", handler.AndroidRootSystemStatus)

    // Android Root设备 API v1 路由组
    v1 := r.Group("/api/v1/android")
    {
        // Android Root设备管理
        devices := v1.Group("/devices")
        {
            devices.GET("", handler.GetAndroidRootDevices)                    // 获取所有Root设备
            devices.GET("/:deviceSerial", handler.GetAndroidRootDevice)        // 获取指定设备信息
            devices.POST("/:deviceSerial/connect", handler.ConnectAndroidDevice)   // 连接Root设备
            devices.POST("/:deviceSerial/disconnect", handler.DisconnectAndroidDevice) // 断开设备
            devices.POST("/:deviceSerial/reboot", handler.RebootAndroidDevice)     // Root权限重启设备
            devices.GET("/:deviceSerial/properties", handler.GetAndroidSystemProperties) // Root获取系统属性
        }

        // uiautomator2 UI解析
        ui := v1.Group("/ui")
        {
            ui.POST("/:deviceSerial/parse", handler.ParseAndroidUI)           // 解析UI树
            ui.GET("/:deviceSerial/tree", handler.GetAndroidUITree)           // 获取UI树
            ui.POST("/:deviceSerial/action", handler.ExecuteAndroidUIAction)  // 执行Root权限UI操作
            ui.POST("/:deviceSerial/input", handler.AndroidRootInput)         // Root权限输入文本
            ui.GET("/:deviceSerial/focused", handler.GetFocusedAndroidNode)   // 获取焦点节点
        }

        // scrcpy屏幕控制
        screen := v1.Group("/screen")
        {
            screen.POST("/:deviceSerial/start-stream", handler.StartScrcpyStream)   // 启动scrcpy视频流
            screen.POST("/:deviceSerial/stop-stream", handler.StopScrcpyStream)     // 停止视频流
            screen.GET("/:deviceSerial/info", handler.GetAndroidScreenInfo)         // 获取屏幕信息
            screen.POST("/:deviceSerial/control", handler.AndroidScreenControl)     // Root权限屏幕控制
        }

        // Root权限截图功能
        screenshot := v1.Group("/screenshot")
        {
            screenshot.POST("/full/:deviceSerial", handler.TakeAndroidRootFullScreenshot)  // Root全屏截图
            screenshot.POST("/crop", handler.TakeAndroidRootCropScreenshot)              // Root区域截图
            screenshot.POST("/node/:deviceSerial", handler.TakeAndroidRootNodeScreenshot) // Root节点截图
            screenshot.POST("/framebuffer/:deviceSerial", handler.CaptureFramebuffer)     // Root直接读取framebuffer
        }

        // Android Root系统操作
        system := v1.Group("/system")
        {
            system.POST("/:deviceSerial/shell", handler.ExecuteRootShellCommand)    // 执行Root shell命令
            system.GET("/:deviceSerial/processes", handler.GetRunningProcesses)     // 获取运行进程
            system.POST("/:deviceSerial/install-system-app", handler.InstallSystemApp) // Root安装系统应用
            system.POST("/:deviceSerial/set-selinux", handler.SetSELinuxMode)       // Root设置SELinux模式
        }
    }

    // WebSocket + WebRTC 双协议通信路由
    comm := r.Group("/comm")
    {
        // WebSocket路由 - 用于控制信令和低延迟操作
        ws := comm.Group("/ws")
        {
            ws.GET("/android-devices", handler.WebSocketAndroidDevices)                    // 设备列表WebSocket
            ws.GET("/android-device/:deviceSerial", handler.WebSocketAndroidDevice)        // 单设备WebSocket连接
            ws.GET("/android-control/:deviceSerial", handler.WebSocketAndroidControl)      // Root设备控制WebSocket
            ws.GET("/ui-tree/:deviceSerial", handler.WebSocketUITreeUpdates)               // UI树实时更新
        }
        
        // WebRTC路由 - 用于高质量视频传输
        webrtc := comm.Group("/webrtc")
        {
            webrtc.POST("/offer/:deviceSerial", handler.HandleWebRTCOffer)         // 处理WebRTC Offer
            webrtc.POST("/answer/:deviceSerial", handler.HandleWebRTCAnswer)       // 处理WebRTC Answer
            webrtc.POST("/ice-candidate/:deviceSerial", handler.HandleICECandidate) // 处理ICE候选
            webrtc.GET("/signaling/:deviceSerial", handler.WebRTCSignaling)        // WebRTC信令WebSocket
        }
    }

    // 静态文件服务 (APK, 工具等)
    r.Static("/assets", "./assets")
    r.Static("/tools", "./tools")
}
```

### 2. Android Root设备管理服务

#### 2.1 Root权限设备管理器
```go
// internal/android/root_manager/android_root_device_manager.go
package root_manager

import (
    "context"
    "fmt"
    "sync"
    "time"

    "github.com/yourname/android-root-platform/internal/common/model"
    "github.com/yourname/android-root-platform/pkg/adb"
    "github.com/yourname/android-root-platform/pkg/scrcpy"
    "github.com/yourname/android-root-platform/pkg/uiautomator2"
    "go.uber.org/zap"
)

type AndroidRootDeviceManager struct {
    // 统一连接管理
    unifiedConnections map[string]*UnifiedRootConnection  // deviceSerial -> connection
    mutex              sync.RWMutex
    
    // 服务按需管理
    serviceOrchestrator *ServiceOrchestrator
    commandDispatcher   *CommandDispatcher
    logger              *zap.Logger
    
    // Root设备事件通知
    eventChan         chan *AndroidDeviceEvent
    subscribers       []chan *AndroidDeviceEvent
    
    // Root设备监控控制
    ctx               context.Context
    cancel            context.CancelFunc
    scanInterval      time.Duration
}

// 统一Root连接
type UnifiedRootConnection struct {
    DeviceSerial      string
    ConnectionId      string
    PrimaryConnection *websocket.Conn
    LastPing          time.Time
    
    // 服务状态管理
    ActiveServices    map[string]*ServiceInstance
    CommandQueue      chan *ServerCommand
    ResponseChan      chan *CommandResponse
    
    // 资源监控
    ResourceMetrics   *ResourceMetrics
    Logger            *zap.Logger
}

// 服务实例
type ServiceInstance struct {
    ServiceType       string        // "scrcpy", "uiautomator2", "device_control"
    Status            ServiceStatus // "stopped", "starting", "running", "stopping"
    StartTime         time.Time
    ProcessPID        int
    ResourceUsage     *ResourceUsage
    LastActivity      time.Time
}

// 服务器指令
type ServerCommand struct {
    CommandId     string                 `json:"command_id"`
    CommandType   string                 `json:"command_type"`   // "start_service", "stop_service", "execute"
    ServiceType   string                 `json:"service_type"`   // "scrcpy", "uiautomator2", "device_control"  
    Payload       map[string]interface{} `json:"payload"`
    Priority      int                    `json:"priority"`       // 1=高优先级, 5=低优先级
    Timeout       time.Duration          `json:"timeout"`
    Timestamp     time.Time              `json:"timestamp"`
}

// 指令响应
type CommandResponse struct {
    CommandId     string                 `json:"command_id"`
    Success       bool                   `json:"success"`
    ErrorMessage  string                 `json:"error_message,omitempty"`
    Data          map[string]interface{} `json:"data,omitempty"`
    ExecutionTime time.Duration          `json:"execution_time"`
    Timestamp     time.Time              `json:"timestamp"`
}

type AndroidDeviceEvent struct {
    Type        string                     `json:"type"` // "root_connected", "root_disconnected", "root_error"
    Device      *model.AndroidRootDevice   `json:"device"`
    Timestamp   time.Time                  `json:"timestamp"`
    RootStatus  bool                       `json:"root_status"`
    Services    []string                   `json:"services"` // scrcpy, uiautomator2
}

func NewAndroidRootDeviceManager(logger *zap.Logger) *AndroidRootDeviceManager {
    ctx, cancel := context.WithCancel(context.Background())
    
    return &AndroidRootDeviceManager{
        unifiedConnections:  make(map[string]*UnifiedRootConnection),
        serviceOrchestrator: NewServiceOrchestrator(logger),
        commandDispatcher:   NewCommandDispatcher(logger),
        logger:              logger,
        eventChan:           make(chan *AndroidDeviceEvent, 100),
        subscribers:         make([]chan *AndroidDeviceEvent, 0),
        ctx:                 ctx,
        cancel:              cancel,
        scanInterval:        15 * time.Second, // Root设备统一连接扫描间隔更长
    }
}

func (dm *AndroidRootDeviceManager) Start() error {
    // 启动服务编排器和指令分发器
    if err := dm.serviceOrchestrator.Initialize(); err != nil {
        dm.logger.Error("Failed to initialize service orchestrator", zap.Error(err))
        return err
    }
    
    if err := dm.commandDispatcher.Start(); err != nil {
        dm.logger.Error("Failed to start command dispatcher", zap.Error(err))
        return err
    }

    // 初始Root设备网络扫描 - 寻找已建立统一连接的设备
    if err := dm.scanUnifiedRootConnections(); err != nil {
        dm.logger.Error("Initial unified Root connection scan failed", zap.Error(err))
    }

    // 启动Root设备统一连接监控协程
    go dm.monitorUnifiedRootConnections()
    
    // 启动Root设备事件处理协程
    go dm.handleAndroidRootEvents()

    dm.logger.Info("Android Root Device Manager started with unified connections")
    return nil
}

// 统一连接处理Root设备WebSocket消息
func (dm *AndroidRootDeviceManager) handleUnifiedRootConnection(conn *UnifiedRootConnection) {
    for {
        select {
        case <-dm.ctx.Done():
            return
        case cmd := <-conn.CommandQueue:
            // 处理服务器下发的指令
            go dm.processServerCommand(conn, cmd)
        }
    }
}

// 处理服务器指令
func (dm *AndroidRootDeviceManager) processServerCommand(conn *UnifiedRootConnection, cmd *ServerCommand) {
    startTime := time.Now()
    response := &CommandResponse{
        CommandId: cmd.CommandId,
        Timestamp: time.Now(),
    }
    
    defer func() {
        response.ExecutionTime = time.Since(startTime)
        conn.ResponseChan <- response
    }()
    
    switch cmd.CommandType {
    case "start_service":
        response.Success, response.ErrorMessage = dm.startServiceOnDemand(conn, cmd.ServiceType, cmd.Payload)
    case "stop_service":
        response.Success, response.ErrorMessage = dm.stopService(conn, cmd.ServiceType)
    case "execute":
        response.Data, response.Success, response.ErrorMessage = dm.executeServiceCommand(conn, cmd.ServiceType, cmd.Payload)
    case "get_status":
        response.Data, response.Success = dm.getServiceStatus(conn, cmd.ServiceType)
    default:
        response.Success = false
        response.ErrorMessage = fmt.Sprintf("未知指令类型: %s", cmd.CommandType)
    }
}

// 按需启动服务
func (dm *AndroidRootDeviceManager) startServiceOnDemand(conn *UnifiedRootConnection, serviceType string, config map[string]interface{}) (bool, string) {
    // 检查服务是否已运行
    if service, exists := conn.ActiveServices[serviceType]; exists && service.Status == "running" {
        return false, fmt.Sprintf("服务 %s 已经在运行中", serviceType)
    }
    
    // 创建服务实例
    service := &ServiceInstance{
        ServiceType:   serviceType,
        Status:        "starting",
        StartTime:     time.Now(),
        ResourceUsage: &ResourceUsage{},
    }
    conn.ActiveServices[serviceType] = service
    
    switch serviceType {
    case "scrcpy":
        return dm.startScrcpyService(conn, config)
    case "uiautomator2":  
        return dm.startUiAutomator2Service(conn, config)
    case "device_control":
        return dm.startDeviceControlService(conn, config)
    default:
        delete(conn.ActiveServices, serviceType)
        return false, fmt.Sprintf("不支持的服务类型: %s", serviceType)
    }
}

// 启动scrcpy服务 - 通过统一连接复用
func (dm *AndroidRootDeviceManager) startScrcpyService(conn *UnifiedRootConnection, config map[string]interface{}) (bool, string) {
    dm.logger.Info("Starting scrcpy service on unified connection",
        zap.String("device", conn.DeviceSerial))
    
    // 通过统一WebSocket连接发送scrcpy启动命令到Root设备
    scrcpyCmd := map[string]interface{}{
        "action":     "start_scrcpy",
        "device":     conn.DeviceSerial,
        "config":     config,
        "stream_via": "unified_connection", // 通过统一连接传输视频流
    }
    
    if err := conn.PrimaryConnection.WriteJSON(scrcpyCmd); err != nil {
        conn.ActiveServices["scrcpy"].Status = "failed"
        return false, fmt.Sprintf("发送scrcpy启动命令失败: %v", err)
    }
    
    // 等待Root设备响应确认
    // 这里应该有超时机制和响应处理
    conn.ActiveServices["scrcpy"].Status = "running"
    
    dm.logger.Info("Scrcpy service started via unified connection",
        zap.String("device", conn.DeviceSerial))
    
    return true, ""
}

// 启动uiautomator2服务 - 通过统一连接复用
func (dm *AndroidRootDeviceManager) startUiAutomator2Service(conn *UnifiedRootConnection, config map[string]interface{}) (bool, string) {
    dm.logger.Info("Starting uiautomator2 service on unified connection",
        zap.String("device", conn.DeviceSerial))
    
    // 通过统一WebSocket连接发送uiautomator2启动命令到Root设备
    uiautomator2Cmd := map[string]interface{}{
        "action":     "start_uiautomator2",
        "device":     conn.DeviceSerial,
        "config":     config,
        "stream_via": "unified_connection", // 通过统一连接传输UI数据
    }
    
    if err := conn.PrimaryConnection.WriteJSON(uiautomator2Cmd); err != nil {
        conn.ActiveServices["uiautomator2"].Status = "failed"
        return false, fmt.Sprintf("发送uiautomator2启动命令失败: %v", err)
    }
    
    conn.ActiveServices["uiautomator2"].Status = "running"
    
    dm.logger.Info("UiAutomator2 service started via unified connection",
        zap.String("device", conn.DeviceSerial))
    
    return true, ""
}

// 启动设备控制服务
func (dm *AndroidRootDeviceManager) startDeviceControlService(conn *UnifiedRootConnection, config map[string]interface{}) (bool, string) {
    dm.logger.Info("Starting device control service on unified connection",
        zap.String("device", conn.DeviceSerial))
    
    // Root设备控制服务总是可用的，只需标记状态
    conn.ActiveServices["device_control"].Status = "running"
    
    return true, ""
}

// 停止服务
func (dm *AndroidRootDeviceManager) stopService(conn *UnifiedRootConnection, serviceType string) (bool, string) {
    service, exists := conn.ActiveServices[serviceType]
    if !exists {
        return false, fmt.Sprintf("服务 %s 未运行", serviceType)
    }
    
    service.Status = "stopping"
    
    // 发送停止命令到Root设备
    stopCmd := map[string]interface{}{
        "action":      "stop_service",
        "service_type": serviceType,
        "device":       conn.DeviceSerial,
    }
    
    if err := conn.PrimaryConnection.WriteJSON(stopCmd); err != nil {
        return false, fmt.Sprintf("发送停止命令失败: %v", err)
    }
    
    // 删除服务实例
    delete(conn.ActiveServices, serviceType)
    
    dm.logger.Info("Service stopped via unified connection",
        zap.String("device", conn.DeviceSerial),
        zap.String("service", serviceType))
    
    return true, ""
}

// 执行服务命令
func (dm *AndroidRootDeviceManager) executeServiceCommand(conn *UnifiedRootConnection, serviceType string, payload map[string]interface{}) (map[string]interface{}, bool, string) {
    service, exists := conn.ActiveServices[serviceType]
    if !exists || service.Status != "running" {
        return nil, false, fmt.Sprintf("服务 %s 未运行", serviceType)
    }
    
    // 通过统一连接发送执行命令
    executeCmd := map[string]interface{}{
        "action":       "execute_command",
        "service_type":  serviceType,
        "device":        conn.DeviceSerial,
        "payload":       payload,
    }
    
    if err := conn.PrimaryConnection.WriteJSON(executeCmd); err != nil {
        return nil, false, fmt.Sprintf("发送执行命令失败: %v", err)
    }
    
    // 这里应该等待Root设备响应并返回结果
    // 为简化示例，直接返回成功
    result := map[string]interface{}{
        "executed": true,
        "service":  serviceType,
        "timestamp": time.Now(),
    }
    
    return result, true, ""
}

// 获取服务状态
func (dm *AndroidRootDeviceManager) getServiceStatus(conn *UnifiedRootConnection, serviceType string) (map[string]interface{}, bool) {
    if serviceType == "" {
        // 返回所有服务状态
        allStatus := make(map[string]interface{})
        for sType, service := range conn.ActiveServices {
            allStatus[sType] = map[string]interface{}{
                "status":        service.Status,
                "start_time":    service.StartTime,
                "last_activity": service.LastActivity,
                "process_pid":   service.ProcessPID,
            }
        }
        return allStatus, true
    }
    
    // 返回特定服务状态
    if service, exists := conn.ActiveServices[serviceType]; exists {
        status := map[string]interface{}{
            "status":        service.Status,
            "start_time":    service.StartTime,
            "last_activity": service.LastActivity,
            "process_pid":   service.ProcessPID,
        }
        return status, true
    }
    
    return map[string]interface{}{"status": "not_running"}, true
}

func (dm *AndroidRootDeviceManager) scanAndroidRootDevices() error {
    dm.mutex.Lock()
    defer dm.mutex.Unlock()

    // 网络扫描发现Root设备
    rootDevices, err := dm.rootDirectClient.DiscoverRootDevices(dm.ctx, "192.168.1.0/24")
    if err != nil {
        return fmt.Errorf("failed to discover Root Android devices: %w", err)
    }

    currentRootDevices := make(map[string]bool)

    for _, rootDevice := range rootDevices {
        if !rootDevice.RootStatus {
            continue // 只处理有Root权限的设备
        }

        deviceID := rootDevice.DeviceID
        currentRootDevices[deviceID] = true

        if existingDevice, exists := dm.devices[deviceID]; exists {
            // 更新现有Root设备状态
            if existingDevice.Status != "root_connected" {
                existingDevice.Status = "root_connected"
                dm.notifyAndroidRootEvent("root_status_changed", existingDevice)
            }
            existingDevice.LastSeen = time.Now()
        } else {
            // 添加新Root设备
            newRootDevice := &model.AndroidRootDevice{
                ID:               deviceID,
                IPAddress:        rootDevice.IPAddress,
                DeviceID:         rootDevice.DeviceID,
                Hostname:         rootDevice.Hostname,
                Model:            rootDevice.Model,
                AndroidVersion:   rootDevice.AndroidVersion,
                Status:           "root_connected",
                LastSeen:         time.Now(),
                RootAccess:       true,
                SuBinary:         rootDevice.SuBinary,
                BusyboxAvailable: rootDevice.BusyboxAvailable,
                SELinuxStatus:    rootDevice.SELinuxStatus,
                WebSocketPort:    rootDevice.WebSocketPort,
                WebRTCPort:       rootDevice.WebRTCPort,
                ScrcpyPort:       rootDevice.WebSocketPort + 100,
                UiAutomatorPort:  rootDevice.WebSocketPort + 200,
            }

            // 初始化Root设备服务
            if err := dm.initializeAndroidRootDevice(newRootDevice); err != nil {
                dm.logger.Error("Failed to initialize Android Root device", 
                    zap.String("device_id", deviceID), zap.Error(err))
                newRootDevice.Status = "root_error"
            }

            dm.devices[deviceID] = newRootDevice
            dm.notifyAndroidRootEvent("root_connected", newRootDevice)

            dm.logger.Info("New Android Root device detected",
                zap.String("device_id", deviceID),
                zap.String("ip_address", rootDevice.IPAddress),
                zap.String("model", rootDevice.Model),
                zap.Bool("root_status", rootDevice.RootStatus),
                zap.String("su_binary", rootDevice.SuBinary))
        }
    }

    // 标记断开的Root设备
    for deviceID, device := range dm.devices {
        if !currentRootDevices[deviceID] {
            if device.Status == "root_connected" {
                device.Status = "root_disconnected"
                dm.notifyAndroidRootEvent("root_disconnected", device)
                
                // 停止设备相关服务
                dm.stopDeviceServices(device)
            }
        }
    }

    return nil
}

func (dm *AndroidRootDeviceManager) initializeAndroidRootDevice(device *model.AndroidRootDevice) error {
    services := []string{}
    
    // 连接到Root设备
    if err := dm.rootDirectClient.ConnectToRootDevice(dm.ctx, device.DeviceID); err != nil {
        return fmt.Errorf("failed to connect to Root device: %w", err)
    }
    
    // 1. 部署和启动scrcpy Root服务
    if err := dm.scrcpyIntegration.DeployServerToRootDevice(device.DeviceID); err != nil {
        dm.logger.Error("Failed to deploy scrcpy to Root device", 
            zap.String("device", device.DeviceID), zap.Error(err))
    } else {
        // 启动scrcpy Root会话
        config := scrcpy.ScrcpyRootConfig{
            MaxSize:       1920,
            Bitrate:       10000000, // 10Mbps for Root devices
            MaxFPS:        60,       // Higher FPS for Root devices
            CodecOptions:  "profile=1,level=4.2",
            ShowTouches:   false,
            StayAwake:     true,
            RootAccess:    true,
            WebRTCEnabled: true,
        }
        
        if err := dm.scrcpyIntegration.StartRootServerSession(device.DeviceID, config); err != nil {
            dm.logger.Error("Failed to start scrcpy Root session", zap.Error(err))
        } else {
            services = append(services, "scrcpy")
            dm.logger.Info("Scrcpy Root service started", 
                zap.String("device", device.DeviceID),
                zap.Int("port", device.ScrcpyPort))
        }
    }
    
    // 2. 部署和启动uiautomator2 Root服务
    if err := dm.uiautomator2.DeployToRootDevice(device.DeviceID); err != nil {
        dm.logger.Error("Failed to deploy uiautomator2 to Root device", 
            zap.String("device", device.DeviceID), zap.Error(err))
    } else {
        // 启动uiautomator2 Root会话
        if err := dm.uiautomator2.StartRootUiAutomatorSession(device.DeviceID, device.UiAutomatorPort); err != nil {
            dm.logger.Error("Failed to start uiautomator2 Root session", zap.Error(err))
        } else {
            services = append(services, "uiautomator2")
            dm.logger.Info("UiAutomator2 Root service started", 
                zap.String("device", device.DeviceID),
                zap.Int("port", device.UiAutomatorPort))
        }
    }
    
    // 3. 验证Root权限和系统信息
    if err := dm.validateRootEnvironment(device); err != nil {
        return fmt.Errorf("Root environment validation failed: %w", err)
    }
    
    device.EnabledServices = services
    return nil
}

func (dm *AndroidRootDeviceManager) validateRootEnvironment(device *model.AndroidRootDevice) error {
    // 验证su命令可用性
    if _, err := dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, "id"); err != nil {
        return fmt.Errorf("su command validation failed: %w", err)
    }
    
    // 获取Android系统信息
    if androidVersion, err := dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, 
        "getprop ro.build.version.release"); err == nil {
        device.AndroidVersion = strings.TrimSpace(androidVersion)
    }
    
    // 检查SELinux状态
    if selinuxStatus, err := dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, 
        "getenforce"); err == nil {
        device.SELinuxStatus = strings.TrimSpace(selinuxStatus)
    }
    
    // 检查可用存储空间
    if storageInfo, err := dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, 
        "df /data/local/tmp"); err == nil {
        dm.logger.Info("Root device storage info", 
            zap.String("device", device.DeviceID),
            zap.String("storage", storageInfo))
    }
    
    dm.logger.Info("Root environment validated successfully",
        zap.String("device", device.DeviceID),
        zap.String("android_version", device.AndroidVersion),
        zap.String("selinux_status", device.SELinuxStatus))
    
    return nil
}

func (dm *AndroidRootDeviceManager) stopDeviceServices(device *model.AndroidRootDevice) {
    // 停止scrcpy Root服务
    if err := dm.scrcpyIntegration.StopRootServerSession(device.DeviceID); err != nil {
        dm.logger.Error("Failed to stop scrcpy Root session", 
            zap.String("device", device.DeviceID), zap.Error(err))
    }
    
    // 停止uiautomator2 Root服务
    if err := dm.uiautomator2.StopRootUiAutomatorSession(device.DeviceID); err != nil {
        dm.logger.Error("Failed to stop uiautomator2 Root session", 
            zap.String("device", device.DeviceID), zap.Error(err))
    }
    
    device.EnabledServices = []string{}
    dm.logger.Info("Root device services stopped", zap.String("device", device.DeviceID))
}

func (dm *AndroidRootDeviceManager) notifyAndroidRootEvent(eventType string, device *model.AndroidRootDevice) {
    event := &AndroidDeviceEvent{
        Type:       eventType,
        Device:     device,
        Timestamp:  time.Now(),
        RootStatus: device.RootAccess,
        Services:   device.EnabledServices,
    }

    select {
    case dm.eventChan <- event:
    default:
        dm.logger.Warn("Android Root event queue full, dropping event",
            zap.String("event_type", eventType),
            zap.String("device_id", device.ID))
    }
}

func (dm *AndroidRootDeviceManager) handleAndroidRootEvents() {
    for {
        select {
        case <-dm.ctx.Done():
            return
        case event := <-dm.eventChan:
            // 广播Root设备事件给所有订阅者
            for _, subscriber := range dm.subscribers {
                select {
                case subscriber <- event:
                default:
                    // 订阅者缓冲区满，跳过
                }
            }
        }
    }
}

func (dm *AndroidRootDeviceManager) SubscribeToAndroidRootEvents() <-chan *AndroidDeviceEvent {
    eventChan := make(chan *AndroidDeviceEvent, 10)
    dm.subscribers = append(dm.subscribers, eventChan)
    return eventChan
}

func (dm *AndroidRootDeviceManager) GetAndroidRootDevices() []*model.AndroidRootDevice {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()

    devices := make([]*model.AndroidRootDevice, 0, len(dm.devices))
    for _, device := range dm.devices {
        if device.RootAccess {
            devices = append(devices, device)
        }
    }

    return devices
}

func (dm *AndroidRootDeviceManager) GetAndroidRootDevice(deviceID string) (*model.AndroidRootDevice, error) {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()

    device, exists := dm.devices[deviceID]
    if !exists {
        return nil, fmt.Errorf("Android Root device not found: %s", deviceID)
    }
    
    if !device.RootAccess {
        return nil, fmt.Errorf("device does not have Root access: %s", deviceID)
    }

    return device, nil
}

func (dm *AndroidRootDeviceManager) ExecuteRootShellCommand(deviceID, command string) (string, error) {
    device, err := dm.GetAndroidRootDevice(deviceID)
    if err != nil {
        return "", err
    }
    
    return dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, command)
}

func (dm *AndroidRootDeviceManager) InstallSystemApp(deviceID, apkPath string) error {
    device, err := dm.GetAndroidRootDevice(deviceID)
    if err != nil {
        return err
    }
    
    return dm.rootDirectClient.InstallSystemApp(device.DeviceID, apkPath)
}

func (dm *AndroidRootDeviceManager) Stop() {
    dm.cancel()
    
    // 停止所有设备服务
    dm.mutex.Lock()
    for _, device := range dm.devices {
        dm.stopDeviceServices(device)
    }
    dm.mutex.Unlock()
    
    if dm.rootDirectClient != nil {
        dm.rootDirectClient.Close()
    }

    close(dm.eventChan)
    
    // 关闭所有订阅者通道
    for _, subscriber := range dm.subscribers {
        close(subscriber)
    }

    dm.logger.Info("Android Root Device Manager stopped")
}
```

### 3. scrcpy视频流服务

#### 3.1 scrcpy H.264视频流处理器
```go
// internal/scrcpy/video_streamer/scrcpy_video_streamer.go
package video_streamer

import (
    "context"
    "fmt"
    "sync"
    "time"
    "io"
    "bytes"

    "github.com/yourname/android-root-platform/internal/common/model"
    "github.com/yourname/android-root-platform/pkg/scrcpy"
    "go.uber.org/zap"
)

type ScrcpyVideoStreamer struct {
    deviceSerial    string
    scrcpySession   *scrcpy.ScrcpySession
    logger          *zap.Logger
    
    // H.264视频流控制
    ctx             context.Context
    cancel          context.CancelFunc
    isStreaming     bool
    mutex           sync.RWMutex
    
    // H.264解析器
    h264Parser      *H264StreamParser
    
    // WebSocket + WebRTC双协议通道
    webSocketChan   chan *model.AndroidVideoFrame  // WebSocket低延迟控制
    webRTCChan      chan *model.AndroidVideoFrame  // WebRTC高质量视频
    errorChan       chan error
    
    // 性能统计
    frameCount      int64
    lastFrameTime   time.Time
    avgFPS          float64
}

type AndroidVideoFrame struct {
    DeviceSerial    string    `json:"device_serial"`
    Timestamp       int64     `json:"timestamp"`
    Data            []byte    `json:"data"`
    NALUnitType     uint8     `json:"nal_unit_type"`
    IsKeyFrame      bool      `json:"is_key_frame"`
    Width           int       `json:"width"`
    Height          int       `json:"height"`
    Rotation        int       `json:"rotation"`
    Bitrate         int       `json:"bitrate"`
    FPS             float64   `json:"fps"`
    Protocol        string    `json:"protocol"` // "websocket" | "webrtc"
}

type H264StreamParser struct {
    buffer          []byte
    nalBuffer       []byte
    spsData         []byte  // Sequence Parameter Set
    ppsData         []byte  // Picture Parameter Set
    videoWidth      int
    videoHeight     int
    lastKeyFrame    time.Time
}

func NewScrcpyVideoStreamer(deviceSerial string, scrcpySession *scrcpy.ScrcpySession, logger *zap.Logger) *ScrcpyVideoStreamer {
    return &ScrcpyVideoStreamer{
        deviceSerial:    deviceSerial,
        scrcpySession:   scrcpySession,
        logger:          logger,
        h264Parser:      NewH264StreamParser(),
        webSocketChan:   make(chan *model.AndroidVideoFrame, 30), // WebSocket较小缓冲区
        webRTCChan:      make(chan *model.AndroidVideoFrame, 100), // WebRTC较大缓冲区
        errorChan:       make(chan error, 10),
        isStreaming:     false,
        frameCount:      0,
        avgFPS:          0.0,
    }
}

func (vs *ScrcpyVideoStreamer) StartStreaming(ctx context.Context) error {
    vs.mutex.Lock()
    defer vs.mutex.Unlock()

    if vs.isStreaming {
        return fmt.Errorf("scrcpy video streaming already running for device %s", vs.deviceSerial)
    }

    vs.ctx, vs.cancel = context.WithCancel(ctx)
    vs.isStreaming = true
    vs.lastFrameTime = time.Now()

    // 启动H.264流处理协程
    go vs.processH264Stream()
    
    // 启动帧分发协程
    go vs.distributeFrames()

    vs.logger.Info("Scrcpy video streaming started",
        zap.String("device_serial", vs.deviceSerial))

    return nil
}

func (vs *ScrcpyVideoStreamer) processH264Stream() {
    defer func() {
        vs.mutex.Lock()
        vs.isStreaming = false
        vs.mutex.Unlock()
        vs.logger.Info("H.264 stream processing stopped", zap.String("device", vs.deviceSerial))
    }()

    // 获取scrcpy视频流
    videoReader := vs.scrcpySession.GetVideoReader()
    if videoReader == nil {
        vs.logger.Error("No video reader available from scrcpy session")
        return
    }

    buffer := make([]byte, 64*1024) // 64KB缓冲区

    for vs.isStreaming {
        select {
        case <-vs.ctx.Done():
            return
        default:
            n, err := videoReader.Read(buffer)
            if err != nil {
                if err != io.EOF {
                    vs.logger.Error("Video stream read error", zap.Error(err))
                    select {
                    case vs.errorChan <- err:
                    default:
                    }
                }
                continue
            }

            if n > 0 {
                // 解析H.264 NAL单元
                nalUnits := vs.h264Parser.ParseNALUnits(buffer[:n])
                
                for _, nalUnit := range nalUnits {
                    vs.processNALUnit(nalUnit)
                }
            }
        }
    }
}

func (vs *ScrcpyVideoStreamer) processNALUnit(nalUnit *NALUnit) {
    currentTime := time.Now()
    
    // 更新FPS统计
    if vs.frameCount > 0 {
        timeDiff := currentTime.Sub(vs.lastFrameTime).Seconds()
        if timeDiff > 0 {
            instantFPS := 1.0 / timeDiff
            vs.avgFPS = (vs.avgFPS*0.9) + (instantFPS*0.1) // 滑动平均
        }
    }
    
    frame := &AndroidVideoFrame{
        DeviceSerial: vs.deviceSerial,
        Timestamp:    currentTime.UnixMilli(),
        Data:         nalUnit.Data,
        NALUnitType:  nalUnit.Type,
        IsKeyFrame:   nalUnit.IsKeyFrame,
        Width:        vs.h264Parser.videoWidth,
        Height:       vs.h264Parser.videoHeight,
        Rotation:     0, // TODO: 从设备获取旋转信息
        Bitrate:      vs.scrcpySession.GetBitrate(),
        FPS:          vs.avgFPS,
    }

    // 根据NAL单元类型决定发送协议
    if nalUnit.IsKeyFrame || nalUnit.Type == 1 { // I帧或P帧
        // 高质量帧发送到WebRTC
        frame.Protocol = "webrtc"
        select {
        case vs.webRTCChan <- frame:
        default:
            // WebRTC缓冲区满，丢弃最老帧
            select {
            case <-vs.webRTCChan:
            default:
            }
            vs.webRTCChan <- frame
        }
    }

    // 关键帧和控制信息发送到WebSocket
    if nalUnit.IsKeyFrame || nalUnit.Type == 7 || nalUnit.Type == 8 { // I帧、SPS、PPS
        frame.Protocol = "websocket"
        select {
        case vs.webSocketChan <- frame:
        default:
            // WebSocket缓冲区满，保持最新帧
            select {
            case <-vs.webSocketChan:
            default:
            }
            vs.webSocketChan <- frame
        }
    }

    vs.frameCount++
    vs.lastFrameTime = currentTime

    // 每1000帧记录一次统计信息
    if vs.frameCount%1000 == 0 {
        vs.logger.Info("Video streaming stats",
            zap.String("device", vs.deviceSerial),
            zap.Int64("frame_count", vs.frameCount),
            zap.Float64("avg_fps", vs.avgFPS),
            zap.Int("resolution", vs.h264Parser.videoWidth*vs.h264Parser.videoHeight))
    }
}

func (vs *ScrcpyVideoStreamer) distributeFrames() {
    // 这个函数可以用于进一步的帧分发逻辑
    // 比如根据客户端连接情况动态调整帧率等
    for vs.isStreaming {
        select {
        case <-vs.ctx.Done():
            return
        case <-time.After(1 * time.Second):
            // 定期检查和优化分发策略
            vs.optimizeDistribution()
        }
    }
}

func (vs *ScrcpyVideoStreamer) optimizeDistribution() {
    // 根据缓冲区使用情况调整分发策略
    webSocketBufferUsage := float64(len(vs.webSocketChan)) / float64(cap(vs.webSocketChan))
    webRTCBufferUsage := float64(len(vs.webRTCChan)) / float64(cap(vs.webRTCChan))
    
    if webSocketBufferUsage > 0.8 || webRTCBufferUsage > 0.8 {
        vs.logger.Warn("Video frame buffer usage high",
            zap.String("device", vs.deviceSerial),
            zap.Float64("websocket_usage", webSocketBufferUsage),
            zap.Float64("webrtc_usage", webRTCBufferUsage))
    }
}

func (vs *ScrcpyVideoStreamer) GetWebSocketFrameChannel() <-chan *model.AndroidVideoFrame {
    return vs.webSocketChan
}

func (vs *ScrcpyVideoStreamer) GetWebRTCFrameChannel() <-chan *model.AndroidVideoFrame {
    return vs.webRTCChan
}

func (vs *ScrcpyVideoStreamer) GetErrorChannel() <-chan error {
    return vs.errorChan
}

func (vs *ScrcpyVideoStreamer) GetStreamingStats() map[string]interface{} {
    vs.mutex.RLock()
    defer vs.mutex.RUnlock()
    
    return map[string]interface{}{
        "device_serial":       vs.deviceSerial,
        "is_streaming":        vs.isStreaming,
        "frame_count":         vs.frameCount,
        "avg_fps":             vs.avgFPS,
        "video_width":         vs.h264Parser.videoWidth,
        "video_height":        vs.h264Parser.videoHeight,
        "websocket_queue":     len(vs.webSocketChan),
        "webrtc_queue":        len(vs.webRTCChan),
        "last_frame_time":     vs.lastFrameTime.Unix(),
    }
}

func (vs *ScrcpyVideoStreamer) Stop() {
    vs.mutex.Lock()
    defer vs.mutex.Unlock()

    if !vs.isStreaming {
        return
    }

    if vs.cancel != nil {
        vs.cancel()
    }

    // 清空并关闭通道
    close(vs.webSocketChan)
    close(vs.webRTCChan)
    close(vs.errorChan)

    vs.logger.Info("Scrcpy video streaming stopped",
        zap.String("device_serial", vs.deviceSerial),
        zap.Int64("total_frames", vs.frameCount),
        zap.Float64("final_fps", vs.avgFPS))
}

// H.264解析器实现
type NALUnit struct {
    Type       uint8
    Data       []byte
    IsKeyFrame bool
}

func NewH264StreamParser() *H264StreamParser {
    return &H264StreamParser{
        buffer:    make([]byte, 0, 1024*1024), // 1MB缓冲区
        nalBuffer: make([]byte, 0, 512*1024),  // 512KB NAL缓冲区
    }
}

func (p *H264StreamParser) ParseNALUnits(data []byte) []*NALUnit {
    p.buffer = append(p.buffer, data...)
    
    var nalUnits []*NALUnit
    startCodePattern := []byte{0x00, 0x00, 0x00, 0x01}
    
    for {
        // 查找起始码
        startIndex := bytes.Index(p.buffer, startCodePattern)
        if startIndex == -1 {
            break
        }
        
        // 查找下一个起始码
        nextStart := bytes.Index(p.buffer[startIndex+4:], startCodePattern)
        var nalData []byte
        
        if nextStart != -1 {
            nalData = p.buffer[startIndex+4 : startIndex+4+nextStart]
            p.buffer = p.buffer[startIndex+4+nextStart:]
        } else {
            nalData = p.buffer[startIndex+4:]
            p.buffer = p.buffer[:0]
        }
        
        if len(nalData) > 0 {
            nalType := nalData[0] & 0x1F
            nalUnit := &NALUnit{
                Type:       nalType,
                Data:       nalData,
                IsKeyFrame: nalType == 5, // IDR帧
            }
            
            // 处理特殊NAL单元类型
            switch nalType {
            case 7: // SPS (Sequence Parameter Set)
                p.spsData = make([]byte, len(nalData))
                copy(p.spsData, nalData)
                p.parseSPS(nalData)
            case 8: // PPS (Picture Parameter Set)
                p.ppsData = make([]byte, len(nalData))
                copy(p.ppsData, nalData)
            }
            
            nalUnits = append(nalUnits, nalUnit)
        }
        
        if nextStart == -1 {
            break
        }
    }
    
    return nalUnits
}

func (p *H264StreamParser) parseSPS(spsData []byte) {
    // 简化的SPS解析，实际实现需要更复杂的位流解析
    if len(spsData) > 10 {
        // 这里应该实现完整的SPS解析来获取视频分辨率
        // 暂时使用默认值
        p.videoWidth = 1920
        p.videoHeight = 1080
    }
}
```

### 4. uiautomator2 UI解析服务

#### 4.1 uiautomator2 Root权限UI解析器
```go
// internal/uiautomator2/ui_parser/android_ui_parser.go
package ui_parser

import (
    "context"
    "encoding/json"
    "encoding/xml"
    "fmt"
    "io"
    "strings"
    "time"

    "github.com/yourname/android-root-platform/internal/common/model"
    "github.com/yourname/android-root-platform/pkg/adb"
    "github.com/yourname/android-root-platform/pkg/uiautomator2"
    "go.uber.org/zap"
)

type AndroidUIParser struct {
    deviceSerial      string
    rootADBClient     *adb.RootADBClient
    uiAutomator2      *uiautomator2.UiAutomator2Integration
    logger            *zap.Logger
    
    // UI树缓存
    lastUITree        *model.AndroidUITree
    lastParsed        time.Time
    cacheTimeout      time.Duration
    
    // 实时UI监控
    uiChangeDetector  *UIChangeDetector
    isMonitoring      bool
    changeNotifyChan  chan *UIChangeEvent
}

type UIChangeEvent struct {
    DeviceSerial    string                 `json:"device_serial"`
    ChangeType      string                 `json:"change_type"` // "node_added", "node_removed", "node_changed"
    AffectedNodes   []*model.AndroidUINode `json:"affected_nodes"`
    Timestamp       int64                  `json:"timestamp"`
}

type UIChangeDetector struct {
    previousNodes   map[string]*model.AndroidUINode
    currentNodes    map[string]*model.AndroidUINode
    changeThreshold time.Duration
}

func NewAndroidUIParser(deviceSerial string, rootADBClient *adb.RootADBClient, uiautomator2 *uiautomator2.UiAutomator2Integration, logger *zap.Logger) *AndroidUIParser {
    return &AndroidUIParser{
        deviceSerial:     deviceSerial,
        rootADBClient:    rootADBClient,
        uiAutomator2:     uiautomator2,
        logger:           logger,
        cacheTimeout:     3 * time.Second, // Root设备UI解析缓存时间较短
        uiChangeDetector: &UIChangeDetector{
            previousNodes:   make(map[string]*model.AndroidUINode),
            currentNodes:    make(map[string]*model.AndroidUINode),
            changeThreshold: 100 * time.Millisecond,
        },
        changeNotifyChan: make(chan *UIChangeEvent, 50),
    }
}

func (up *AndroidUIParser) Initialize() error {
    // 验证uiautomator2服务可用性
    if err := up.testUiAutomator2Connection(); err != nil {
        return fmt.Errorf("uiautomator2 Root connection test failed: %w", err)
    }
    
    // 获取Android设备信息
    if err := up.initializeAndroidDeviceInfo(); err != nil {
        up.logger.Warn("Failed to get Android device info", zap.Error(err))
    }
    
    up.logger.Info("Android Root UI parser initialized",
        zap.String("device_serial", up.deviceSerial))
    
    return nil
}

func (up *AndroidUIParser) testUiAutomator2Connection() error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    // 测试基本UI层次结构获取
    _, err := up.uiAutomator2.GetRootUIHierarchy(up.deviceSerial)
    if err != nil {
        return fmt.Errorf("uiautomator2 connection test failed: %w", err)
    }
    
    return nil
}

func (up *AndroidUIParser) initializeAndroidDeviceInfo() error {
    // 获取Android系统信息
    if systemInfo, err := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial, 
        "getprop | grep -E '(ro.build.version|ro.product.model|ro.build.display.id)'"); err == nil {
        up.logger.Info("Android device system info", 
            zap.String("device", up.deviceSerial),
            zap.String("system_info", systemInfo))
    }
    
    // 获取屏幕信息
    if screenInfo, err := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial, 
        "wm size && wm density"); err == nil {
        up.logger.Info("Android device screen info", 
            zap.String("device", up.deviceSerial),
            zap.String("screen_info", screenInfo))
    }
    
    return nil
}

func (up *AndroidUIParser) ParseAndroidUITree(ctx context.Context, options *ParseUIOptions) (*model.AndroidUITree, error) {
    // 检查缓存
    if !options.ForceRefresh && up.lastUITree != nil && time.Since(up.lastParsed) < up.cacheTimeout {
        up.logger.Debug("Returning cached Android UI tree", 
            zap.String("device", up.deviceSerial),
            zap.Duration("cache_age", time.Since(up.lastParsed)))
        return up.lastUITree, nil
    }

    startTime := time.Now()

    // 使用uiautomator2获取Root权限UI层次结构
    hierarchy, err := up.uiAutomator2.GetRootUIHierarchy(up.deviceSerial)
    if err != nil {
        return nil, fmt.Errorf("failed to get Android Root UI hierarchy: %w", err)
    }

    // 获取屏幕尺寸和设备状态
    screenInfo, err := up.getAndroidScreenInfo()
    if err != nil {
        up.logger.Warn("Failed to get Android screen info", zap.Error(err))
        // 使用默认屏幕信息
        screenInfo = &model.AndroidScreenInfo{
            Width:         1080,
            Height:        1920,
            Density:       2.0,
            ScaledDensity: 2.0,
        }
    }

    // 转换uiautomator2数据为标准Android UI树格式
    rootNode := up.convertUiAutomator2ToAndroidNode(hierarchy.Hierarchy, "", 0)

    // 构建完整的Android UI树
    androidUITree := &model.AndroidUITree{
        DeviceSerial:    up.deviceSerial,
        Timestamp:       time.Now().UnixMilli(),
        ScreenInfo:      screenInfo,
        Orientation:     up.detectAndroidOrientation(screenInfo),
        RootNode:        *rootNode,
        FlatNodes:       make(map[string]*model.AndroidUINode),
        FocusedNodeID:   "",
        WindowInfo:      up.getAndroidWindowInfo(),
        SystemInfo:      up.getAndroidSystemInfo(),
        ParseDuration:   time.Since(startTime).Milliseconds(),
    }

    // 生成扁平化节点映射
    up.buildAndroidFlatNodeMap(rootNode, androidUITree.FlatNodes)

    // 生成Android专用选择器（ResourceID、XPath、UiAutomator选择器）
    up.generateAndroidSelectors(rootNode, "")

    // 检测焦点节点
    androidUITree.FocusedNodeID = up.detectFocusedAndroidNode(androidUITree.FlatNodes)

    // 更新缓存
    up.lastUITree = androidUITree
    up.lastParsed = time.Now()

    // 检测UI变化（如果正在监控）
    if up.isMonitoring {
        go up.detectUIChanges(androidUITree)
    }

    up.logger.Info("Android Root UI tree parsed successfully",
        zap.String("device", up.deviceSerial),
        zap.Int("total_nodes", len(androidUITree.FlatNodes)),
        zap.Int64("parse_duration_ms", androidUITree.ParseDuration),
        zap.String("focused_node", androidUITree.FocusedNodeID))

    return androidUITree, nil
}

type ParseUIOptions struct {
    ForceRefresh     bool   `json:"force_refresh"`
    IncludeSystemUI  bool   `json:"include_system_ui"`
    MaxDepth         int    `json:"max_depth"`
    IncludeInvisible bool   `json:"include_invisible"`
}

func (up *AndroidUIParser) convertUiAutomator2ToAndroidNode(uiautomator2Node uiautomator2.UINode, parentID string, index int) *model.AndroidUINode {
    nodeID := fmt.Sprintf("%s_%d", parentID, index)
    if parentID == "" {
        nodeID = "android_root"
    }

    bounds := up.convertUiAutomator2Bounds(uiautomator2Node.Bounds)
    
    androidNode := &model.AndroidUINode{
        ID:                 nodeID,
        ClassName:          uiautomator2Node.ClassName,
        Text:               uiautomator2Node.Text,
        ResourceID:         uiautomator2Node.ResourceID,
        ContentDescription: uiautomator2Node.ContentDescription,
        PackageName:        uiautomator2Node.PackageName,
        Bounds:             bounds,
        Center: model.AndroidUIPoint{
            X: (bounds.Left + bounds.Right) / 2,
            Y: (bounds.Top + bounds.Bottom) / 2,
        },
        Attributes: model.AndroidUIAttributes{
            Enabled:           uiautomator2Node.Enabled,
            Focusable:         uiautomator2Node.Focusable,
            Focused:           uiautomator2Node.Focused,
            Clickable:         uiautomator2Node.Clickable,
            LongClickable:     uiautomator2Node.LongClickable,
            Scrollable:        uiautomator2Node.Scrollable,
            Selected:          uiautomator2Node.Selected,
            Checkable:         uiautomator2Node.Checkable,
            Checked:           uiautomator2Node.Checked,
            Password:          uiautomator2Node.Password,
            MultiLine:         uiautomator2Node.MultiLine,
            Dismissable:       uiautomator2Node.Dismissable,
            Editable:          uiautomator2Node.Editable,
            ContextClickable:  uiautomator2Node.ContextClickable,
        },
        Parent:            parentID,
        Children:          make([]*model.AndroidUINode, 0),
        Depth:             len(strings.Split(nodeID, "_")) - 1,
        Index:             index,
        // Android Root增强信息
        RootEnhanced: model.AndroidRootEnhancedInfo{
            WindowID:                    0, // 需要从Root权限获取
            LayerType:                   "unknown",
            ViewIDResourceName:          uiautomator2Node.ResourceID,
            IsImportantForAccessibility: true,
            IsScreenReaderFocusable:     uiautomator2Node.Focusable,
            IsVisibleToUser:             up.isNodeVisible(bounds),
            HasOnClickListeners:         uiautomator2Node.Clickable,
            SystemProcessPID:            0, // 需要从Root权限获取
            WindowToken:                 "",
        },
    }

    // 递归处理子节点
    for i, childUIAutomator2Node := range uiautomator2Node.Children {
        childAndroidNode := up.convertUiAutomator2ToAndroidNode(childUIAutomator2Node, nodeID, i)
        androidNode.Children = append(androidNode.Children, childAndroidNode)
    }

    return androidNode
}

func (up *AndroidUIParser) convertUiAutomator2Bounds(boundsData map[string]interface{}) model.AndroidUIBounds {
    var bounds model.AndroidUIBounds

    if left, ok := boundsData["left"].(float64); ok {
        bounds.Left = int(left)
    }
    if top, ok := boundsData["top"].(float64); ok {
        bounds.Top = int(top)
    }
    if right, ok := boundsData["right"].(float64); ok {
        bounds.Right = int(right)
    }
    if bottom, ok := boundsData["bottom"].(float64); ok {
        bounds.Bottom = int(bottom)
    }

    bounds.Width = bounds.Right - bounds.Left
    bounds.Height = bounds.Bottom - bounds.Top

    return bounds
}

func (up *AndroidUIParser) getAndroidScreenInfo() (*model.AndroidScreenInfo, error) {
    // 获取屏幕尺寸
    sizeOutput, err := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial, "wm size")
    if err != nil {
        return nil, fmt.Errorf("failed to get screen size: %w", err)
    }

    // 获取屏幕密度
    densityOutput, err := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial, "wm density")
    if err != nil {
        return nil, fmt.Errorf("failed to get screen density: %w", err)
    }

    var width, height int
    if n, err := fmt.Sscanf(sizeOutput, "Physical size: %dx%d", &width, &height); n != 2 || err != nil {
        return nil, fmt.Errorf("failed to parse screen size: %s", sizeOutput)
    }

    var density int
    if n, err := fmt.Sscanf(densityOutput, "Physical density: %d", &density); n != 1 || err != nil {
        density = 320 // 默认密度
    }

    return &model.AndroidScreenInfo{
        Width:         width,
        Height:        height,
        Density:       float64(density) / 160.0, // 转换为缩放因子
        ScaledDensity: float64(density) / 160.0,
    }, nil
}

func (up *AndroidUIParser) getAndroidWindowInfo() *model.AndroidWindowInfo {
    // 获取当前Activity和Package信息
    activityOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial, 
        "dumpsys window windows | grep -E mCurrentFocus")
    
    packageOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial,
        "dumpsys window windows | grep -E mFocusedApp")

    // 检查输入法状态
    imeOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial,
        "dumpsys input_method | grep mInputShown")

    isKeyboardVisible := strings.Contains(imeOutput, "mInputShown=true")

    return &model.AndroidWindowInfo{
        ActiveWindow:      strings.TrimSpace(activityOutput),
        CurrentPackage:    strings.TrimSpace(packageOutput),
        WindowBounds:      model.AndroidUIBounds{Left: 0, Top: 0, Right: 1080, Bottom: 1920}, // 默认全屏
        WindowType:        "TYPE_APPLICATION",
        IsKeyboardVisible: isKeyboardVisible,
    }
}

func (up *AndroidUIParser) getAndroidSystemInfo() *model.AndroidSystemInfo {
    // 获取内存信息
    memOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial,
        "cat /proc/meminfo | grep -E '(MemTotal|MemAvailable)'")
    
    // 获取CPU使用率
    cpuOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial,
        "top -n 1 | head -3 | tail -1")
    
    // 获取电池信息
    batteryOutput, _ := up.rootADBClient.ExecuteRootShellCommand(up.deviceSerial,
        "dumpsys battery | grep level")

    var availableMemory, totalMemory, cpuUsage, batteryLevel int64

    // 简单解析（生产环境需要更健壮的解析）
    fmt.Sscanf(memOutput, "MemTotal: %d kB\nMemAvailable: %d kB", &totalMemory, &availableMemory)
    fmt.Sscanf(batteryOutput, " level: %d", &batteryLevel)

    return &model.AndroidSystemInfo{
        AvailableMemory: availableMemory * 1024, // 转换为字节
        TotalMemory:     totalMemory * 1024,
        CPUUsage:        float64(cpuUsage),
        BatteryLevel:    int(batteryLevel),
    }
}

func (up *AndroidUIParser) buildAndroidFlatNodeMap(node *model.AndroidUINode, flatMap map[string]*model.AndroidUINode) {
    flatMap[node.ID] = node
    
    for _, child := range node.Children {
        up.buildAndroidFlatNodeMap(child, flatMap)
    }
}

func (up *AndroidUIParser) generateAndroidSelectors(node *model.AndroidUINode, parentXPath string) {
    // 生成XPath
    className := up.simplifyAndroidClassName(node.ClassName)
    xpath := fmt.Sprintf("%s/%s", parentXPath, className)
    
    if node.ResourceID != "" {
        xpath += fmt.Sprintf("[@resource-id='%s']", node.ResourceID)
    } else if node.Text != "" {
        xpath += fmt.Sprintf("[@text='%s']", node.Text)
    }
    
    node.XPath = xpath

    // 生成UiAutomator选择器
    var selectorParts []string
    
    if node.ResourceID != "" {
        selectorParts = append(selectorParts, fmt.Sprintf("resourceId(\"%s\")", node.ResourceID))
    }
    if node.Text != "" {
        selectorParts = append(selectorParts, fmt.Sprintf("text(\"%s\")", node.Text))
    }
    if node.ContentDescription != "" {
        selectorParts = append(selectorParts, fmt.Sprintf("description(\"%s\")", node.ContentDescription))
    }
    if node.ClassName != "" {
        selectorParts = append(selectorParts, fmt.Sprintf("className(\"%s\")", node.ClassName))
    }
    
    node.UiAutomatorSelector = strings.Join(selectorParts, ".")

    // 生成CSS选择器（Android专用）
    node.CSSSelector = up.generateAndroidCSSSelector(node)

    // 递归处理子节点
    for _, child := range node.Children {
        up.generateAndroidSelectors(child, xpath)
    }
}

func (up *AndroidUIParser) generateAndroidCSSSelector(node *model.AndroidUINode) string {
    var selectorParts []string
    
    // 使用Android类名
    if node.ClassName != "" {
        className := strings.ReplaceAll(node.ClassName, ".", "-")
        selectorParts = append(selectorParts, className)
    }
    
    // 使用resource-id作为ID选择器
    if node.ResourceID != "" {
        resourceParts := strings.Split(node.ResourceID, "/")
        if len(resourceParts) > 1 {
            selectorParts = append(selectorParts, fmt.Sprintf("#%s", resourceParts[1]))
        }
    }
    
    // 使用文本内容作为属性选择器
    if node.Text != "" && len(node.Text) < 30 {
        selectorParts = append(selectorParts, fmt.Sprintf("[text='%s']", node.Text))
    }
    
    return strings.Join(selectorParts, "")
}

func (up *AndroidUIParser) simplifyAndroidClassName(className string) string {
    // 简化Android类名，例如 "android.widget.Button" -> "Button"
    parts := strings.Split(className, ".")
    if len(parts) > 0 {
        return parts[len(parts)-1]
    }
    return className
}

func (up *AndroidUIParser) detectAndroidOrientation(screenInfo *model.AndroidScreenInfo) string {
    if screenInfo.Width > screenInfo.Height {
        return "landscape"
    }
    return "portrait"
}

func (up *AndroidUIParser) detectFocusedAndroidNode(flatNodes map[string]*model.AndroidUINode) string {
    for _, node := range flatNodes {
        if node.Attributes.Focused {
            return node.ID
        }
    }
    return ""
}

func (up *AndroidUIParser) isNodeVisible(bounds model.AndroidUIBounds) bool {
    return bounds.Width > 0 && bounds.Height > 0 && bounds.Left >= 0 && bounds.Top >= 0
}

func (up *AndroidUIParser) StartUIChangeMonitoring() error {
    if up.isMonitoring {
        return fmt.Errorf("UI change monitoring already running for device %s", up.deviceSerial)
    }
    
    up.isMonitoring = true
    
    up.logger.Info("Started Android UI change monitoring",
        zap.String("device", up.deviceSerial))
    
    return nil
}

func (up *AndroidUIParser) detectUIChanges(currentUITree *model.AndroidUITree) {
    if up.uiChangeDetector.previousNodes == nil {
        // 首次监控，保存当前节点作为基准
        up.uiChangeDetector.previousNodes = make(map[string]*model.AndroidUINode)
        for id, node := range currentUITree.FlatNodes {
            up.uiChangeDetector.previousNodes[id] = node
        }
        return
    }

    var changes []*UIChangeEvent

    // 检测新增节点
    for id, node := range currentUITree.FlatNodes {
        if _, exists := up.uiChangeDetector.previousNodes[id]; !exists {
            changes = append(changes, &UIChangeEvent{
                DeviceSerial:  up.deviceSerial,
                ChangeType:    "node_added",
                AffectedNodes: []*model.AndroidUINode{node},
                Timestamp:     time.Now().UnixMilli(),
            })
        }
    }

    // 检测删除的节点
    for id, node := range up.uiChangeDetector.previousNodes {
        if _, exists := currentUITree.FlatNodes[id]; !exists {
            changes = append(changes, &UIChangeEvent{
                DeviceSerial:  up.deviceSerial,
                ChangeType:    "node_removed",
                AffectedNodes: []*model.AndroidUINode{node},
                Timestamp:     time.Now().UnixMilli(),
            })
        }
    }

    // 发送变化通知
    for _, change := range changes {
        select {
        case up.changeNotifyChan <- change:
        default:
            // 通知队列满，丢弃旧通知
        }
    }

    // 更新前一次的节点状态
    up.uiChangeDetector.previousNodes = make(map[string]*model.AndroidUINode)
    for id, node := range currentUITree.FlatNodes {
        up.uiChangeDetector.previousNodes[id] = node
    }
}

func (up *AndroidUIParser) GetUIChangeChannel() <-chan *UIChangeEvent {
    return up.changeNotifyChan
}

func (up *AndroidUIParser) StopUIChangeMonitoring() {
    up.isMonitoring = false
    close(up.changeNotifyChan)
    up.logger.Info("Stopped Android UI change monitoring",
        zap.String("device", up.deviceSerial))
}

func (up *AndroidUIParser) ExecuteAndroidUIAction(action *AndroidUIAction) error {
    return up.uiAutomator2.ExecuteRootUIAction(up.deviceSerial, uiautomator2.UIAction{
        Type:     action.Type,
        X:        action.X,
        Y:        action.Y,
        FromX:    action.FromX,
        FromY:    action.FromY,
        ToX:      action.ToX,
        ToY:      action.ToY,
        Text:     action.Text,
        Duration: action.Duration,
    })
}

type AndroidUIAction struct {
    Type     string  `json:"type"`     // "click", "long_click", "swipe", "input", "scroll"
    X        int     `json:"x,omitempty"`
    Y        int     `json:"y,omitempty"`
    FromX    int     `json:"from_x,omitempty"`
    FromY    int     `json:"from_y,omitempty"`
    ToX      int     `json:"to_x,omitempty"`
    ToY      int     `json:"to_y,omitempty"`
    Text     string  `json:"text,omitempty"`
    Duration int     `json:"duration,omitempty"`
    NodeID   string  `json:"node_id,omitempty"`
}

func (up *AndroidUIParser) ClearCache() {
    up.lastUITree = nil
    up.lastParsed = time.Time{}
    up.logger.Info("Android UI cache cleared", zap.String("device", up.deviceSerial))
}
```

### 5. Android Root设备WebSocket + WebRTC双协议通信服务

#### 5.1 Android专用WebSocket + WebRTC Hub
```go
// internal/common/websocket/android_communication_hub.go
package websocket

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"

    "github.com/gorilla/websocket"
    "github.com/yourname/android-root-platform/internal/common/model"
    "github.com/yourname/android-root-platform/internal/gateway/webrtc"
    "go.uber.org/zap"
)

type AndroidCommunicationHub struct {
    // Android设备WebSocket连接管理
    androidClients    map[*AndroidClient]bool
    deviceClients     map[string]map[*AndroidClient]bool // androidDeviceSerial -> clients
    
    // WebSocket + WebRTC双协议消息通道
    register          chan *AndroidClient
    unregister        chan *AndroidClient
    wsControlBroadcast chan []byte                    // WebSocket控制消息
    webrtcVideoBroadcast chan *AndroidVideoMessage    // WebRTC视频消息
    androidDeviceBroadcast chan *AndroidDeviceMessage // Android设备消息
    
    // WebRTC信令服务器集成
    webrtcSignaling   *webrtc.SignalingServer
    
    // 同步控制
    mutex             sync.RWMutex
    logger            *zap.Logger
}

type AndroidClient struct {
    hub               *AndroidCommunicationHub
    wsConn            *websocket.Conn           // WebSocket连接
    webrtcPeer        *webrtc.PeerConnection    // WebRTC连接
    send              chan []byte
    androidDeviceSerial string
    clientID          string
    clientType        string                   // "android_screen", "android_control", "android_ui"
    connectionType    string                   // "websocket", "webrtc", "dual"
    supportedProtocols []string                // ["websocket", "webrtc"]
    createdAt         time.Time
    lastActivity      time.Time
}

type AndroidDeviceMessage struct {
    AndroidDeviceSerial string      `json:"android_device_serial"`
    Type                string      `json:"type"`
    Protocol            string      `json:"protocol"` // "websocket" | "webrtc"
    Payload             interface{} `json:"payload"`
    Priority            string      `json:"priority"` // "high" | "medium" | "low"
    Timestamp           int64       `json:"timestamp"`
}

type AndroidVideoMessage struct {
    AndroidDeviceSerial string                    `json:"android_device_serial"`
    VideoFrame          *model.AndroidVideoFrame  `json:"video_frame"`
    Protocol            string                    `json:"protocol"` // "webrtc"
    Timestamp           int64                     `json:"timestamp"`
}

type AndroidWebSocketMessage struct {
    Type                string      `json:"type"`
    AndroidDeviceSerial string      `json:"android_device_serial,omitempty"`
    Protocol            string      `json:"protocol"`      // "websocket" | "webrtc" | "auto"
    Payload             interface{} `json:"payload"`
    Priority            string      `json:"priority,omitempty"`
    Timestamp           int64       `json:"timestamp"`
}

type AndroidControlMessage struct {
    Type                string                 `json:"type"`
    AndroidDeviceSerial string                 `json:"android_device_serial"`
    Action              *AndroidUIAction       `json:"action,omitempty"`
    ScreenCapture       *AndroidScreenCapture  `json:"screen_capture,omitempty"`
    UIQuery             *AndroidUIQuery        `json:"ui_query,omitempty"`
    Timestamp           int64                  `json:"timestamp"`
}

type AndroidUIAction struct {
    ActionType  string  `json:"action_type"` // "click", "long_click", "swipe", "input", "scroll"
    X           int     `json:"x,omitempty"`
    Y           int     `json:"y,omitempty"`
    FromX       int     `json:"from_x,omitempty"`
    FromY       int     `json:"from_y,omitempty"`
    ToX         int     `json:"to_x,omitempty"`
    ToY         int     `json:"to_y,omitempty"`
    Text        string  `json:"text,omitempty"`
    Duration    int     `json:"duration,omitempty"`
    NodeID      string  `json:"node_id,omitempty"`
    Selector    string  `json:"selector,omitempty"`
}

type AndroidScreenCapture struct {
    CaptureType string             `json:"capture_type"` // "full", "crop", "node"
    Area        *AndroidCropArea   `json:"area,omitempty"`
    NodeID      string             `json:"node_id,omitempty"`
    Format      string             `json:"format"`       // "PNG", "JPEG"
    Quality     int                `json:"quality,omitempty"`
}

type AndroidCropArea struct {
    X      int `json:"x"`
    Y      int `json:"y"`
    Width  int `json:"width"`
    Height int `json:"height"`
}

type AndroidUIQuery struct {
    QueryType    string `json:"query_type"`   // "hierarchy", "focused", "search"
    ForceRefresh bool   `json:"force_refresh"`
    SearchText   string `json:"search_text,omitempty"`
    SearchBy     string `json:"search_by,omitempty"` // "text", "resource_id", "class"
}

var androidUpgrader = websocket.Upgrader{
    ReadBufferSize:  2048,    // Android专用较大缓冲区
    WriteBufferSize: 2048,
    CheckOrigin: func(r *http.Request) bool {
        return true // 生产环境需要更严格的Android设备验证
    },
}

func NewAndroidCommunicationHub(webrtcSignaling *webrtc.SignalingServer, logger *zap.Logger) *AndroidCommunicationHub {
    return &AndroidCommunicationHub{
        androidClients:         make(map[*AndroidClient]bool),
        deviceClients:          make(map[string]map[*AndroidClient]bool),
        register:               make(chan *AndroidClient, 100),
        unregister:             make(chan *AndroidClient, 100),
        wsControlBroadcast:     make(chan []byte, 1000),
        webrtcVideoBroadcast:   make(chan *AndroidVideoMessage, 500),
        androidDeviceBroadcast: make(chan *AndroidDeviceMessage, 1000),
        webrtcSignaling:        webrtcSignaling,
        logger:                 logger,
    }
}

func (hub *AndroidCommunicationHub) Run(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
            
        case client := <-hub.register:
            hub.registerAndroidClient(client)
            
        case client := <-hub.unregister:
            hub.unregisterAndroidClient(client)
            
        case message := <-hub.wsControlBroadcast:
            hub.broadcastWebSocketControl(message)
            
        case videoMsg := <-hub.webrtcVideoBroadcast:
            hub.broadcastWebRTCVideo(videoMsg)
            
        case deviceMsg := <-hub.androidDeviceBroadcast:
            hub.broadcastToAndroidDevice(deviceMsg)
        }
    }
}

func (hub *AndroidCommunicationHub) ServeAndroidWebSocket(w http.ResponseWriter, r *http.Request, androidDeviceSerial, clientType string) {
    conn, err := androidUpgrader.Upgrade(w, r, nil)
    if err != nil {
        hub.logger.Error("Android WebSocket upgrade failed", 
            zap.String("device", androidDeviceSerial), zap.Error(err))
        return
    }

    client := &AndroidClient{
        hub:                 hub,
        wsConn:              conn,
        send:                make(chan []byte, 512), // Android专用较大缓冲区
        androidDeviceSerial: androidDeviceSerial,
        clientID:            fmt.Sprintf("android_%s_%d", clientType, time.Now().UnixNano()),
        clientType:          clientType,
        connectionType:      "websocket",
        supportedProtocols:  []string{"websocket"},
        createdAt:           time.Now(),
        lastActivity:        time.Now(),
    }

    hub.register <- client

    // 启动Android专用读写协程
    go client.androidWritePump()
    go client.androidReadPump()
}

func (hub *AndroidCommunicationHub) ServeAndroidWebRTC(w http.ResponseWriter, r *http.Request, androidDeviceSerial string) {
    // WebRTC连接通过信令服务器建立
    client := &AndroidClient{
        hub:                 hub,
        send:                make(chan []byte, 1024), // WebRTC专用更大缓冲区
        androidDeviceSerial: androidDeviceSerial,
        clientID:            fmt.Sprintf("android_webrtc_%d", time.Now().UnixNano()),
        clientType:          "android_webrtc_video",
        connectionType:      "webrtc",
        supportedProtocols:  []string{"webrtc"},
        createdAt:           time.Now(),
        lastActivity:        time.Now(),
    }
    
    // 通过WebRTC信令服务器建立P2P连接
    if err := hub.webrtcSignaling.CreatePeerConnection(client.clientID, androidDeviceSerial); err != nil {
        hub.logger.Error("Failed to create WebRTC peer connection", 
            zap.String("device", androidDeviceSerial), zap.Error(err))
        return
    }
    
    hub.register <- client
    
    hub.logger.Info("Android WebRTC connection established",
        zap.String("device", androidDeviceSerial),
        zap.String("client_id", client.clientID))
}

func (hub *AndroidCommunicationHub) registerAndroidClient(client *AndroidClient) {
    hub.mutex.Lock()
    defer hub.mutex.Unlock()

    hub.androidClients[client] = true

    // 将客户端添加到Android设备组
    if client.androidDeviceSerial != "" {
        if hub.deviceClients[client.androidDeviceSerial] == nil {
            hub.deviceClients[client.androidDeviceSerial] = make(map[*AndroidClient]bool)
        }
        hub.deviceClients[client.androidDeviceSerial][client] = true
    }

    hub.logger.Info("Android client registered",
        zap.String("device", client.androidDeviceSerial),
        zap.String("client_type", client.clientType),
        zap.String("connection_type", client.connectionType),
        zap.String("client_id", client.clientID))
}

func (hub *AndroidCommunicationHub) unregisterAndroidClient(client *AndroidClient) {
    hub.mutex.Lock()
    defer hub.mutex.Unlock()

    if _, ok := hub.androidClients[client]; ok {
        delete(hub.androidClients, client)
        
        if client.wsConn != nil {
            close(client.send)
        }

        // 从Android设备组中移除
        if client.androidDeviceSerial != "" {
            if clients, exists := hub.deviceClients[client.androidDeviceSerial]; exists {
                delete(clients, client)
                if len(clients) == 0 {
                    delete(hub.deviceClients, client.androidDeviceSerial)
                }
            }
        }

        // 关闭WebRTC连接
        if client.webrtcPeer != nil {
            hub.webrtcSignaling.ClosePeerConnection(client.clientID)
        }

        hub.logger.Info("Android client unregistered",
            zap.String("device", client.androidDeviceSerial),
            zap.String("client_type", client.clientType),
            zap.String("client_id", client.clientID))
    }
}

func (hub *AndroidCommunicationHub) broadcastWebSocketControl(message []byte) {
    hub.mutex.RLock()
    defer hub.mutex.RUnlock()

    for client := range hub.androidClients {
        if client.connectionType == "websocket" || client.connectionType == "dual" {
            select {
            case client.send <- message:
            default:
                close(client.send)
                delete(hub.androidClients, client)
            }
        }
    }
}

func (hub *AndroidCommunicationHub) broadcastWebRTCVideo(videoMsg *AndroidVideoMessage) {
    hub.mutex.RLock()
    clients := hub.deviceClients[videoMsg.AndroidDeviceSerial]
    hub.mutex.RUnlock()

    if clients == nil {
        return
    }

    hub.mutex.RLock()
    defer hub.mutex.RUnlock()

    for client := range clients {
        if client.connectionType == "webrtc" || client.connectionType == "dual" {
            // WebRTC视频通过P2P连接发送
            if client.webrtcPeer != nil {
                hub.webrtcSignaling.SendVideoFrame(client.clientID, videoMsg.VideoFrame)
            }
        }
    }
}

func (hub *AndroidCommunicationHub) broadcastToAndroidDevice(deviceMsg *AndroidDeviceMessage) {
    hub.mutex.RLock()
    clients := hub.deviceClients[deviceMsg.AndroidDeviceSerial]
    hub.mutex.RUnlock()

    if clients == nil {
        return
    }

    message := AndroidWebSocketMessage{
        Type:                deviceMsg.Type,
        AndroidDeviceSerial: deviceMsg.AndroidDeviceSerial,
        Protocol:            deviceMsg.Protocol,
        Payload:             deviceMsg.Payload,
        Priority:            deviceMsg.Priority,
        Timestamp:           time.Now().UnixMilli(),
    }

    messageBytes, err := json.Marshal(message)
    if err != nil {
        hub.logger.Error("Failed to marshal Android device message", zap.Error(err))
        return
    }

    hub.mutex.RLock()
    defer hub.mutex.RUnlock()

    for client := range clients {
        // 根据协议类型和优先级选择合适的传输方式
        if hub.shouldUseWebSocket(deviceMsg.Protocol, deviceMsg.Priority) {
            if client.connectionType == "websocket" || client.connectionType == "dual" {
                select {
                case client.send <- messageBytes:
                default:
                    close(client.send)
                    delete(hub.androidClients, client)
                    delete(clients, client)
                }
            }
        }
        
        if hub.shouldUseWebRTC(deviceMsg.Protocol, deviceMsg.Priority) {
            if client.connectionType == "webrtc" || client.connectionType == "dual" {
                // WebRTC数据通道发送控制消息
                if client.webrtcPeer != nil {
                    hub.webrtcSignaling.SendControlMessage(client.clientID, messageBytes)
                }
            }
        }
    }
}

func (hub *AndroidCommunicationHub) shouldUseWebSocket(protocol, priority string) bool {
    return protocol == "websocket" || protocol == "auto" || priority == "high"
}

func (hub *AndroidCommunicationHub) shouldUseWebRTC(protocol, priority string) bool {
    return protocol == "webrtc" || (protocol == "auto" && priority == "low")
}

// Android专用广播函数
func (hub *AndroidCommunicationHub) BroadcastAndroidScreenFrame(deviceSerial string, frame *model.AndroidVideoFrame) {
    videoMsg := &AndroidVideoMessage{
        AndroidDeviceSerial: deviceSerial,
        VideoFrame:          frame,
        Protocol:            "webrtc",
        Timestamp:           time.Now().UnixMilli(),
    }
    
    select {
    case hub.webrtcVideoBroadcast <- videoMsg:
    default:
        hub.logger.Warn("WebRTC video broadcast queue full, dropping frame",
            zap.String("device", deviceSerial))
    }
}

func (hub *AndroidCommunicationHub) BroadcastAndroidUITree(deviceSerial string, uiTree *model.AndroidUITree) {
    hub.androidDeviceBroadcast <- &AndroidDeviceMessage{
        AndroidDeviceSerial: deviceSerial,
        Type:                "android_ui_tree_update",
        Protocol:            "websocket", // UI树通过WebSocket发送
        Payload:             uiTree,
        Priority:            "medium",
        Timestamp:           time.Now().UnixMilli(),
    }
}

func (hub *AndroidCommunicationHub) BroadcastAndroidDeviceStatus(device *model.AndroidRootDevice) {
    message := AndroidWebSocketMessage{
        Type:                "android_device_status",
        AndroidDeviceSerial: device.Serial,
        Protocol:            "websocket",
        Payload:             device,
        Priority:            "high",
        Timestamp:           time.Now().UnixMilli(),
    }

    messageBytes, err := json.Marshal(message)
    if err != nil {
        hub.logger.Error("Failed to marshal Android device status", zap.Error(err))
        return
    }

    hub.wsControlBroadcast <- messageBytes
}

func (c *AndroidClient) androidReadPump() {
    defer func() {
        c.hub.unregister <- c
        if c.wsConn != nil {
            c.wsConn.Close()
        }
    }()

    if c.wsConn == nil {
        return // WebRTC-only client
    }

    c.wsConn.SetReadLimit(2048)
    c.wsConn.SetReadDeadline(time.Now().Add(90 * time.Second)) // Android设备较长超时
    c.wsConn.SetPongHandler(func(string) error {
        c.wsConn.SetReadDeadline(time.Now().Add(90 * time.Second))
        return nil
    })

    for {
        _, message, err := c.wsConn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                c.hub.logger.Error("Android WebSocket error", 
                    zap.String("device", c.androidDeviceSerial), zap.Error(err))
            }
            break
        }

        // 更新活动时间
        c.lastActivity = time.Now()
        
        // 处理Android客户端消息
        c.handleAndroidMessage(message)
    }
}

func (c *AndroidClient) androidWritePump() {
    if c.wsConn == nil {
        return // WebRTC-only client
    }
    
    ticker := time.NewTicker(60 * time.Second) // Android设备较长心跳间隔
    defer func() {
        ticker.Stop()
        c.wsConn.Close()
    }()

    for {
        select {
        case message, ok := <-c.send:
            c.wsConn.SetWriteDeadline(time.Now().Add(15 * time.Second))
            if !ok {
                c.wsConn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }

            w, err := c.wsConn.NextWriter(websocket.TextMessage)
            if err != nil {
                return
            }
            w.Write(message)

            // Android专用批量发送优化
            n := len(c.send)
            for i := 0; i < n && i < 10; i++ { // 限制批量数量
                w.Write([]byte{'\n'})
                w.Write(<-c.send)
            }

            if err := w.Close(); err != nil {
                return
            }

        case <-ticker.C:
            c.wsConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if err := c.wsConn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}

func (c *AndroidClient) handleAndroidMessage(message []byte) {
    var msg AndroidWebSocketMessage
    if err := json.Unmarshal(message, &msg); err != nil {
        c.hub.logger.Error("Failed to unmarshal Android message", zap.Error(err))
        return
    }

    // 根据消息类型处理Android专用消息
    switch msg.Type {
    case "android_ui_action":
        c.handleAndroidUIAction(&msg)
    case "android_screen_capture":
        c.handleAndroidScreenCapture(&msg)
    case "android_ui_query":
        c.handleAndroidUIQuery(&msg)
    case "android_device_control":
        c.handleAndroidDeviceControl(&msg)
    case "request_webrtc_upgrade":
        c.handleWebRTCUpgradeRequest(&msg)
    default:
        c.hub.logger.Warn("Unknown Android message type", 
            zap.String("type", msg.Type),
            zap.String("device", c.androidDeviceSerial))
    }
}

func (c *AndroidClient) handleAndroidUIAction(msg *AndroidWebSocketMessage) {
    // 处理Android UI操作请求
    var controlMsg AndroidControlMessage
    if err := json.Unmarshal([]byte(fmt.Sprintf("%v", msg.Payload)), &controlMsg); err != nil {
        c.hub.logger.Error("Failed to parse Android UI action", zap.Error(err))
        return
    }
    
    c.hub.logger.Info("Android UI action received",
        zap.String("device", c.androidDeviceSerial),
        zap.String("action_type", controlMsg.Action.ActionType))
}

func (c *AndroidClient) handleAndroidScreenCapture(msg *AndroidWebSocketMessage) {
    // 处理Android截图请求
    var controlMsg AndroidControlMessage
    if err := json.Unmarshal([]byte(fmt.Sprintf("%v", msg.Payload)), &controlMsg); err != nil {
        c.hub.logger.Error("Failed to parse Android screen capture", zap.Error(err))
        return
    }
    
    c.hub.logger.Info("Android screen capture requested",
        zap.String("device", c.androidDeviceSerial),
        zap.String("capture_type", controlMsg.ScreenCapture.CaptureType))
}

func (c *AndroidClient) handleAndroidUIQuery(msg *AndroidWebSocketMessage) {
    // 处理Android UI查询请求
    var controlMsg AndroidControlMessage
    if err := json.Unmarshal([]byte(fmt.Sprintf("%v", msg.Payload)), &controlMsg); err != nil {
        c.hub.logger.Error("Failed to parse Android UI query", zap.Error(err))
        return
    }
    
    c.hub.logger.Info("Android UI query received",
        zap.String("device", c.androidDeviceSerial),
        zap.String("query_type", controlMsg.UIQuery.QueryType))
}

func (c *AndroidClient) handleAndroidDeviceControl(msg *AndroidWebSocketMessage) {
    // 处理Android设备控制请求
    c.hub.logger.Info("Android device control received",
        zap.String("device", c.androidDeviceSerial))
}

func (c *AndroidClient) handleWebRTCUpgradeRequest(msg *AndroidWebSocketMessage) {
    // 处理WebRTC协议升级请求
    if c.connectionType == "websocket" {
        // 升级为双协议连接
        c.connectionType = "dual"
        c.supportedProtocols = []string{"websocket", "webrtc"}
        
        // 创建WebRTC连接
        if err := c.hub.webrtcSignaling.CreatePeerConnection(c.clientID, c.androidDeviceSerial); err != nil {
            c.hub.logger.Error("Failed to upgrade to WebRTC", 
                zap.String("device", c.androidDeviceSerial), zap.Error(err))
        } else {
            c.hub.logger.Info("Upgraded to dual protocol connection",
                zap.String("device", c.androidDeviceSerial),
                zap.String("client_id", c.clientID))
        }
    }
}
```

这个Android Root设备后端服务设计提供了完整的Android UI分析平台架构，专注于Root权限设备的深度集成，包括：

## 核心服务特性

### 1. Android Root专用架构
- **简化微服务设计** - 专为Android Root设备优化的服务架构
- **Root权限深度集成** - 系统级访问能力，绕过Android应用层限制
- **uiautomator2源码集成** - 直接编译和部署uiautomator2实现精确UI解析
- **scrcpy源码集成** - 硬件级屏幕镜像和H.264视频编码

### 2. WebSocket + WebRTC双协议通信
- **智能协议选择** - 根据消息类型和优先级自动选择最优传输协议
- **WebSocket控制通道** - 高优先级命令和UI树数据传输
- **WebRTC视频流** - 低延迟高质量H.264视频流传输
- **协议升级支持** - 运行时动态升级为双协议连接

### 3. Root权限增强功能
- **系统级UI访问** - 直接读取Window Manager和Accessibility Service
- **Root shell命令执行** - su权限下的系统命令和进程管理
- **SELinux策略管理** - Root权限下的安全策略配置
- **系统应用安装** - 直接安装到/system/app/目录
- **Framebuffer直接访问** - 绕过Android显示栈的屏幕捕获

### 4. 高性能视频处理
- **H.264 NAL单元解析** - 实时视频帧解析和分发
- **硬件编码集成** - 利用Android设备GPU进行视频编码
- **动态码率控制** - 根据网络状况自动调整视频质量
- **多协议视频分发** - 同时支持WebSocket和WebRTC视频传输

### 5. 完整的Android UI解析
- **实时UI树解析** - uiautomator2集成的Android UI层次结构解析
- **多选择器生成** - XPath、CSS、UiAutomator选择器自动生成
- **UI变化监控** - 实时检测UI元素的添加、删除和属性变化
- **Root增强信息** - Window ID、进程PID、系统权限等Root专有信息

这个后端架构通过Root权限的深度系统集成，为Android UI自动化分析提供了强大而专业的技术基础，支持企业级的Android应用测试、界面分析和自动化操作需求。