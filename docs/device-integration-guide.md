# Android Root设备集成技术指南

本指南专注于Android Root设备的纯Root权限集成，通过**WebSocket + WebRTC双协议通信**实现uiautomator2源码集成的UI解析和scrcpy源码集成的高性能屏幕传输。**完全去除ADB依赖**，实现纯Root环境下的设备管理。

## Android Root设备核心集成

### 1. Root权限直接访问架构

#### 1.1 Root设备网络发现机制
```bash
# Root设备必须满足的条件
# 1. 具有Root权限 (su命令可用)
# 2. 网络连接可达 (WiFi或以太网)
# 3. WebSocket服务端口开放 (默认8080)
# 4. WebRTC P2P连接支持

# Root权限验证 (直接在设备上执行)
su -c "id"  # 必须返回 uid=0(root)
su -c "which busybox"  # 验证busybox工具
su -c "ls -la /system/xbin/su"  # 验证su二进制文件

# Root设备网络准备
su -c "setprop service.webrtc.enabled 1"  # 启用WebRTC支持
su -c "setprop service.websocket.port 8080"  # 设置WebSocket端口
su -c "iptables -A INPUT -p tcp --dport 8080 -j ACCEPT"  # 开放端口
```

#### 1.2 Root权限网络客户端实现
```go
// pkg/root/direct_client.go
package root

import (
    "context"
    "encoding/json"
    "fmt"
    "net"
    "net/http"
    "strings"
    "time"
    
    "github.com/gorilla/websocket"
)

type RootDirectClient struct {
    devices       map[string]*RootAndroidDevice
    wsConnections map[string]*websocket.Conn
    discoveryPort int
    logger        *zap.Logger
}

type RootAndroidDevice struct {
    IPAddress        string `json:"ip_address"`        // 设备IP地址
    DeviceID         string `json:"device_id"`         // 唯一设备标识
    Hostname         string `json:"hostname"`          // 设备主机名
    Model            string `json:"model"`             // 设备型号
    AndroidVersion   string `json:"android_version"`   // Android版本
    // Root权限核心字段
    RootStatus       bool   `json:"root_status"`       // Root状态
    SuBinary         string `json:"su_binary"`         // su二进制路径
    BusyboxAvailable bool   `json:"busybox_available"`  // Busybox可用性
    SELinuxStatus    string `json:"selinux_status"`    // SELinux状态
    // 网络通信字段
    WebSocketPort    int    `json:"websocket_port"`    // WebSocket端口
    WebRTCPort       int    `json:"webrtc_port"`       // WebRTC端口
    ConnectionStatus string `json:"connection_status"` // 连接状态
    LastHeartbeat    int64  `json:"last_heartbeat"`   // 最后心跳时间
}

func NewRootDirectClient(discoveryPort int, logger *zap.Logger) *RootDirectClient {
    if discoveryPort == 0 {
        discoveryPort = 8080 // 默认WebSocket端口
    }
    return &RootDirectClient{
        devices:       make(map[string]*RootAndroidDevice),
        wsConnections: make(map[string]*websocket.Conn),
        discoveryPort: discoveryPort,
        logger:        logger,
    }
}

// 网络扫描发现Root设备
func (c *RootDirectClient) DiscoverRootDevices(ctx context.Context, networkRange string) ([]*RootAndroidDevice, error) {
    var devices []*RootAndroidDevice
    
    // 解析网络范围 (例如: "192.168.1.0/24")
    _, ipNet, err := net.ParseCIDR(networkRange)
    if err != nil {
        return nil, fmt.Errorf("invalid network range: %w", err)
    }
    
    // 并发扫描网络中的设备
    deviceChan := make(chan *RootAndroidDevice, 256)
    semaphore := make(chan struct{}, 50) // 限制并发数
    
    go func() {
        defer close(deviceChan)
        
        // 遍历网络范围内的所有IP
        for ip := ipNet.IP.Mask(ipNet.Mask); ipNet.Contains(ip); c.incIP(ip) {
            select {
            case <-ctx.Done():
                return
            case semaphore <- struct{}{}:
                go func(targetIP string) {
                    defer func() { <-semaphore }()
                    
                    if device := c.probeRootDevice(ctx, targetIP); device != nil {
                        deviceChan <- device
                    }
                }(ip.String())
            }
        }
    }()
    
    // 收集发现的设备
    for device := range deviceChan {
        devices = append(devices, device)
        c.devices[device.DeviceID] = device
        c.logger.Info("Root device discovered",
            zap.String("device_id", device.DeviceID),
            zap.String("ip", device.IPAddress),
            zap.String("model", device.Model))
    }
    
    return devices, nil
}

// 探测指定IP是否为Root Android设备
func (c *RootDirectClient) probeRootDevice(ctx context.Context, ip string) *RootAndroidDevice {
    // 1. 尝试连接WebSocket端口检查设备可用性
    wsURL := fmt.Sprintf("ws://%s:%d/root-device-probe", ip, c.discoveryPort)
    dialer := websocket.Dialer{
        HandshakeTimeout: 3 * time.Second,
    }
    
    conn, _, err := dialer.Dial(wsURL, nil)
    if err != nil {
        return nil // 设备不可达或非Root设备
    }
    defer conn.Close()
    
    // 2. 发送Root权限验证请求
    probeMsg := map[string]interface{}{
        "type": "root_probe",
        "commands": []string{
            "su -c 'id'",                                    // Root权限验证
            "su -c 'getprop ro.product.model'",              // 获取设备型号
            "su -c 'getprop ro.build.version.release'",      // 获取Android版本
            "su -c 'which su'",                              // su二进制路径
            "su -c 'which busybox'",                         // busybox可用性
            "su -c 'getenforce'",                            // SELinux状态
            "su -c 'hostname'",                              // 设备主机名
        },
    }
    
    if err := conn.WriteJSON(probeMsg); err != nil {
        return nil
    }
    
    // 3. 等待响应并解析设备信息
    conn.SetReadDeadline(time.Now().Add(5 * time.Second))
    var response map[string]interface{}
    if err := conn.ReadJSON(&response); err != nil {
        return nil
    }
    
    return c.parseDeviceResponse(ip, response)
}

func (c *RootDirectClient) parseDeviceResponse(ip string, response map[string]interface{}) *RootAndroidDevice {
    results, ok := response["results"].([]interface{})
    if !ok || len(results) < 7 {
        return nil
    }
    
    // 验证Root权限 - 第一个命令结果必须包含 uid=0(root)
    idResult, ok := results[0].(string)
    if !ok || !strings.Contains(idResult, "uid=0(root)") {
        return nil // 设备无Root权限
    }
    
    device := &RootAndroidDevice{
        IPAddress:        ip,
        DeviceID:         fmt.Sprintf("root_device_%s", strings.ReplaceAll(ip, ".", "_")),
        RootStatus:       true,
        WebSocketPort:    c.discoveryPort,
        WebRTCPort:       c.discoveryPort + 1000,
        ConnectionStatus: "discovered",
        LastHeartbeat:    time.Now().Unix(),
    }
    
    // 解析设备信息
    if model, ok := results[1].(string); ok {
        device.Model = strings.TrimSpace(model)
    }
    if version, ok := results[2].(string); ok {
        device.AndroidVersion = strings.TrimSpace(version)
    }
    if suPath, ok := results[3].(string); ok {
        device.SuBinary = strings.TrimSpace(suPath)
    }
    if busyboxPath, ok := results[4].(string); ok {
        device.BusyboxAvailable = strings.TrimSpace(busyboxPath) != ""
    }
    if selinux, ok := results[5].(string); ok {
        device.SELinuxStatus = strings.TrimSpace(selinux)
    }
    if hostname, ok := results[6].(string); ok {
        device.Hostname = strings.TrimSpace(hostname)
    }
    
    return device
}

func (c *RootDirectClient) GetRootDevices() []*RootAndroidDevice {
    var devices []*RootAndroidDevice
    for _, device := range c.devices {
        if device.RootStatus && device.ConnectionStatus != "disconnected" {
            devices = append(devices, device)
        }
    }
    return devices
}

// 建立WebSocket连接到Root设备
func (c *RootDirectClient) ConnectToRootDevice(ctx context.Context, deviceID string) error {
    device, exists := c.devices[deviceID]
    if !exists {
        return fmt.Errorf("device not found: %s", deviceID)
    }
    
    wsURL := fmt.Sprintf("ws://%s:%d/root-device-control", device.IPAddress, device.WebSocketPort)
    dialer := websocket.Dialer{
        HandshakeTimeout: 10 * time.Second,
    }
    
    conn, _, err := dialer.Dial(wsURL, nil)
    if err != nil {
        device.ConnectionStatus = "connection_failed"
        return fmt.Errorf("failed to connect to root device %s: %w", deviceID, err)
    }
    
    c.wsConnections[deviceID] = conn
    device.ConnectionStatus = "connected"
    device.LastHeartbeat = time.Now().Unix()
    
    // 启动心跳监控
    go c.maintainHeartbeat(ctx, deviceID)
    
    c.logger.Info("Root device connected via WebSocket",
        zap.String("device_id", deviceID),
        zap.String("ip", device.IPAddress))
    
    return nil
}

// 维持设备心跳
func (c *RootDirectClient) maintainHeartbeat(ctx context.Context, deviceID string) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            if err := c.sendHeartbeat(deviceID); err != nil {
                c.logger.Warn("Heartbeat failed",
                    zap.String("device_id", deviceID),
                    zap.Error(err))
                c.handleDeviceDisconnection(deviceID)
                return
            }
        }
    }
}

func (c *RootDirectClient) sendHeartbeat(deviceID string) error {
    conn, exists := c.wsConnections[deviceID]
    if !exists {
        return fmt.Errorf("no connection for device %s", deviceID)
    }
    
    heartbeat := map[string]interface{}{
        "type":      "heartbeat",
        "device_id": deviceID,
        "timestamp": time.Now().Unix(),
    }
    
    if err := conn.WriteJSON(heartbeat); err != nil {
        return err
    }
    
    device := c.devices[deviceID]
    device.LastHeartbeat = time.Now().Unix()
    
    return nil
}

func (c *RootDirectClient) handleDeviceDisconnection(deviceID string) {
    if conn, exists := c.wsConnections[deviceID]; exists {
        conn.Close()
        delete(c.wsConnections, deviceID)
    }
    
    if device, exists := c.devices[deviceID]; exists {
        device.ConnectionStatus = "disconnected"
    }
    
    c.logger.Info("Root device disconnected", zap.String("device_id", deviceID))
}

// 执行Root权限命令 (通过WebSocket)
func (c *RootDirectClient) ExecuteRootCommand(deviceID string, command string) (string, error) {
    conn, exists := c.wsConnections[deviceID]
    if !exists {
        return "", fmt.Errorf("device not connected: %s", deviceID)
    }
    
    // 构建Root命令请求
    cmdMsg := map[string]interface{}{
        "type":      "root_command",
        "device_id": deviceID,
        "command":   fmt.Sprintf("su -c \"%s\"", command),
        "timeout":   30, // 30秒超时
        "request_id": fmt.Sprintf("cmd_%d", time.Now().UnixNano()),
    }
    
    if err := conn.WriteJSON(cmdMsg); err != nil {
        return "", fmt.Errorf("failed to send command: %w", err)
    }
    
    // 等待命令执行结果
    conn.SetReadDeadline(time.Now().Add(35 * time.Second))
    var response map[string]interface{}
    if err := conn.ReadJSON(&response); err != nil {
        return "", fmt.Errorf("failed to read command response: %w", err)
    }
    
    // 检查命令执行状态
    if status, ok := response["status"].(string); ok && status != "success" {
        errorMsg, _ := response["error"].(string)
        return "", fmt.Errorf("command failed: %s", errorMsg)
    }
    
    result, _ := response["result"].(string)
    return result, nil
}

// IP地址递增辅助函数
func (c *RootDirectClient) incIP(ip net.IP) {
    for j := len(ip) - 1; j >= 0; j-- {
        ip[j]++
        if ip[j] > 0 {
            break
        }
    }
}

// 文件传输到Root设备 (通过WebSocket二进制传输)
func (c *RootDirectClient) TransferFileToDevice(deviceID string, localPath, remotePath string) error {
    conn, exists := c.wsConnections[deviceID]
    if !exists {
        return fmt.Errorf("device not connected: %s", deviceID)
    }
    
    // 读取本地文件
    fileData, err := os.ReadFile(localPath)
    if err != nil {
        return fmt.Errorf("failed to read local file: %w", err)
    }
    
    // 构建文件传输请求
    transferMsg := map[string]interface{}{
        "type":        "file_transfer",
        "device_id":   deviceID,
        "remote_path": remotePath,
        "file_size":   len(fileData),
        "file_mode":   "644",
        "use_root":    true,
        "request_id":  fmt.Sprintf("transfer_%d", time.Now().UnixNano()),
    }
    
    if err := conn.WriteJSON(transferMsg); err != nil {
        return fmt.Errorf("failed to send transfer request: %w", err)
    }
    
    // 发送文件数据 (二进制)
    if err := conn.WriteMessage(websocket.BinaryMessage, fileData); err != nil {
        return fmt.Errorf("failed to send file data: %w", err)
    }
    
    // 等待传输确认
    var response map[string]interface{}
    if err := conn.ReadJSON(&response); err != nil {
        return fmt.Errorf("failed to read transfer response: %w", err)
    }
    
    if status, ok := response["status"].(string); ok && status != "success" {
        errorMsg, _ := response["error"].(string)
        return fmt.Errorf("file transfer failed: %s", errorMsg)
    }
    
    return nil
}

// Root权限安装系统应用
func (c *RootDirectClient) InstallSystemApp(deviceID, apkPath string) error {
    remotePath := "/data/local/tmp/" + filepath.Base(apkPath)
    
    // 1. 传输APK到设备
    if err := c.TransferFileToDevice(deviceID, apkPath, remotePath); err != nil {
        return fmt.Errorf("failed to transfer APK: %w", err)
    }
    
    // 2. Root权限安装到系统分区
    commands := []string{
        "mount -o remount,rw /system",
        fmt.Sprintf("cp %s /system/app/", remotePath),
        fmt.Sprintf("chmod 644 /system/app/%s", filepath.Base(apkPath)),
        "mount -o remount,ro /system",
        fmt.Sprintf("rm %s", remotePath), // 清理临时文件
    }
    
    for _, cmd := range commands {
        if _, err := c.ExecuteRootCommand(deviceID, cmd); err != nil {
            return fmt.Errorf("system app installation failed at step '%s': %w", cmd, err)
        }
    }
    
    return nil
}

// 关闭所有设备连接
func (c *RootDirectClient) Close() error {
    for deviceID, conn := range c.wsConnections {
        conn.Close()
        c.logger.Info("Closed connection to device", zap.String("device_id", deviceID))
    }
    c.wsConnections = make(map[string]*websocket.Conn)
    return nil
}
```

### 2. scrcpy源码集成屏幕传输 (纯Root + WebSocket)

#### 2.1 scrcpy源码编译和WebSocket集成架构
```go
// pkg/scrcpy/scrcpy_root_integration.go
package scrcpy

import (
    "context"
    "fmt"
    "net/http"
    "os/exec"
    "path/filepath"
    "sync"
    "time"
    
    "github.com/gorilla/websocket"
)

type ScrcpyRootIntegration struct {
    sourcePath    string                    // scrcpy源码路径
    serverPath    string                    // 编译后的scrcpy-server路径 
    devices       map[string]*ScrcpyRootSession // 设备会话映射
    rootClient    *RootDirectClient         // Root客户端连接
    mutex         sync.RWMutex
    logger        *zap.Logger
}

type ScrcpyRootSession struct {
    deviceID      string
    wsConnection  *websocket.Conn           // WebSocket控制连接
    webrtcPeer    *WebRTCPeerConnection     // WebRTC视频连接
    isRunning     bool
    startTime     time.Time
    frameCount    int64
    lastFrameTime time.Time
    config        ScrcpyRootConfig
}

type ScrcpyRootConfig struct {
    MaxSize       int    `json:"max_size"`        // 最大分辨率
    Bitrate       int    `json:"bitrate"`         // 码率 (bps)
    MaxFPS        int    `json:"max_fps"`         // 最大帧率
    CodecOptions  string `json:"codec_options"`   // 编码器选项
    ShowTouches   bool   `json:"show_touches"`    // 显示触摸点
    StayAwake     bool   `json:"stay_awake"`      // 保持唤醒
    RootAccess    bool   `json:"root_access"`     // Root权限标识
    WebRTCEnabled bool   `json:"webrtc_enabled"`  // WebRTC传输启用
}

func NewScrcpyRootIntegration(sourcePath string, rootClient *RootDirectClient, logger *zap.Logger) *ScrcpyRootIntegration {
    return &ScrcpyRootIntegration{
        sourcePath: sourcePath,
        serverPath: filepath.Join(sourcePath, "server/scrcpy-server"),
        devices:    make(map[string]*ScrcpyRootSession),
        rootClient: rootClient,
        logger:     logger,
    }
}

func (s *ScrcpyRootIntegration) CompileScrcpyServer() error {
    // 编译scrcpy服务端 (支持Root模式)
    cmd := exec.Command("./build_server.sh", "--enable-root", "--enable-websocket")
    cmd.Dir = s.sourcePath
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("scrcpy root server compilation failed: %s", string(output))
    }
    
    s.logger.Info("Scrcpy root server compiled successfully")
    return nil
}
```

#### 2.2 Root权限scrcpy服务部署 (WebSocket)
```go
func (s *ScrcpyRootIntegration) DeployServerToRootDevice(deviceID string) error {
    device := s.rootClient.devices[deviceID]
    if device == nil {
        return fmt.Errorf("device not found: %s", deviceID)
    }
    
    // 1. 通过WebSocket传输scrcpy-server到设备
    deviceServerPath := "/data/local/tmp/scrcpy-server.jar"
    
    if err := s.rootClient.TransferFileToDevice(deviceID, s.serverPath, deviceServerPath); err != nil {
        return fmt.Errorf("failed to transfer scrcpy server: %w", err)
    }
    
    // 2. Root权限设置可执行权限和系统配置
    commands := []string{
        fmt.Sprintf("chmod 755 %s", deviceServerPath),
        // 配置系统级权限 (Root模式)
        "setcap cap_net_bind_service+ep /system/bin/app_process",
        "setenforce 0", // 临时设置SELinux为Permissive模式
        "mkdir -p /data/local/tmp/scrcpy",
        "chmod 777 /data/local/tmp/scrcpy",
        // 启用WebSocket和WebRTC支持
        "setprop service.scrcpy.websocket 1",
        "setprop service.scrcpy.webrtc 1",
        "setprop service.scrcpy.root_mode 1",
    }
    
    for _, cmd := range commands {
        if _, err := s.rootClient.ExecuteRootCommand(deviceID, cmd); err != nil {
            s.logger.Warn("Optional scrcpy setup command failed", 
                zap.String("command", cmd), 
                zap.String("device", deviceID), 
                zap.Error(err))
        }
    }
    
    s.logger.Info("Scrcpy server deployed to root device", 
        zap.String("device_id", deviceID))
    return nil
}

func (s *ScrcpyRootIntegration) StartRootServerSession(deviceID string, config ScrcpyRootConfig) error {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    
    // 检查是否已有会话
    if session, exists := s.devices[deviceID]; exists && session.isRunning {
        return fmt.Errorf("scrcpy session already running for device %s", deviceID)
    }
    
    device := s.rootClient.devices[deviceID]
    if device == nil {
        return fmt.Errorf("device not found: %s", deviceID)
    }
    
    // 构建scrcpy Root模式启动命令
    scrcpyCommand := fmt.Sprintf(
        "CLASSPATH=/data/local/tmp/scrcpy-server.jar app_process / com.genymobile.scrcpy.Server 2.0 "+
        "log_level=info bit_rate=%d max_size=%d max_fps=%d "+
        "root_mode=true websocket_enabled=true webrtc_enabled=%t show_touches=%t stay_awake=%t",
        config.Bitrate, config.MaxSize, config.MaxFPS,
        config.WebRTCEnabled, config.ShowTouches, config.StayAwake,
    )
    
    // 通过WebSocket启动scrcpy服务器
    if _, err := s.rootClient.ExecuteRootCommand(deviceID, scrcpyCommand+" &"); err != nil {
        return fmt.Errorf("failed to start scrcpy root server: %w", err)
    }
    
    // 建立scrcpy控制WebSocket连接
    wsURL := fmt.Sprintf("ws://%s:%d/scrcpy-control", device.IPAddress, device.WebSocketPort+100)
    dialer := websocket.Dialer{
        HandshakeTimeout: 10 * time.Second,
    }
    
    wsConn, _, err := dialer.Dial(wsURL, nil)
    if err != nil {
        return fmt.Errorf("failed to connect to scrcpy websocket: %w", err)
    }
    
    // 创建会话
    session := &ScrcpyRootSession{
        deviceID:      deviceID,
        wsConnection:  wsConn,
        isRunning:     true,
        startTime:     time.Now(),
        frameCount:    0,
        config:        config,
    }
    
    s.devices[deviceID] = session
    
    // 启动WebRTC视频流 (如果启用)
    if config.WebRTCEnabled {
        go s.establishWebRTCVideoStream(session)
    }
    
    // 启动WebSocket视频流处理
    go s.handleWebSocketVideoStream(session)
    
    s.logger.Info("Scrcpy root server session started", 
        zap.String("device_id", deviceID),
        zap.Int("bitrate", config.Bitrate),
        zap.Int("max_fps", config.MaxFPS),
        zap.Bool("webrtc_enabled", config.WebRTCEnabled))
    
    return nil
}

#### 2.3 WebSocket + WebRTC双协议H.264视频流处理
```go
// WebRTC视频流建立
func (s *ScrcpyRootIntegration) establishWebRTCVideoStream(session *ScrcpyRootSession) error {
    device := s.rootClient.devices[session.deviceID]
    if device == nil {
        return fmt.Errorf("device not found for WebRTC: %s", session.deviceID)
    }
    
    // 创建WebRTC PeerConnection
    config := webrtc.Configuration{
        ICEServers: []webrtc.ICEServer{
            {URLs: []string{"stun:stun.l.google.com:19302"}},
        },
    }
    
    pc, err := webrtc.NewPeerConnection(config)
    if err != nil {
        return fmt.Errorf("failed to create WebRTC peer connection: %w", err)
    }
    
    // 添加视频轨道
    videoTrack, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{
        MimeType: "video/h264",
    }, "video", "scrcpy_stream")
    if err != nil {
        return fmt.Errorf("failed to create video track: %w", err)
    }
    
    _, err = pc.AddTrack(videoTrack)
    if err != nil {
        return fmt.Errorf("failed to add video track: %w", err)
    }
    
    session.webrtcPeer = &WebRTCPeerConnection{
        PeerConnection: pc,
        VideoTrack:     videoTrack,
    }
    
    s.logger.Info("WebRTC video stream established",
        zap.String("device_id", session.deviceID))
    
    return nil
}

// WebSocket视频流处理
func (s *ScrcpyRootIntegration) handleWebSocketVideoStream(session *ScrcpyRootSession) {
    defer func() {
        session.isRunning = false
        s.logger.Info("WebSocket video stream handler stopped", 
            zap.String("device_id", session.deviceID))
    }()
    
    h264Parser := NewRootH264Parser()
    
    for session.isRunning {
        // 从WebSocket接收视频帧数据
        var frameMsg WebSocketVideoFrame
        if err := session.wsConnection.ReadJSON(&frameMsg); err != nil {
            if !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
                s.logger.Error("WebSocket video frame read error", zap.Error(err))
            }
            break
        }
        
        // 解析H.264 NAL单元
        nalUnits := h264Parser.ParseNALUnits(frameMsg.Data)
        
        for _, nalUnit := range nalUnits {
            frame := &ScrcpyRootVideoFrame{
                DeviceID:     session.deviceID,
                Timestamp:    time.Now().UnixMilli(),
                Data:         nalUnit.Data,
                NALUnitType:  nalUnit.Type,
                IsKeyFrame:   nalUnit.IsKeyFrame,
                Width:        frameMsg.Width,
                Height:       frameMsg.Height,
                Protocol:     "websocket",
            }
            
            // 分发到WebSocket和WebRTC
            s.distributeVideoFrame(session, frame)
            
            session.frameCount++
            session.lastFrameTime = time.Now()
        }
    }
}

// 视频帧分发 (双协议)
func (s *ScrcpyRootIntegration) distributeVideoFrame(session *ScrcpyRootSession, frame *ScrcpyRootVideoFrame) {
    // 高质量关键帧优先发送到WebRTC
    if session.webrtcPeer != nil && frame.IsKeyFrame {
        if err := session.webrtcPeer.VideoTrack.WriteSample(media.Sample{
            Data:    frame.Data,
            Samples: uint32(len(frame.Data)),
        }); err != nil {
            s.logger.Error("Failed to send WebRTC video frame", zap.Error(err))
        } else {
            frame.Protocol = "webrtc"
        }
    }
    
    // 发送到WebSocket广播通道 (用于实时预览)
    s.broadcastFrame(frame)
}

type WebSocketVideoFrame struct {
    Type      string `json:"type"`      // "video_frame"
    DeviceID  string `json:"device_id"`
    Data      []byte `json:"data"`      // H.264数据
    Width     int    `json:"width"`
    Height    int    `json:"height"`
    Timestamp int64  `json:"timestamp"`
}

type ScrcpyRootVideoFrame struct {
    DeviceID    string    `json:"device_id"`
    Timestamp   int64     `json:"timestamp"`
    Data        []byte    `json:"data"`
    NALUnitType uint8     `json:"nal_unit_type"`
    IsKeyFrame  bool      `json:"is_key_frame"`
    Width       int       `json:"width"`
    Height      int       `json:"height"`
    Rotation    int       `json:"rotation"`
    Bitrate     int       `json:"bitrate"`
    FPS         float64   `json:"fps"`
    Protocol    string    `json:"protocol"` // "websocket" | "webrtc"
}

type WebRTCPeerConnection struct {
    PeerConnection *webrtc.PeerConnection
    VideoTrack     *webrtc.TrackLocalStaticSample
}

type RootH264Parser struct {
    buffer   []byte
    spsCache map[string]*SPS // 设备SPS缓存
    ppsCache map[string]*PPS // 设备PPS缓存
}

func NewRootH264Parser() *RootH264Parser {
    return &RootH264Parser{
        buffer:   make([]byte, 0, 2*1024*1024), // 2MB缓冲区
        spsCache: make(map[string]*SPS),
        ppsCache: make(map[string]*PPS),
    }
}

func (p *RootH264Parser) ParseNALUnits(data []byte) []NALUnit {
    p.buffer = append(p.buffer, data...)
    
    var nalUnits []NALUnit
    startCodePattern := []byte{0x00, 0x00, 0x00, 0x01}
    
    for {
        startIndex := bytes.Index(p.buffer, startCodePattern)
        if startIndex == -1 {
            break
        }
        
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
            nalUnit := NALUnit{
                Type:       nalType,
                Data:       nalData,
                IsKeyFrame: nalType == 5, // IDR帧
            }
            
            nalUnits = append(nalUnits, nalUnit)
        }
        
        if nextStart == -1 {
            break
        }
    }
    
    return nalUnits
}

### 3. uiautomator2源码集成UI解析 (纯Root + WebSocket)

#### 3.1 uiautomator2源码编译和Root部署
```go
// pkg/uiautomator2/uiautomator2_root_integration.go
package uiautomator2

import (
    "context"
    "encoding/json"
    "fmt"
    "os/exec"
    "path/filepath"
    "time"
    
    "github.com/gorilla/websocket"
)

type UiAutomator2RootIntegration struct {
    sourcePath    string                        // uiautomator2源码路径
    serverJarPath string                        // 编译后的JAR文件路径
    apkPath       string                        // UiAutomator2 APK路径
    devices       map[string]*UiAutomatorRootSession // 设备会话
    rootClient    *RootDirectClient             // Root客户端
    logger        *zap.Logger
}

type UiAutomatorRootSession struct {
    deviceID      string
    wsConnection  *websocket.Conn               // WebSocket连接
    isRunning     bool
    startTime     time.Time
    lastActivity  time.Time
    rootMode      bool                          // Root模式标识
}

func NewUiAutomator2RootIntegration(sourcePath string, rootClient *RootDirectClient, logger *zap.Logger) *UiAutomator2RootIntegration {
    return &UiAutomator2RootIntegration{
        sourcePath:    sourcePath,
        serverJarPath: filepath.Join(sourcePath, "app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk"),
        apkPath:       filepath.Join(sourcePath, "app/build/outputs/apk/debug/app-debug.apk"),
        devices:       make(map[string]*UiAutomatorRootSession),
        rootClient:    rootClient,
        logger:        logger,
    }
}

func (u *UiAutomator2RootIntegration) CompileUiAutomator2Source() error {
    // 编译uiautomator2源码 (启用Root模式)
    cmd := exec.Command("./gradlew", "build", "assembleAndroidTest", "-Proot_mode=true", "-Pwebsocket_enabled=true")
    cmd.Dir = u.sourcePath
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("uiautomator2 root compilation failed: %s", string(output))
    }
    
    u.logger.Info("UiAutomator2 root source compiled successfully")
    return nil
}

func (u *UiAutomator2RootIntegration) DeployToRootDevice(deviceID string) error {
    device := u.rootClient.devices[deviceID]
    if device == nil {
        return fmt.Errorf("device not found: %s", deviceID)
    }
    
    // 1. 通过WebSocket传输编译后的APK到设备
    apkPath := filepath.Join(u.sourcePath, "app/build/outputs/apk/debug/app-debug.apk")
    testApkPath := filepath.Join(u.sourcePath, "app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk")
    
    // 传输主APK
    if err := u.rootClient.TransferFileToDevice(deviceID, apkPath, "/data/local/tmp/uiautomator2.apk"); err != nil {
        return fmt.Errorf("failed to transfer main APK: %w", err)
    }
    
    // 传输测试APK
    if err := u.rootClient.TransferFileToDevice(deviceID, testApkPath, "/data/local/tmp/uiautomator2-test.apk"); err != nil {
        return fmt.Errorf("failed to transfer test APK: %w", err)
    }
    
    // 2. Root权限安装APK
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, "pm install -r -t /data/local/tmp/uiautomator2.apk"); err != nil {
        return fmt.Errorf("failed to install main APK: %w", err)
    }
    
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, "pm install -r -t /data/local/tmp/uiautomator2-test.apk"); err != nil {
        return fmt.Errorf("failed to install test APK: %w", err)
    }
    
    // 3. 创建工作目录并设置权限
    commands := []string{
        "mkdir -p /data/local/tmp/uiautomator2",
        "chmod 777 /data/local/tmp/uiautomator2",
        // 启用无障碍服务
        "settings put secure enabled_accessibility_services com.github.uiautomator/.AccessibilityService",
        "settings put secure accessibility_enabled 1",
        // 启用WebSocket支持
        "setprop service.uiautomator2.websocket 1",
        "setprop service.uiautomator2.root_mode 1",
    }
    
    for _, cmd := range commands {
        if _, err := u.rootClient.ExecuteRootCommand(deviceID, cmd); err != nil {
            u.logger.Warn("Optional uiautomator2 setup command failed", 
                zap.String("command", cmd), 
                zap.String("device", deviceID), 
                zap.Error(err))
        }
    }
    
    u.logger.Info("UiAutomator2 deployed to root device", zap.String("device_id", deviceID))
    return nil
}

func (u *UiAutomator2RootIntegration) StartRootUiAutomatorSession(deviceID string, port int) error {
    device := u.rootClient.devices[deviceID]
    if device == nil {
        return fmt.Errorf("device not found: %s", deviceID)
    }
    
    // 检查是否已有会话
    if session, exists := u.devices[deviceID]; exists && session.isRunning {
        return fmt.Errorf("uiautomator2 session already running for device %s", deviceID)
    }
    
    // Root权限启动uiautomator2服务
    uiautomator2Command := fmt.Sprintf(
        "am instrument -w -e class com.github.uiautomator.stub.Stub "+
        "-e port %d -e websocket_enabled true -e root_mode true "+
        "com.github.uiautomator.test/android.support.test.runner.AndroidJUnitRunner", port)
    
    // 通过WebSocket启动uiautomator2服务
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, uiautomator2Command+" &"); err != nil {
        return fmt.Errorf("failed to start uiautomator2 root service: %w", err)
    }
    
    // 等待服务启动
    time.Sleep(3 * time.Second)
    
    // 建立uiautomator2控制WebSocket连接
    wsURL := fmt.Sprintf("ws://%s:%d/uiautomator2-control", device.IPAddress, device.WebSocketPort+200)
    dialer := websocket.Dialer{
        HandshakeTimeout: 10 * time.Second,
    }
    
    wsConn, _, err := dialer.Dial(wsURL, nil)
    if err != nil {
        return fmt.Errorf("failed to connect to uiautomator2 websocket: %w", err)
    }
    
    // 创建会话
    session := &UiAutomatorRootSession{
        deviceID:      deviceID,
        wsConnection:  wsConn,
        isRunning:     true,
        startTime:     time.Now(),
        lastActivity:  time.Now(),
        rootMode:      true,
    }
    
    u.devices[deviceID] = session
    
    // 启动WebSocket UI树获取处理
    go u.handleWebSocketUIHierarchy(session)
    
    u.logger.Info("UiAutomator2 root session started", 
        zap.String("device_id", deviceID),
        zap.Int("port", port))
    
    return nil
}

// WebSocket UI树处理
func (u *UiAutomator2RootIntegration) handleWebSocketUIHierarchy(session *UiAutomatorRootSession) {
    defer func() {
        session.isRunning = false
        u.logger.Info("WebSocket UI hierarchy handler stopped", 
            zap.String("device_id", session.deviceID))
    }()
    
    for session.isRunning {
        // 从WebSocket接收UI树数据
        var uiMsg WebSocketUIMessage
        if err := session.wsConnection.ReadJSON(&uiMsg); err != nil {
            if !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
                u.logger.Error("WebSocket UI message read error", zap.Error(err))
            }
            break
        }
        
        // 处理UI树更新
        if uiMsg.Type == "ui_hierarchy_update" {
            hierarchy := u.parseUIHierarchy(uiMsg.Data)
            if hierarchy != nil {
                // 广播UI树更新到前端
                u.broadcastUIHierarchy(session.deviceID, hierarchy)
                session.lastActivity = time.Now()
            }
        }
    }
}

type WebSocketUIMessage struct {
    Type      string          `json:"type"`
    DeviceID  string          `json:"device_id"`
    Data      json.RawMessage `json:"data"`
    Timestamp int64           `json:"timestamp"`
}

#### 3.2 Root权限UI节点解析 (纯WebSocket)
func (u *UiAutomator2RootIntegration) GetRootUIHierarchy(deviceID string) (*UIHierarchy, error) {
    session, exists := u.devices[deviceID]
    if !exists || !session.isRunning {
        return nil, fmt.Errorf("no active session for device %s", deviceID)
    }
    
    // 构建uiautomator2 WebSocket请求
    requestMsg := map[string]interface{}{
        "type":      "dump_hierarchy",
        "device_id": deviceID,
        "params": map[string]interface{}{
            "compressed": false,
            "pretty":     true,
            "use_root":   true,
        },
        "request_id": fmt.Sprintf("ui_dump_%d", time.Now().UnixNano()),
        "timeout":    30,
    }
    
    if err := session.wsConnection.WriteJSON(requestMsg); err != nil {
        return nil, fmt.Errorf("failed to send UI hierarchy request: %w", err)
    }
    
    // 等待WebSocket响应
    session.wsConnection.SetReadDeadline(time.Now().Add(35 * time.Second))
    var response map[string]interface{}
    if err := session.wsConnection.ReadJSON(&response); err != nil {
        return nil, fmt.Errorf("failed to read UI hierarchy response: %w", err)
    }
    
    // 检查响应状态
    if status, ok := response["status"].(string); ok && status != "success" {
        errorMsg, _ := response["error"].(string)
        return nil, fmt.Errorf("UI hierarchy dump failed: %s", errorMsg)
    }
    
    // 解析UI树数据
    var response struct {
        Result UIHierarchy `json:"result"`
        Error  interface{} `json:"error"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    if response.Error != nil {
        return nil, fmt.Errorf("uiautomator2 error: %v", response.Error)
    }
    
    // 更新会话活动时间
    session.lastActivity = time.Now()
    
    return &response.Result, nil
}

func (u *UiAutomator2RootIntegration) ExecuteRootUIAction(deviceID string, action UIAction) error {
    session, exists := u.devices[deviceID]
    if !exists || !session.isRunning {
        return fmt.Errorf("no active session for device %s", deviceID)
    }
    
    // 构建uiautomator2 WebSocket动作请求
    actionMsg := map[string]interface{}{
        "type":      "ui_action",
        "device_id": deviceID,
        "action": map[string]interface{}{
            "type":     action.Type,
            "x":        action.X,
            "y":        action.Y,
            "from_x":   action.FromX,
            "from_y":   action.FromY,
            "to_x":     action.ToX,
            "to_y":     action.ToY,
            "text":     action.Text,
            "duration": action.Duration,
        },
        "timeout":    30,
        "request_id": fmt.Sprintf("action_%d", time.Now().UnixNano()),
    }
    
    if err := session.wsConnection.WriteJSON(actionMsg); err != nil {
        return fmt.Errorf("failed to send action request: %w", err)
    }
    
    // 等待动作执行结果
    session.wsConnection.SetReadDeadline(time.Now().Add(35 * time.Second))
    var response map[string]interface{}
    if err := session.wsConnection.ReadJSON(&response); err != nil {
        return fmt.Errorf("failed to read action response: %w", err)
    }
    
    // 检查动作执行状态
    if status, ok := response["status"].(string); ok && status != "success" {
        errorMsg, _ := response["error"].(string)
        return fmt.Errorf("action execution failed: %s", errorMsg)
    }
    
    // 更新会话活动时间
    session.lastActivity = time.Now()
    
    u.logger.Info("Root UI action executed via WebSocket", 
        zap.String("device_id", deviceID),
        zap.String("action_type", action.Type))
    
    return nil
}

type UIAction struct {
    Type     string  `json:"type"`     // "click", "long_click", "swipe", "input", "scroll", "key_event"
    X        int     `json:"x,omitempty"`
    Y        int     `json:"y,omitempty"`
    FromX    int     `json:"from_x,omitempty"`
    FromY    int     `json:"from_y,omitempty"`
    ToX      int     `json:"to_x,omitempty"`
    ToY      int     `json:"to_y,omitempty"`
    Text     string  `json:"text,omitempty"`
    Duration int     `json:"duration,omitempty"`
    KeyCode  int     `json:"key_code,omitempty"`  // Root权限按键事件
    NodeID   string  `json:"node_id,omitempty"`   // 目标节点ID
}

// Root权限UI节点停止和清理
func (u *UiAutomator2RootIntegration) StopRootUiAutomatorSession(deviceID string) error {
    session, exists := u.devices[deviceID]
    if !exists {
        return fmt.Errorf("no session found for device %s", deviceID)
    }
    
    session.isRunning = false
    
    // 关闭WebSocket连接
    if session.wsConnection != nil {
        session.wsConnection.Close()
    }
    
    // 通过Root权限终止uiautomator2服务
    killCmd := "su -c \"pkill -f com.github.uiautomator.stub.Stub\""
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, killCmd); err != nil {
        u.logger.Warn("Failed to kill uiautomator2 service", 
            zap.String("device_id", deviceID), zap.Error(err))
    }
    
    delete(u.devices, deviceID)
    
    u.logger.Info("UiAutomator2 Root session stopped", 
        zap.String("device_id", deviceID))
    
    return nil
}
// Root权限系统信息获取
func (u *UiAutomator2RootIntegration) GetRootSystemInfo(deviceID string) (*RootSystemInfo, error) {
    device := u.rootClient.devices[deviceID]
    if device == nil {
        return nil, fmt.Errorf("device not found: %s", deviceID)
    }
    
    // Root权限获取系统信息
    commands := map[string]string{
        "cpu_info":     "cat /proc/cpuinfo | grep -E '(processor|model name)' | head -8",
        "memory_info":  "cat /proc/meminfo | grep -E '(MemTotal|MemAvailable|MemFree)'",
        "storage_info": "df -h /data /system /sdcard",
        "process_list": "ps aux | head -20",
        "network_info": "ip addr show | grep -E '(inet|wlan|eth)'",
        "battery_info": "dumpsys battery | grep -E '(level|status|temperature)'",
        "display_info": "wm size && wm density && wm overscan",
        "build_info":   "getprop | grep -E '(ro.build|ro.product)' | head -10",
    }
    
    systemInfo := &RootSystemInfo{
        DeviceID:  deviceID,
        Timestamp: time.Now().Unix(),
        Data:      make(map[string]string),
    }
    
    for key, cmd := range commands {
        if output, err := u.rootClient.ExecuteRootCommand(deviceID, cmd); err == nil {
            systemInfo.Data[key] = strings.TrimSpace(output)
        } else {
            systemInfo.Data[key] = fmt.Sprintf("Error: %v", err)
        }
    }
    
    return systemInfo, nil
}

type RootSystemInfo struct {
    DeviceID  string            `json:"device_id"`
    Timestamp int64             `json:"timestamp"`
    Data      map[string]string `json:"data"`
}

// Root权限应用管理
func (u *UiAutomator2RootIntegration) InstallRootApk(deviceID, apkPath string) error {
    // 使用WebSocket传输APK到设备
    remotePath := "/data/local/tmp/" + filepath.Base(apkPath)
    
    if err := u.rootClient.TransferFileToDevice(deviceID, apkPath, remotePath); err != nil {
        return fmt.Errorf("failed to transfer APK: %w", err)
    }
    
    // Root权限安装APK
    installCmd := fmt.Sprintf("pm install -r -t %s", remotePath)
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, installCmd); err != nil {
        return fmt.Errorf("failed to install APK: %w", err)
    }
    
    // 清理临时文件
    cleanCmd := fmt.Sprintf("rm %s", remotePath)
    u.rootClient.ExecuteRootCommand(deviceID, cleanCmd)
    
    u.logger.Info("Root APK installation completed", 
        zap.String("device_id", deviceID),
        zap.String("apk_path", apkPath))
    
    return nil
}

// Root权限卸载应用
func (u *UiAutomator2RootIntegration) UninstallRootApp(deviceID, packageName string) error {
    uninstallCmd := fmt.Sprintf("pm uninstall %s", packageName)
    if _, err := u.rootClient.ExecuteRootCommand(deviceID, uninstallCmd); err != nil {
        return fmt.Errorf("failed to uninstall app: %w", err)
    }
    
    u.logger.Info("Root app uninstallation completed", 
        zap.String("device_id", deviceID),
        zap.String("package_name", packageName))
    
    return nil
}
```

## 统一Root设备管理服务

### 1. 统一Root设备管理器架构 (去除ADB)

```go
// internal/service/root_device_manager.go
package service

import (
    "context"
    "fmt"
    "sync"
    "time"
    
    "github.com/yourname/android-root-platform/pkg/root"
    "github.com/yourname/android-root-platform/pkg/scrcpy"
    "github.com/yourname/android-root-platform/pkg/uiautomator2"
    "go.uber.org/zap"
)

type UnifiedRootDeviceManager struct {
    devices                   map[string]*RootManagedDevice
    mutex                     sync.RWMutex
    rootDirectClient         *root.RootDirectClient           // 替代ADB的Root直接客户端
    scrcpyRootIntegration    *scrcpy.ScrcpyRootIntegration
    uiautomator2RootIntegration *uiautomator2.UiAutomator2RootIntegration
    logger                   *zap.Logger
    
    // Root设备监控和事件
    eventChan                chan *RootDeviceEvent
    subscribers              []chan *RootDeviceEvent
    
    // 网络扫描控制
    ctx                      context.Context
    cancel                   context.CancelFunc
    networkScanInterval      time.Duration
    discoveryNetworkRange    string  // 默认 "192.168.1.0/24"
}

type RootManagedDevice struct {
    ID                  string                    `json:"id"`
    IPAddress           string                    `json:"ip_address"` // 网络IP地址
    DeviceID            string                    `json:"device_id"` // 设备唯一标识
    Hostname            string                    `json:"hostname"`
    Model               string                    `json:"model"`
    AndroidVersion      string                    `json:"android_version"`
    Status              string                    `json:"status"`   // "root_connected" | "root_disconnected" | "root_error"
    LastSeen            time.Time                 `json:"last_seen"`
    
    // Root权限核心信息
    RootStatus          bool                      `json:"root_status"`
    SuBinary            string                    `json:"su_binary"`
    BusyboxAvailable    bool                      `json:"busybox_available"`
    SELinuxStatus       string                    `json:"selinux_status"`
    
    // WebSocket + WebRTC通信端口
    WebSocketPort       int                       `json:"websocket_port"`
    WebRTCPort          int                       `json:"webrtc_port"`
    ScrcpyControlPort   int                       `json:"scrcpy_control_port"`
    UIAutomatorPort     int                       `json:"uiautomator_port"`
    
    // 服务运行状态
    ScrcpySession       *scrcpy.ScrcpyRootSession    `json:"-"`
    UiAutomatorSession  *uiautomator2.UiAutomatorRootSession `json:"-"`
    
    // 网络连接状态
    ConnectionStatus    string                    `json:"connection_status"`
    LastHeartbeat       int64                     `json:"last_heartbeat"`
    EnabledServices     []string                  `json:"enabled_services"`
}

type RootDeviceEvent struct {
    Type        string                     `json:"type"` // "root_device_discovered", "root_device_connected", "root_device_lost", "root_service_started", "root_service_error"
    Device      *RootManagedDevice         `json:"device"`
    Timestamp   time.Time                  `json:"timestamp"`
    ServiceInfo map[string]interface{}     `json:"service_info,omitempty"`
    ErrorInfo   string                     `json:"error_info,omitempty"`
}

func NewUnifiedRootDeviceManager(logger *zap.Logger) *UnifiedRootDeviceManager {
    ctx, cancel := context.WithCancel(context.Background())
    
    rootDirectClient := root.NewRootDirectClient(8080, logger) // WebSocket默认端口
    
    return &UnifiedRootDeviceManager{
        devices:                     make(map[string]*RootManagedDevice),
        rootDirectClient:            rootDirectClient,
        scrcpyRootIntegration:       scrcpy.NewScrcpyRootIntegration("/opt/scrcpy", rootDirectClient, logger),
        uiautomator2RootIntegration: uiautomator2.NewUiAutomator2RootIntegration("/opt/uiautomator2", rootDirectClient, logger),
        logger:                      logger,
        eventChan:                   make(chan *RootDeviceEvent, 200),
        subscribers:                 make([]chan *RootDeviceEvent, 0),
        ctx:                         ctx,
        cancel:                      cancel,
        networkScanInterval:         10 * time.Second, // Root设备网络扫描间隔
        discoveryNetworkRange:       "192.168.1.0/24", // 默认网络范围
    }
}

func (dm *UnifiedRootDeviceManager) Start() error {
    // 编译scrcpy和uiautomator2源码
    if err := dm.scrcpyRootIntegration.CompileScrcpyServer(); err != nil {
        dm.logger.Error("Failed to compile scrcpy server", zap.Error(err))
    }
    
    if err := dm.uiautomator2RootIntegration.CompileUiAutomator2Source(); err != nil {
        dm.logger.Error("Failed to compile uiautomator2 source", zap.Error(err))
    }
    
    // 初始Root设备网络发现
    if err := dm.discoverRootDevicesInNetwork(); err != nil {
        dm.logger.Error("Initial Root device discovery failed", zap.Error(err))
    }
    
    // 启动Root设备监控协程
    go dm.monitorRootDevices()
    
    // 启动Root设备事件处理协程
    go dm.handleRootDeviceEvents()
    
    dm.logger.Info("Unified Root Device Manager started")
    return nil
}

func (dm *UnifiedRootDeviceManager) discoverRootDevicesInNetwork() error {
    dm.mutex.Lock()
    defer dm.mutex.Unlock()
    
    // 网络扫描发现Root设备
    rootDevices, err := dm.rootDirectClient.DiscoverRootDevices(dm.ctx, dm.discoveryNetworkRange)
    if err != nil {
        return fmt.Errorf("failed to discover Root devices: %w", err)
    }
    
    currentDevices := make(map[string]bool)
    
    for _, rootDevice := range rootDevices {
        deviceID := rootDevice.DeviceID
        currentDevices[deviceID] = true
        
        if existingDevice, exists := dm.devices[deviceID]; exists {
            // 更新现有Root设备状态
            existingDevice.Status = "root_connected"
            existingDevice.LastSeen = time.Now()
            existingDevice.LastHeartbeat = rootDevice.LastHeartbeat
            dm.notifyRootDeviceEvent("root_device_reconnected", existingDevice)
        } else {
            // 添加新发现的Root设备
            managedDevice := &RootManagedDevice{
                ID:                  deviceID,
                IPAddress:           rootDevice.IPAddress,
                DeviceID:            rootDevice.DeviceID,
                Hostname:            rootDevice.Hostname,
                Model:               rootDevice.Model,
                AndroidVersion:      rootDevice.AndroidVersion,
                Status:              "root_connected",
                LastSeen:            time.Now(),
                RootStatus:          rootDevice.RootStatus,
                SuBinary:            rootDevice.SuBinary,
                BusyboxAvailable:    rootDevice.BusyboxAvailable,
                SELinuxStatus:       rootDevice.SELinuxStatus,
                WebSocketPort:       rootDevice.WebSocketPort,
                WebRTCPort:          rootDevice.WebRTCPort,
                ScrcpyControlPort:   rootDevice.WebSocketPort + 100,
                UIAutomatorPort:     rootDevice.WebSocketPort + 200,
                ConnectionStatus:    rootDevice.ConnectionStatus,
                LastHeartbeat:       rootDevice.LastHeartbeat,
                EnabledServices:     []string{},
            }
            
            // 连接到Root设备
            if err := dm.rootDirectClient.ConnectToRootDevice(dm.ctx, deviceID); err != nil {
                dm.logger.Error("Failed to connect to Root device",
                    zap.String("device_id", deviceID),
                    zap.Error(err))
                managedDevice.Status = "root_error"
            } else {
                // 初始化Root设备服务
                if err := dm.initializeRootDeviceServices(managedDevice); err != nil {
                    dm.logger.Error("Failed to initialize Root device services",
                        zap.String("device_id", deviceID),
                        zap.Error(err))
                    managedDevice.Status = "root_error"
                }
            }
            
            dm.devices[deviceID] = managedDevice
            dm.notifyRootDeviceEvent("root_device_discovered", managedDevice)
            
            dm.logger.Info("New Android Root device discovered and connected",
                zap.String("device_id", deviceID),
                zap.String("ip_address", rootDevice.IPAddress),
                zap.String("model", rootDevice.Model),
                zap.Bool("root_status", rootDevice.RootStatus))
        }
    }
    
    // 标记失联的Root设备
    for deviceID, device := range dm.devices {
        if !currentDevices[deviceID] {
            if device.Status == "root_connected" {
                device.Status = "root_disconnected"
                dm.notifyRootDeviceEvent("root_device_lost", device)
                
                // 停止设备相关服务
                dm.stopRootDeviceServices(device)
            }
        }
    }
    
    return nil
}

func (dm *UnifiedRootDeviceManager) initializeRootDeviceServices(device *RootManagedDevice) error {
    enabledServices := []string{}
    
    // 1. 部署和启动scrcpy Root服务
    if err := dm.scrcpyRootIntegration.DeployServerToRootDevice(device.DeviceID); err != nil {
        dm.logger.Error("Failed to deploy scrcpy to Root device",
            zap.String("device_id", device.DeviceID),
            zap.Error(err))
    } else {
        // 启动scrcpy Root会话
        scrcpyConfig := scrcpy.ScrcpyRootConfig{
            MaxSize:       1920,
            Bitrate:       10000000, // 10Mbps for Root devices
            MaxFPS:        60,       // Higher FPS for Root devices
            CodecOptions:  "profile=1,level=4.2",
            ShowTouches:   false,
            StayAwake:     true,
            RootAccess:    true,
            WebRTCEnabled: true,
        }
        
        if err := dm.scrcpyRootIntegration.StartRootServerSession(device.DeviceID, scrcpyConfig); err != nil {
            dm.logger.Error("Failed to start scrcpy Root session", zap.Error(err))
        } else {
            enabledServices = append(enabledServices, "scrcpy")
            dm.logger.Info("Scrcpy Root service started",
                zap.String("device_id", device.DeviceID),
                zap.Int("control_port", device.ScrcpyControlPort))
        }
    }
    
    // 2. 部署和启动uiautomator2 Root服务
    if err := dm.uiautomator2RootIntegration.DeployToRootDevice(device.DeviceID); err != nil {
        dm.logger.Error("Failed to deploy uiautomator2 to Root device",
            zap.String("device_id", device.DeviceID),
            zap.Error(err))
    } else {
        // 启动uiautomator2 Root会话
        if err := dm.uiautomator2RootIntegration.StartRootUiAutomatorSession(device.DeviceID, device.UIAutomatorPort); err != nil {
            dm.logger.Error("Failed to start uiautomator2 Root session", zap.Error(err))
        } else {
            enabledServices = append(enabledServices, "uiautomator2")
            dm.logger.Info("UiAutomator2 Root service started",
                zap.String("device_id", device.DeviceID),
                zap.Int("port", device.UIAutomatorPort))
        }
    }
    
    // 3. 验证Root环境和系统优化
    if err := dm.optimizeRootEnvironment(device); err != nil {
        dm.logger.Warn("Root environment optimization failed", zap.Error(err))
    }
    
    device.EnabledServices = enabledServices
    
    if len(enabledServices) > 0 {
        dm.notifyRootDeviceEvent("root_service_started", device)
    }
    
    return nil
}

func (dm *UnifiedRootDeviceManager) optimizeRootEnvironment(device *RootManagedDevice) error {
    // Root权限系统优化命令
    optimizationCommands := []string{
        // 设置SELinux为Permissive模式（如果需要）
        "setenforce 0",
        // 禁用不必要的系统服务以减少资源占用
        "setprop ctl.stop media",
        "setprop ctl.stop audioserver",
        // 优化内存管理
        "echo 3 > /proc/sys/vm/drop_caches",
        // 设置CPU调度优化
        "echo performance > /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor",
        // 创建工作目录
        "mkdir -p /data/local/tmp/android_root_platform",
        "chmod 755 /data/local/tmp/android_root_platform",
    }
    
    for _, cmd := range optimizationCommands {
        if _, err := dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, cmd); err != nil {
            dm.logger.Debug("Optional Root optimization command failed",
                zap.String("device_id", device.DeviceID),
                zap.String("command", cmd),
                zap.Error(err))
        }
    }
    
    dm.logger.Info("Root environment optimization completed",
        zap.String("device_id", device.DeviceID))
    
    return nil
}

func (dm *UnifiedRootDeviceManager) monitorRootDevices() {
    ticker := time.NewTicker(dm.networkScanInterval)
    defer ticker.Stop()
    
    for {
        select {
        case <-dm.ctx.Done():
            return
        case <-ticker.C:
            if err := dm.discoverRootDevicesInNetwork(); err != nil {
                dm.logger.Error("Root device discovery failed", zap.Error(err))
            }
        }
    }
}

func (dm *UnifiedRootDeviceManager) stopRootDeviceServices(device *RootManagedDevice) {
    // 停止scrcpy服务
    if device.ScrcpySession != nil {
        if err := dm.scrcpyRootIntegration.StopRootServerSession(device.DeviceID); err != nil {
            dm.logger.Error("Failed to stop scrcpy Root session",
                zap.String("device_id", device.DeviceID),
                zap.Error(err))
        }
    }
    
    // 停止uiautomator2服务
    if device.UiAutomatorSession != nil {
        if err := dm.uiautomator2RootIntegration.StopRootUiAutomatorSession(device.DeviceID); err != nil {
            dm.logger.Error("Failed to stop uiautomator2 Root session",
                zap.String("device_id", device.DeviceID),
                zap.Error(err))
        }
    }
    
    device.EnabledServices = []string{}
    
    dm.logger.Info("Root device services stopped", 
        zap.String("device_id", device.DeviceID))
}

func (dm *UnifiedRootDeviceManager) notifyRootDeviceEvent(eventType string, device *RootManagedDevice) {
    event := &RootDeviceEvent{
        Type:      eventType,
        Device:    device,
        Timestamp: time.Now(),
    }
    
    select {
    case dm.eventChan <- event:
    default:
        dm.logger.Warn("Root device event queue full, dropping event",
            zap.String("event_type", eventType),
            zap.String("device_id", device.ID))
    }
}

func (dm *UnifiedRootDeviceManager) handleRootDeviceEvents() {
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
                    // 订阅者缓冲区满，跳过此次事件
                }
            }
        }
    }
}

// 公共API方法
func (dm *UnifiedRootDeviceManager) GetRootDevices() []*RootManagedDevice {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()
    
    devices := make([]*RootManagedDevice, 0, len(dm.devices))
    for _, device := range dm.devices {
        if device.RootStatus && device.Status == "root_connected" {
            devices = append(devices, device)
        }
    }
    
    return devices
}

func (dm *UnifiedRootDeviceManager) GetRootDevice(deviceID string) (*RootManagedDevice, error) {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()
    
    device, exists := dm.devices[deviceID]
    if !exists {
        return nil, fmt.Errorf("Root device not found: %s", deviceID)
    }
    
    if !device.RootStatus || device.Status != "root_connected" {
        return nil, fmt.Errorf("Root device not properly connected: %s", deviceID)
    }
    
    return device, nil
}

// Root权限UI操作接口
func (dm *UnifiedRootDeviceManager) ExecuteRootUIAction(deviceID string, action uiautomator2.UIAction) error {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return err
    }
    
    return dm.uiautomator2RootIntegration.ExecuteRootUIAction(device.DeviceID, action)
}

func (dm *UnifiedRootDeviceManager) GetRootUIHierarchy(deviceID string) (*uiautomator2.UIHierarchy, error) {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return nil, err
    }
    
    return dm.uiautomator2RootIntegration.GetRootUIHierarchy(device.DeviceID)
}

// Root权限截图接口
func (dm *UnifiedRootDeviceManager) TakeRootScreenshot(deviceID string) ([]byte, error) {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return nil, err
    }
    
    return dm.scrcpyRootIntegration.CaptureRootScreenshot(device.DeviceID)
}

// Root权限系统命令执行接口
func (dm *UnifiedRootDeviceManager) ExecuteRootShellCommand(deviceID, command string) (string, error) {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return "", err
    }
    
    return dm.rootDirectClient.ExecuteRootCommand(device.DeviceID, command)
}

func (dm *UnifiedRootDeviceManager) SubscribeToRootDeviceEvents() <-chan *RootDeviceEvent {
    eventChan := make(chan *RootDeviceEvent, 50)
    dm.subscribers = append(dm.subscribers, eventChan)
    return eventChan
}

func (dm *UnifiedRootDeviceManager) Stop() {
    dm.cancel()
    
    // 停止所有Root设备服务
    dm.mutex.Lock()
    for _, device := range dm.devices {
        dm.stopRootDeviceServices(device)
    }
    dm.mutex.Unlock()
    
    // 关闭Root直接客户端
    if dm.rootDirectClient != nil {
        dm.rootDirectClient.Close()
    }
    
    close(dm.eventChan)
    
    // 关闭所有订阅者通道
    for _, subscriber := range dm.subscribers {
        close(subscriber)
    }
    
    dm.logger.Info("Unified Root Device Manager stopped")
}
```

```go
// internal/service/root_device_manager.go
package service

import (
    "context"
    "fmt"
    "sync"
    "time"
    
    "github.com/yourname/mobile-ui-platform/pkg/adb"
    "github.com/yourname/mobile-ui-platform/pkg/scrcpy"
    "github.com/yourname/mobile-ui-platform/pkg/uiautomator2"
    "go.uber.org/zap"
)

type RootDeviceManager struct {
    devices         map[string]*RootManagedDevice
    mutex           sync.RWMutex
    adbClient       *adb.RootADBClient
    scrcpy          *scrcpy.ScrcpyIntegration
    uiautomator2    *uiautomator2.UiAutomator2Integration
    logger          *zap.Logger
    
    // 设备监控
    stopChan        chan struct{}
    scanInterval    time.Duration
}

type RootManagedDevice struct {
    ID              string                    `json:"id"`
    Serial          string                    `json:"serial"`
    Model           string                    `json:"model"`
    AndroidVersion  string                    `json:"android_version"`
    Status          string                    `json:"status"`   // "connected" | "disconnected" | "error"
    LastSeen        time.Time                 `json:"last_seen"`
    
    // Root权限信息
    RootStatus      bool                      `json:"root_status"`
    SuBinary        string                    `json:"su_binary"`
    BusyboxAvailable bool                     `json:"busybox_available"`
    SELinuxStatus   string                    `json:"selinux_status"`
    
    // 服务端口
    ScrcpyPort      int                       `json:"scrcpy_port"`
    UiAutomatorPort int                       `json:"uiautomator_port"`
    
    // 服务状态
    ScrcpySession   *scrcpy.ScrcpySession     `json:"-"`
    UiAutomatorSession *uiautomator2.UiAutomatorSession `json:"-"`
}

func NewRootDeviceManager(logger *zap.Logger) *RootDeviceManager {
    return &RootDeviceManager{
        devices:      make(map[string]*RootManagedDevice),
        adbClient:    adb.NewRootADBClient("127.0.0.1", 5037),
        scrcpy:       scrcpy.NewScrcpyIntegration("/opt/scrcpy", logger),
        uiautomator2: uiautomator2.NewUiAutomator2Integration("/opt/uiautomator2", logger),
        logger:       logger,
        stopChan:     make(chan struct{}),
        scanInterval: 5 * time.Second,
    }
}

func (dm *RootDeviceManager) Start(ctx context.Context) error {
    // 连接Root ADB
    if err := dm.adbClient.Connect(); err != nil {
        return fmt.Errorf("failed to connect to Root ADB: %w", err)
    }
    
    // 编译scrcpy和uiautomator2源码
    if err := dm.scrcpy.CompileScrcpyServer(); err != nil {
        dm.logger.Error("Failed to compile scrcpy", zap.Error(err))
    }
    
    if err := dm.uiautomator2.CompileUiAutomator2Source(); err != nil {
        dm.logger.Error("Failed to compile uiautomator2", zap.Error(err))
    }
    
    // 初始扫描Root设备
    if err := dm.scanRootDevices(); err != nil {
        dm.logger.Error("Initial Root device scan failed", zap.Error(err))
    }
    
    // 启动定期扫描
    go dm.deviceScanLoop(ctx)
    
    dm.logger.Info("Root Device Manager started")
    return nil
}

func (dm *RootDeviceManager) scanRootDevices() error {
    dm.mutex.Lock()
    defer dm.mutex.Unlock()
    
    // 获取Root设备列表
    rootDevices, err := dm.adbClient.GetRootDevices()
    if err != nil {
        return fmt.Errorf("failed to get root devices: %w", err)
    }
    
    for _, rootDevice := range rootDevices {
        deviceID := fmt.Sprintf("android_root_%s", rootDevice.Serial)
        
        if existingDevice, exists := dm.devices[deviceID]; exists {
            // 更新现有设备
            existingDevice.Status = "connected"
            existingDevice.LastSeen = time.Now()
        } else {
            // 添加新Root设备
            managedDevice := &RootManagedDevice{
                ID:               deviceID,
                Serial:           rootDevice.Serial,
                Model:            rootDevice.Model,
                AndroidVersion:   rootDevice.AndroidVersion,
                Status:           "connected",
                LastSeen:         time.Now(),
                RootStatus:       rootDevice.RootStatus,
                SuBinary:         rootDevice.SuBinary,
                BusyboxAvailable: rootDevice.BusyboxAvailable,
                SELinuxStatus:    rootDevice.SELinuxStatus,
                ScrcpyPort:       7000 + len(dm.devices), // 动态分配端口
                UiAutomatorPort:  8000 + len(dm.devices),
            }
            
            // 初始化服务
            if err := dm.initializeDeviceServices(managedDevice); err != nil {
                dm.logger.Error("Failed to initialize device services",
                    zap.String("device", deviceID),
                    zap.Error(err))
                managedDevice.Status = "error"
            }
            
            dm.devices[deviceID] = managedDevice
            dm.logger.Info("New Root Android device detected",
                zap.String("device_id", deviceID),
                zap.String("model", rootDevice.Model),
                zap.Bool("root_status", rootDevice.RootStatus))
        }
    }
    
    // 清理断开连接的设备
    dm.cleanupDisconnectedDevices()
    
    return nil
}

func (dm *RootDeviceManager) initializeDeviceServices(device *RootManagedDevice) error {
    // 1. 部署和启动scrcpy服务
    if err := dm.scrcpy.DeployServerToDevice(device.Serial, dm.adbClient); err != nil {
        return fmt.Errorf("failed to deploy scrcpy: %w", err)
    }
    
    scrcpyConfig := scrcpy.ScrcpyServerConfig{
        MaxSize:     1920,
        Bitrate:     8000000, // 8Mbps
        MaxFPS:      30,
        TunnelHost:  "127.0.0.1",
        TunnelPort:  device.ScrcpyPort,
        ShowTouches: false,
        StayAwake:   true,
    }
    
    if err := dm.scrcpy.StartServerSession(device.Serial, scrcpyConfig); err != nil {
        return fmt.Errorf("failed to start scrcpy session: %w", err)
    }
    
    // 2. 部署和启动uiautomator2服务
    if err := dm.uiautomator2.DeployToRootDevice(device.Serial, dm.adbClient); err != nil {
        return fmt.Errorf("failed to deploy uiautomator2: %w", err)
    }
    
    if err := dm.uiautomator2.StartRootUiAutomatorSession(device.Serial, device.UiAutomatorPort); err != nil {
        return fmt.Errorf("failed to start uiautomator2 session: %w", err)
    }
    
    dm.logger.Info("Device services initialized successfully",
        zap.String("device", device.Serial),
        zap.Int("scrcpy_port", device.ScrcpyPort),
        zap.Int("uiautomator_port", device.UiAutomatorPort))
    
    return nil
}

func (dm *RootDeviceManager) deviceScanLoop(ctx context.Context) {
    ticker := time.NewTicker(dm.scanInterval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-dm.stopChan:
            return
        case <-ticker.C:
            if err := dm.scanRootDevices(); err != nil {
                dm.logger.Error("Root device scan failed", zap.Error(err))
            }
        }
    }
}

func (dm *RootDeviceManager) cleanupDisconnectedDevices() {
    threshold := time.Now().Add(-30 * time.Second)
    
    for deviceID, device := range dm.devices {
        if device.LastSeen.Before(threshold) {
            device.Status = "disconnected"
            
            // 停止设备服务
            if device.ScrcpySession != nil {
                dm.scrcpy.StopServerSession(device.Serial)
            }
            if device.UiAutomatorSession != nil {
                dm.uiautomator2.StopSession(device.Serial)
            }
            
            dm.logger.Info("Root device disconnected",
                zap.String("device_id", deviceID))
        }
    }
}

func (dm *RootDeviceManager) GetRootDevices() []*RootManagedDevice {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()
    
    var devices []*RootManagedDevice
    for _, device := range dm.devices {
        devices = append(devices, device)
    }
    
    return devices
}

func (dm *RootDeviceManager) GetRootDevice(deviceID string) (*RootManagedDevice, error) {
    dm.mutex.RLock()
    defer dm.mutex.RUnlock()
    
    device, exists := dm.devices[deviceID]
    if !exists {
        return nil, fmt.Errorf("root device not found: %s", deviceID)
    }
    
    if device.Status != "connected" {
        return nil, fmt.Errorf("root device not connected: %s", deviceID)
    }
    
    return device, nil
}

func (dm *RootDeviceManager) ExecuteRootUIAction(deviceID string, action uiautomator2.UIAction) error {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return err
    }
    
    return dm.uiautomator2.ExecuteRootUIAction(device.Serial, action)
}

func (dm *RootDeviceManager) GetRootUIHierarchy(deviceID string) (*uiautomator2.UIHierarchy, error) {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return nil, err
    }
    
    return dm.uiautomator2.GetRootUIHierarchy(device.Serial)
}

func (dm *RootDeviceManager) TakeScreenshot(deviceID string) ([]byte, error) {
    device, err := dm.GetRootDevice(deviceID)
    if err != nil {
        return nil, err
    }
    
    return dm.scrcpy.CaptureScreenshot(device.Serial)
}

func (dm *RootDeviceManager) Stop() {
    close(dm.stopChan)
    
    // 停止所有设备服务
    dm.mutex.Lock()
    for _, device := range dm.devices {
        if device.ScrcpySession != nil {
            dm.scrcpy.StopServerSession(device.Serial)
        }
        if device.UiAutomatorSession != nil {
            dm.uiautomator2.StopSession(device.Serial)
        }
    }
    dm.mutex.Unlock()
    
    if dm.adbClient != nil {
        dm.adbClient.Close()
    }
    
    dm.logger.Info("Root Device Manager stopped")
}
```

### 2. Root设备WebSocket + WebRTC双协议通信服务 (去除ADB)

```go
// internal/service/root_communication_service.go
package service

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "github.com/pion/webrtc/v3"
    "go.uber.org/zap"
)

type RootCommunicationService struct {
    unifiedRootDeviceManager *UnifiedRootDeviceManager
    wsUpgrader              websocket.Upgrader
    wsConnections           map[string]*websocket.Conn // deviceID -> WebSocket连接
    webrtcConnections       map[string]*webrtc.PeerConnection // deviceID -> WebRTC连接
    connectionMutex         sync.RWMutex
    logger                  *zap.Logger
    
    // 双协议消息通道
    webSocketBroadcast      chan *RootWebSocketMessage
    webRTCVideoBroadcast    chan *RootWebRTCVideoMessage
    
    // WebRTC配置
    webrtcConfig            webrtc.Configuration
}

type RootWebSocketMessage struct {
    Type      string      `json:"type"`      // "root_device_status", "ui_tree_update", "control_response", "heartbeat"
    DeviceID  string      `json:"device_id"`
    Protocol  string      `json:"protocol"`  // "websocket"
    Payload   interface{} `json:"payload"`
    Priority  string      `json:"priority"` // "high", "medium", "low"
    Timestamp int64       `json:"timestamp"`
}

type RootWebRTCVideoMessage struct {
    DeviceID    string      `json:"device_id"`
    VideoFrame  interface{} `json:"video_frame"`
    Protocol    string      `json:"protocol"`  // "webrtc"
    Timestamp   int64       `json:"timestamp"`
}

type RootDeviceControlMessage struct {
    Type        string                 `json:"type"`        // "ui_action", "screen_capture", "shell_command", "file_transfer"
    DeviceID    string                 `json:"device_id"`
    UIAction    *RootUIActionRequest   `json:"ui_action,omitempty"`
    ScreenCap   *RootScreenCapRequest  `json:"screen_capture,omitempty"`
    ShellCmd    *RootShellCmdRequest   `json:"shell_command,omitempty"`
    FileOp      *RootFileOpRequest     `json:"file_operation,omitempty"`
    Timestamp   int64                  `json:"timestamp"`
}

type RootUIActionRequest struct {
    ActionType  string  `json:"action_type"` // "click", "long_click", "swipe", "input", "scroll", "key_event"
    X           int     `json:"x,omitempty"`
    Y           int     `json:"y,omitempty"`
    FromX       int     `json:"from_x,omitempty"`
    FromY       int     `json:"from_y,omitempty"`
    ToX         int     `json:"to_x,omitempty"`
    ToY         int     `json:"to_y,omitempty"`
    Text        string  `json:"text,omitempty"`
    Duration    int     `json:"duration,omitempty"`
    KeyCode     int     `json:"key_code,omitempty"`
    NodeID      string  `json:"node_id,omitempty"`
    Selector    string  `json:"selector,omitempty"`
}

type RootScreenCapRequest struct {
    CaptureType string             `json:"capture_type"` // "full", "crop", "node", "framebuffer"
    Area        *RootCropArea      `json:"area,omitempty"`
    NodeID      string             `json:"node_id,omitempty"`
    Format      string             `json:"format"`       // "PNG", "JPEG", "RAW"
    Quality     int                `json:"quality,omitempty"`
    UseRoot     bool               `json:"use_root"`     // 是否使用Root权限直接访问framebuffer
}

type RootShellCmdRequest struct {
    Command     string `json:"command"`
    Timeout     int    `json:"timeout,omitempty"` // 秒为单位
    WorkingDir  string `json:"working_dir,omitempty"`
    Environment map[string]string `json:"environment,omitempty"`
}

type RootFileOpRequest struct {
    Operation   string `json:"operation"` // "upload", "download", "delete", "list", "chmod", "chown"
    LocalPath   string `json:"local_path,omitempty"`
    RemotePath  string `json:"remote_path"`
    Permissions string `json:"permissions,omitempty"` // 如 "755"
    Owner       string `json:"owner,omitempty"`       // 如 "root:root"
    Recursive   bool   `json:"recursive,omitempty"`
}

type RootCropArea struct {
    X      int `json:"x"`
    Y      int `json:"y"`
    Width  int `json:"width"`
    Height int `json:"height"`
}

func NewRootCommunicationService(deviceManager *UnifiedRootDeviceManager, logger *zap.Logger) *RootCommunicationService {
    return &RootCommunicationService{
        unifiedRootDeviceManager: deviceManager,
        wsUpgrader: websocket.Upgrader{
            ReadBufferSize:  4096,  // Root设备优化的缓冲区
            WriteBufferSize: 4096,
            CheckOrigin: func(r *http.Request) bool {
                return true // 生产环境需要更严格的Root设备验证
            },
        },
        wsConnections:       make(map[string]*websocket.Conn),
        webrtcConnections:   make(map[string]*webrtc.PeerConnection),
        logger:              logger,
        webSocketBroadcast:  make(chan *RootWebSocketMessage, 2000),
        webRTCVideoBroadcast: make(chan *RootWebRTCVideoMessage, 1000),
        webrtcConfig: webrtc.Configuration{
            ICEServers: []webrtc.ICEServer{
                {
                    URLs: []string{"stun:stun.l.google.com:19302"},
                },
                // 可以添加TURN服务器用于Root设备NAT穿透
            },
        },
    }
}

func (rcs *RootCommunicationService) Start(ctx context.Context) {
    // 启动WebSocket消息广播协程
    go rcs.handleWebSocketBroadcast(ctx)
    
    // 启动WebRTC视频消息广播协程
    go rcs.handleWebRTCVideoBroadcast(ctx)
    
    // 订阅Root设备事件
    rootDeviceEvents := rcs.unifiedRootDeviceManager.SubscribeToRootDeviceEvents()
    go rcs.handleRootDeviceEvents(ctx, rootDeviceEvents)
    
    rcs.logger.Info("Root Communication Service started")
}

// Root设备WebSocket连接处理
func (rcs *RootCommunicationService) HandleRootDeviceWebSocket(c *gin.Context) {
    deviceID := c.Param("device_id")
    
    // 验证Root设备是否存在和连接
    device, err := rcs.unifiedRootDeviceManager.GetRootDevice(deviceID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Root device not found or not connected"})
        return
    }
    
    // 升级为WebSocket连接
    conn, err := rcs.wsUpgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        rcs.logger.Error("Root device WebSocket upgrade failed", 
            zap.String("device_id", deviceID), zap.Error(err))
        return
    }
    defer conn.Close()
    
    // 注册WebSocket连接
    rcs.connectionMutex.Lock()
    rcs.wsConnections[deviceID] = conn
    rcs.connectionMutex.Unlock()
    
    defer func() {
        rcs.connectionMutex.Lock()
        delete(rcs.wsConnections, deviceID)
        rcs.connectionMutex.Unlock()
    }()
    
    rcs.logger.Info("Root device WebSocket connection established", 
        zap.String("device_id", deviceID),
        zap.String("device_ip", device.IPAddress))
    
    // 启动Root设备实时数据流传输
    go rcs.startRootDeviceDataStream(deviceID, conn)
    
    // 处理客户端消息
    for {
        var controlMsg RootDeviceControlMessage
        if err := conn.ReadJSON(&controlMsg); err != nil {
            if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
                rcs.logger.Error("Root device WebSocket read error", 
                    zap.String("device_id", deviceID), zap.Error(err))
            }
            break
        }
        
        // 处理Root设备控制消息
        if err := rcs.handleRootDeviceControlMessage(deviceID, &controlMsg); err != nil {
            rcs.logger.Error("Failed to handle Root device control message", 
                zap.String("device_id", deviceID), 
                zap.String("msg_type", controlMsg.Type),
                zap.Error(err))
        }
    }
}

// Root设备WebRTC连接处理
func (rcs *RootCommunicationService) HandleRootDeviceWebRTC(c *gin.Context) {
    deviceID := c.Param("device_id")
    
    // 验证Root设备
    device, err := rcs.unifiedRootDeviceManager.GetRootDevice(deviceID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Root device not found"})
        return
    }
    
    // 创建 WebRTC PeerConnection
    peerConnection, err := webrtc.NewPeerConnection(rcs.webrtcConfig)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create WebRTC peer connection"})
        return
    }
    
    // 注册WebRTC连接
    rcs.connectionMutex.Lock()
    rcs.webrtcConnections[deviceID] = peerConnection
    rcs.connectionMutex.Unlock()
    
    defer func() {
        rcs.connectionMutex.Lock()
        delete(rcs.webrtcConnections, deviceID)
        rcs.connectionMutex.Unlock()
        peerConnection.Close()
    }()
    
    // 设置WebRTC事件处理器
    peerConnection.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
        rcs.logger.Info("Root device WebRTC connection state changed",
            zap.String("device_id", deviceID),
            zap.String("state", s.String()))
    })
    
    // 添加视频轨道（用于发送scrcpy视频流）
    videoTrack, err := webrtc.NewTrackLocalStaticSample(
        webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264},
        "video", "root_device_video")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create video track"})
        return
    }
    
    _, err = peerConnection.AddTrack(videoTrack)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add video track"})
        return
    }
    
    // 添加数据通道（用于Root设备控制命令）
    dataChannel, err := peerConnection.CreateDataChannel("root_control", nil)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create data channel"})
        return
    }
    
    dataChannel.OnMessage(func(msg webrtc.DataChannelMessage) {
        var controlMsg RootDeviceControlMessage
        if err := json.Unmarshal(msg.Data, &controlMsg); err == nil {
            rcs.handleRootDeviceControlMessage(deviceID, &controlMsg)
        }
    })
    
    rcs.logger.Info("Root device WebRTC connection established", 
        zap.String("device_id", deviceID),
        zap.String("device_ip", device.IPAddress))
    
    c.JSON(http.StatusOK, gin.H{
        "status": "WebRTC connection established",
        "device_id": deviceID,
        "video_track_id": videoTrack.ID(),
    })
}

func (rcs *RootCommunicationService) startRootDeviceDataStream(deviceID string, conn *websocket.Conn) {
    // 启动Root设备实时UI树更新流
    uiTreeTicker := time.NewTicker(2 * time.Second) // Root设备UI树更新频率较低
    defer uiTreeTicker.Stop()
    
    // 启动Root设备状态心跳
    heartbeatTicker := time.NewTicker(30 * time.Second)
    defer heartbeatTicker.Stop()
    
    for {
        select {
        case <-uiTreeTicker.C:
            // 获取Root设备UI树并发送
            if uiTree, err := rcs.unifiedRootDeviceManager.GetRootUIHierarchy(deviceID); err == nil {
                rcs.sendWebSocketMessage(conn, &RootWebSocketMessage{
                    Type:      "ui_tree_update",
                    DeviceID:  deviceID,
                    Protocol:  "websocket",
                    Payload:   uiTree,
                    Priority:  "medium",
                    Timestamp: time.Now().UnixMilli(),
                })
            }
            
        case <-heartbeatTicker.C:
            // 发送Root设备状态心跳
            if device, err := rcs.unifiedRootDeviceManager.GetRootDevice(deviceID); err == nil {
                rcs.sendWebSocketMessage(conn, &RootWebSocketMessage{
                    Type:      "heartbeat",
                    DeviceID:  deviceID,
                    Protocol:  "websocket",
                    Payload:   map[string]interface{}{
                        "status": device.Status,
                        "services": device.EnabledServices,
                        "last_seen": device.LastSeen.Unix(),
                    },
                    Priority:  "low",
                    Timestamp: time.Now().UnixMilli(),
                })
            }
        }
    }
}

func (rcs *RootCommunicationService) handleRootDeviceControlMessage(deviceID string, msg *RootDeviceControlMessage) error {
    switch msg.Type {
    case "ui_action":
        if msg.UIAction == nil {
            return fmt.Errorf("missing UI action data")
        }
        
        // 转换为uiautomator2操作格式
        action := uiautomator2.UIAction{
            Type:     msg.UIAction.ActionType,
            X:        msg.UIAction.X,
            Y:        msg.UIAction.Y,
            FromX:    msg.UIAction.FromX,
            FromY:    msg.UIAction.FromY,
            ToX:      msg.UIAction.ToX,
            ToY:      msg.UIAction.ToY,
            Text:     msg.UIAction.Text,
            Duration: msg.UIAction.Duration,
            KeyCode:  msg.UIAction.KeyCode,
            NodeID:   msg.UIAction.NodeID,
        }
        
        return rcs.unifiedRootDeviceManager.ExecuteRootUIAction(deviceID, action)
        
    case "screen_capture":
        if msg.ScreenCap == nil {
            return fmt.Errorf("missing screen capture data")
        }
        
        // 根据截图类型执行不同的Root权限截图操作
        var screenshotData []byte
        var err error
        
        switch msg.ScreenCap.CaptureType {
        case "full":
            screenshotData, err = rcs.unifiedRootDeviceManager.TakeRootScreenshot(deviceID)
        case "framebuffer":
            // Root权限直接访问framebuffer
            screenshotData, err = rcs.captureRootFramebuffer(deviceID)
        case "crop":
            // Root权限区域截图
            screenshotData, err = rcs.captureRootCropArea(deviceID, msg.ScreenCap.Area)
        default:
            return fmt.Errorf("unsupported capture type: %s", msg.ScreenCap.CaptureType)
        }
        
        if err != nil {
            return fmt.Errorf("screen capture failed: %w", err)
        }
        
        // 发送截图结果
        rcs.BroadcastToRootDevice(deviceID, "screen_capture_result", map[string]interface{}{
            "capture_type": msg.ScreenCap.CaptureType,
            "data": screenshotData,
            "format": msg.ScreenCap.Format,
        })
        
        return nil
        
    case "shell_command":
        if msg.ShellCmd == nil {
            return fmt.Errorf("missing shell command data")
        }
        
        // 执行Root权限shell命令
        output, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, msg.ShellCmd.Command)
        if err != nil {
            return fmt.Errorf("shell command failed: %w", err)
        }
        
        // 发送命令执行结果
        rcs.BroadcastToRootDevice(deviceID, "shell_command_result", map[string]interface{}{
            "command": msg.ShellCmd.Command,
            "output": output,
        })
        
        return nil
        
    case "file_transfer":
        if msg.FileOp == nil {
            return fmt.Errorf("missing file operation data")
        }
        
        // Root权限文件操作
        return rcs.handleRootFileOperation(deviceID, msg.FileOp)
        
    default:
        return fmt.Errorf("unknown control message type: %s", msg.Type)
    }
}

func (rcs *RootCommunicationService) captureRootFramebuffer(deviceID string) ([]byte, error) {
    // Root权限直接访问/dev/graphics/fb0
    fbCommand := "su -c \"cat /dev/graphics/fb0\""
    fbData, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, fbCommand)
    if err != nil {
        return nil, fmt.Errorf("framebuffer capture failed: %w", err)
    }
    
    return []byte(fbData), nil
}

func (rcs *RootCommunicationService) captureRootCropArea(deviceID string, area *RootCropArea) ([]byte, error) {
    // 使用Root权限screencap命令实现区域截图
    cropCommand := fmt.Sprintf(
        "su -c \"screencap -p | convert - -crop %dx%d+%d+%d png:-\"", 
        area.Width, area.Height, area.X, area.Y)
    
    cropData, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, cropCommand)
    if err != nil {
        return nil, fmt.Errorf("crop capture failed: %w", err)
    }
    
    return []byte(cropData), nil
}

func (rcs *RootCommunicationService) handleRootFileOperation(deviceID string, fileOp *RootFileOpRequest) error {
    switch fileOp.Operation {
    case "upload":
        // 通过WebSocket上传文件到Root设备
        return fmt.Errorf("file upload not yet implemented")
    case "download":
        // 从 Root设备下载文件
        return fmt.Errorf("file download not yet implemented")
    case "delete":
        deleteCmd := fmt.Sprintf("rm %s %s", 
            map[bool]string{true: "-rf", false: "-f"}[fileOp.Recursive], 
            fileOp.RemotePath)
        _, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, deleteCmd)
        return err
    case "chmod":
        chmodCmd := fmt.Sprintf("chmod %s %s", fileOp.Permissions, fileOp.RemotePath)
        _, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, chmodCmd)
        return err
    case "chown":
        chownCmd := fmt.Sprintf("chown %s %s", fileOp.Owner, fileOp.RemotePath)
        _, err := rcs.unifiedRootDeviceManager.ExecuteRootShellCommand(deviceID, chownCmd)
        return err
    default:
        return fmt.Errorf("unsupported file operation: %s", fileOp.Operation)
    }
}

func (rcs *RootCommunicationService) sendWebSocketMessage(conn *websocket.Conn, msg *RootWebSocketMessage) error {
    return conn.WriteJSON(msg)
}

func (rcs *RootCommunicationService) handleWebSocketBroadcast(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case msg := <-rcs.webSocketBroadcast:
            rcs.connectionMutex.RLock()
            if conn, exists := rcs.wsConnections[msg.DeviceID]; exists {
                if err := rcs.sendWebSocketMessage(conn, msg); err != nil {
                    rcs.logger.Error("Failed to send WebSocket message",
                        zap.String("device_id", msg.DeviceID),
                        zap.Error(err))
                }
            }
            rcs.connectionMutex.RUnlock()
        }
    }
}

func (rcs *RootCommunicationService) handleWebRTCVideoBroadcast(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        case videoMsg := <-rcs.webRTCVideoBroadcast:
            rcs.connectionMutex.RLock()
            if pc, exists := rcs.webrtcConnections[videoMsg.DeviceID]; exists {
                // 通过WebRTC发送视频帧（实现略）
                _ = pc // TODO: 实现WebRTC视频帧发送
            }
            rcs.connectionMutex.RUnlock()
        }
    }
}

func (rcs *RootCommunicationService) handleRootDeviceEvents(ctx context.Context, eventChan <-chan *RootDeviceEvent) {
    for {
        select {
        case <-ctx.Done():
            return
        case event := <-eventChan:
            // 广播Root设备事件给所有客户端
            rcs.BroadcastToRootDevice(event.Device.DeviceID, "root_device_event", map[string]interface{}{
                "event_type": event.Type,
                "device": event.Device,
                "timestamp": event.Timestamp.Unix(),
            })
        }
    }
}

// 公共API方法
func (rcs *RootCommunicationService) BroadcastToRootDevice(deviceID, msgType string, payload interface{}) {
    msg := &RootWebSocketMessage{
        Type:      msgType,
        DeviceID:  deviceID,
        Protocol:  "websocket",
        Payload:   payload,
        Priority:  "medium",
        Timestamp: time.Now().UnixMilli(),
    }
    
    select {
    case rcs.webSocketBroadcast <- msg:
    default:
        rcs.logger.Warn("WebSocket broadcast queue full, dropping message",
            zap.String("device_id", deviceID),
            zap.String("msg_type", msgType))
    }
}

func (rcs *RootCommunicationService) BroadcastRootVideoFrame(deviceID string, videoFrame interface{}) {
    videoMsg := &RootWebRTCVideoMessage{
        DeviceID:    deviceID,
        VideoFrame:  videoFrame,
        Protocol:    "webrtc",
        Timestamp:   time.Now().UnixMilli(),
    }
    
    select {
    case rcs.webRTCVideoBroadcast <- videoMsg:
    default:
        rcs.logger.Warn("WebRTC video broadcast queue full, dropping frame",
            zap.String("device_id", deviceID))
    }
}
```

```go
// internal/service/communication_service.go
package service

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "go.uber.org/zap"
)

type CommunicationService struct {
    deviceManager *RootDeviceManager
    wsUpgrader    websocket.Upgrader
    wsConnections map[string]*websocket.Conn // deviceID -> connection
    logger        *zap.Logger
}

type WebSocketMessage struct {
    Type      string      `json:"type"`
    DeviceID  string      `json:"device_id"`
    Payload   interface{} `json:"payload"`
    Timestamp int64       `json:"timestamp"`
}

func NewCommunicationService(deviceManager *RootDeviceManager, logger *zap.Logger) *CommunicationService {
    return &CommunicationService{
        deviceManager: deviceManager,
        wsUpgrader: websocket.Upgrader{
            CheckOrigin: func(r *http.Request) bool {
                return true // 在生产环境中需要更严格的检查
            },
        },
        wsConnections: make(map[string]*websocket.Conn),
        logger:        logger,
    }
}

func (cs *CommunicationService) HandleWebSocketConnection(c *gin.Context) {
    deviceID := c.Param("device_id")
    
    conn, err := cs.wsUpgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        cs.logger.Error("Failed to upgrade WebSocket", zap.Error(err))
        return
    }
    defer conn.Close()
    
    cs.wsConnections[deviceID] = conn
    defer delete(cs.wsConnections, deviceID)
    
    cs.logger.Info("WebSocket connection established", zap.String("device_id", deviceID))
    
    // 启动屏幕流传输
    go cs.startScreenStream(deviceID, conn)
    
    // 处理客户端消息
    for {
        var msg WebSocketMessage
        if err := conn.ReadJSON(&msg); err != nil {
            cs.logger.Error("Failed to read WebSocket message", zap.Error(err))
            break
        }
        
        if err := cs.handleWebSocketMessage(deviceID, &msg); err != nil {
            cs.logger.Error("Failed to handle WebSocket message", zap.Error(err))
        }
    }
}

func (cs *CommunicationService) startScreenStream(deviceID string, conn *websocket.Conn) {
    device, err := cs.deviceManager.GetRootDevice(deviceID)
    if err != nil {
        cs.logger.Error("Device not found for screen stream", zap.String("device_id", deviceID))
        return
    }
    
    // 获取scrcpy会话
    session := device.ScrcpySession
    if session == nil {
        cs.logger.Error("No scrcpy session for device", zap.String("device_id", deviceID))
        return
    }
    
    // 启动视频流处理
    frameChannel := make(chan *scrcpy.ScrcpyVideoFrame, 10)
    go cs.deviceManager.scrcpy.StreamVideoFrames(device.Serial, frameChannel)
    
    for frame := range frameChannel {
        message := WebSocketMessage{
            Type:      "screen_frame",
            DeviceID:  deviceID,
            Payload:   frame,
            Timestamp: frame.Timestamp,
        }
        
        if err := conn.WriteJSON(message); err != nil {
            cs.logger.Error("Failed to send screen frame", zap.Error(err))
            break
        }
    }
}

func (cs *CommunicationService) handleWebSocketMessage(deviceID string, msg *WebSocketMessage) error {
    switch msg.Type {
    case "ui_action":
        var action uiautomator2.UIAction
        if err := json.Unmarshal([]byte(fmt.Sprintf("%v", msg.Payload)), &action); err != nil {
            return fmt.Errorf("failed to parse UI action: %w", err)
        }
        
        return cs.deviceManager.ExecuteRootUIAction(deviceID, action)
        
    case "get_ui_hierarchy":
        hierarchy, err := cs.deviceManager.GetRootUIHierarchy(deviceID)
        if err != nil {
            return err
        }
        
        response := WebSocketMessage{
            Type:      "ui_hierarchy",
            DeviceID:  deviceID,
            Payload:   hierarchy,
            Timestamp: time.Now().UnixMilli(),
        }
        
        if conn, exists := cs.wsConnections[deviceID]; exists {
            return conn.WriteJSON(response)
        }
        
    case "take_screenshot":
        screenshot, err := cs.deviceManager.TakeScreenshot(deviceID)
        if err != nil {
            return err
        }
        
        response := WebSocketMessage{
            Type:      "screenshot",
            DeviceID:  deviceID,
            Payload:   screenshot,
            Timestamp: time.Now().UnixMilli(),
        }
        
        if conn, exists := cs.wsConnections[deviceID]; exists {
            return conn.WriteJSON(response)
        }
    }
    
    return nil
}

func (cs *CommunicationService) BroadcastToDevice(deviceID string, msgType string, payload interface{}) error {
    if conn, exists := cs.wsConnections[deviceID]; exists {
        message := WebSocketMessage{
            Type:      msgType,
            DeviceID:  deviceID,
            Payload:   payload,
            Timestamp: time.Now().UnixMilli(),
        }
        
        return conn.WriteJSON(message)
    }
    
    return fmt.Errorf("no WebSocket connection for device %s", deviceID)
}
```

这个设备集成指南完整地展示了Android Root设备的深度集成方案，包括：

1. **Root权限ADB客户端** - 实现Root级别的设备控制和管理
2. **scrcpy源码集成** - 提供高性能屏幕镜像和H.264视频流处理
3. **uiautomator2源码集成** - 实现系统级UI节点解析和操作
4. **统一Root设备管理器** - 整合scrcpy和uiautomator2服务的完整设备管理
5. **WebSocket + WebRTC通信** - 支持实时屏幕传输和控制指令的双协议通信

通过Root权限的深度集成，系统可以实现比标准Android应用更强大的设备控制和UI分析能力。