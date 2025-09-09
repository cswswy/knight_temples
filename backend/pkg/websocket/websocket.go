// Package websocket 提供WebSocket服务器和连接管理功能
package websocket

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// Version WebSocket包版本
const Version = "1.0.0"

// 包级别常量定义
const (
	// 默认配置值
	DefaultHost              = "0.0.0.0"
	DefaultPort              = 8080
	DefaultPath              = "/ws"
	DefaultMaxConnections    = 1000
	DefaultMaxMessageSize    = 1024 * 1024 // 1MB
	DefaultReadBufferSize    = 4096
	DefaultWriteBufferSize   = 4096
	DefaultHandshakeTimeout  = 10 * time.Second
	DefaultReadTimeout       = 60 * time.Second
	DefaultWriteTimeout      = 10 * time.Second
	DefaultPingInterval      = 54 * time.Second
	DefaultPongTimeout       = 10 * time.Second
	DefaultQueueSize         = 1000
	DefaultWorkers           = 4
	DefaultHealthCheckInterval = 30 * time.Second
)

// WebSocketService WebSocket服务接口
type WebSocketService interface {
	// 服务生命周期
	Start() error
	Stop() error
	IsRunning() bool
	
	// 连接管理
	GetConnections() []*Connection
	GetConnection(connID string) (*Connection, bool)
	GetConnectedDevices() []string
	IsDeviceConnected(deviceSerial string) bool
	
	// 消息发送
	Broadcast(message *Message)
	BroadcastToDevices(message *Message)
	BroadcastToClients(message *Message)
	SendToDevice(deviceSerial string, message *Message) error
	SendToClient(clientID string, message *Message) error
	
	// 统计信息
	GetStats() map[string]interface{}
}

// WebSocketServerBuilder WebSocket服务器构建器
type WebSocketServerBuilder struct {
	config     ServerConfig
	logger     *zap.Logger
	middleware []func(Handler) Handler
}

// NewWebSocketServerBuilder 创建服务器构建器
func NewWebSocketServerBuilder() *WebSocketServerBuilder {
	return &WebSocketServerBuilder{
		config:     DefaultServerConfig(),
		middleware: make([]func(Handler) Handler, 0),
	}
}

// WithLogger 设置日志记录器
func (b *WebSocketServerBuilder) WithLogger(logger *zap.Logger) *WebSocketServerBuilder {
	b.logger = logger
	return b
}

// WithConfig 设置配置
func (b *WebSocketServerBuilder) WithConfig(config ServerConfig) *WebSocketServerBuilder {
	b.config = config
	return b
}

// WithHost 设置主机地址
func (b *WebSocketServerBuilder) WithHost(host string) *WebSocketServerBuilder {
	b.config.Host = host
	return b
}

// WithPort 设置端口
func (b *WebSocketServerBuilder) WithPort(port int) *WebSocketServerBuilder {
	b.config.Port = port
	return b
}

// WithPath 设置WebSocket路径
func (b *WebSocketServerBuilder) WithPath(path string) *WebSocketServerBuilder {
	b.config.Path = path
	return b
}

// WithMaxConnections 设置最大连接数
func (b *WebSocketServerBuilder) WithMaxConnections(max int) *WebSocketServerBuilder {
	b.config.MaxConnections = max
	return b
}

// WithTLS 启用TLS
func (b *WebSocketServerBuilder) WithTLS(certFile, keyFile string) *WebSocketServerBuilder {
	b.config.TLSEnabled = true
	b.config.TLSCertFile = certFile
	b.config.TLSKeyFile = keyFile
	return b
}

// WithCORS 设置CORS
func (b *WebSocketServerBuilder) WithCORS(origins []string) *WebSocketServerBuilder {
	b.config.EnableCORS = true
	b.config.CORSOrigins = origins
	return b
}

// WithMiddleware 添加中间件
func (b *WebSocketServerBuilder) WithMiddleware(middleware func(Handler) Handler) *WebSocketServerBuilder {
	b.middleware = append(b.middleware, middleware)
	return b
}

// Build 构建WebSocket服务器
func (b *WebSocketServerBuilder) Build() *Server {
	if b.logger == nil {
		b.logger = zap.NewNop()
	}
	
	server := NewServer(b.config, b.logger)
	
	// 应用中间件
	for _, mw := range b.middleware {
		server.GetRouter().Use(mw)
	}
	
	return server
}

// QuickStart 快速启动WebSocket服务器
func QuickStart(config ServerConfig, logger *zap.Logger) (*Server, error) {
	server := NewWebSocketServerBuilder().
		WithConfig(config).
		WithLogger(logger).
		Build()
	
	if err := server.Start(); err != nil {
		return nil, err
	}
	
	return server, nil
}

// QuickStartWithDefaults 使用默认配置快速启动
func QuickStartWithDefaults(logger *zap.Logger) (*Server, error) {
	config := DefaultServerConfig()
	return QuickStart(config, logger)
}

// 服务管理器
type ServiceManager struct {
	servers map[string]*Server
	logger  *zap.Logger
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewServiceManager 创建服务管理器
func NewServiceManager(logger *zap.Logger) *ServiceManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &ServiceManager{
		servers: make(map[string]*Server),
		logger:  logger,
		ctx:     ctx,
		cancel:  cancel,
	}
}

// AddServer 添加服务器
func (sm *ServiceManager) AddServer(name string, server *Server) {
	sm.servers[name] = server
}

// RemoveServer 移除服务器
func (sm *ServiceManager) RemoveServer(name string) {
	if server, exists := sm.servers[name]; exists {
		server.Stop()
		delete(sm.servers, name)
	}
}

// StartAll 启动所有服务器
func (sm *ServiceManager) StartAll() error {
	for name, server := range sm.servers {
		if err := server.Start(); err != nil {
			sm.logger.Error("启动WebSocket服务器失败",
				zap.String("server", name),
				zap.Error(err),
			)
			return err
		}
		
		sm.logger.Info("WebSocket服务器启动成功",
			zap.String("server", name),
		)
	}
	return nil
}

// StopAll 停止所有服务器
func (sm *ServiceManager) StopAll() error {
	var lastErr error
	
	for name, server := range sm.servers {
		if err := server.Stop(); err != nil {
			sm.logger.Error("停止WebSocket服务器失败",
				zap.String("server", name),
				zap.Error(err),
			)
			lastErr = err
		} else {
			sm.logger.Info("WebSocket服务器停止成功",
				zap.String("server", name),
			)
		}
	}
	
	return lastErr
}

// GetServer 获取指定服务器
func (sm *ServiceManager) GetServer(name string) (*Server, bool) {
	server, exists := sm.servers[name]
	return server, exists
}

// GetAllServers 获取所有服务器
func (sm *ServiceManager) GetAllServers() map[string]*Server {
	result := make(map[string]*Server)
	for name, server := range sm.servers {
		result[name] = server
	}
	return result
}

// Close 关闭服务管理器
func (sm *ServiceManager) Close() error {
	sm.cancel()
	return sm.StopAll()
}

// 监控和指标
type Metrics struct {
	TotalConnections    int64            `json:"total_connections"`
	ActiveConnections   int64            `json:"active_connections"`
	DeviceConnections   int64            `json:"device_connections"`
	ClientConnections   int64            `json:"client_connections"`
	MessagesSent        int64            `json:"messages_sent"`
	MessagesReceived    int64            `json:"messages_received"`
	QueueSize          int64            `json:"queue_size"`
	ServerStats        map[string]interface{} `json:"server_stats"`
	Uptime             time.Duration    `json:"uptime"`
	LastUpdated        time.Time        `json:"last_updated"`
}

// MonitoringService 监控服务
type MonitoringService struct {
	servers   map[string]*Server
	metrics   *Metrics
	startTime time.Time
	logger    *zap.Logger
	ticker    *time.Ticker
	stopCh    chan struct{}
}

// NewMonitoringService 创建监控服务
func NewMonitoringService(logger *zap.Logger, interval time.Duration) *MonitoringService {
	return &MonitoringService{
		servers:   make(map[string]*Server),
		metrics:   &Metrics{ServerStats: make(map[string]interface{})},
		startTime: time.Now(),
		logger:    logger,
		ticker:    time.NewTicker(interval),
		stopCh:    make(chan struct{}),
	}
}

// AddServer 添加监控的服务器
func (ms *MonitoringService) AddServer(name string, server *Server) {
	ms.servers[name] = server
}

// Start 启动监控
func (ms *MonitoringService) Start() {
	go ms.collectMetrics()
}

// Stop 停止监控
func (ms *MonitoringService) Stop() {
	ms.ticker.Stop()
	close(ms.stopCh)
}

// GetMetrics 获取当前指标
func (ms *MonitoringService) GetMetrics() *Metrics {
	ms.metrics.Uptime = time.Since(ms.startTime)
	ms.metrics.LastUpdated = time.Now()
	return ms.metrics
}

// collectMetrics 收集指标数据
func (ms *MonitoringService) collectMetrics() {
	for {
		select {
		case <-ms.ticker.C:
			ms.updateMetrics()
		case <-ms.stopCh:
			return
		}
	}
}

// updateMetrics 更新指标数据
func (ms *MonitoringService) updateMetrics() {
	var totalConnections, deviceConnections, clientConnections int64
	var messagesSent, messagesReceived int64
	var queueSize int64
	
	serverStats := make(map[string]interface{})
	
	for name, server := range ms.servers {
		if !server.IsRunning() {
			continue
		}
		
		stats := server.GetStats()
		serverStats[name] = stats
		
		connections := server.GetConnections()
		totalConnections += int64(len(connections))
		
		for _, conn := range connections {
			if conn.Type == ConnectionTypeDevice {
				deviceConnections++
			} else if conn.Type == ConnectionTypeClient {
				clientConnections++
			}
			messagesSent += conn.MessagesSent
			messagesReceived += conn.MessagesReceived
		}
		
		manager := server.GetManager()
		queueSize += int64(manager.messageQueue.Size())
	}
	
	ms.metrics.TotalConnections = totalConnections
	ms.metrics.ActiveConnections = totalConnections
	ms.metrics.DeviceConnections = deviceConnections
	ms.metrics.ClientConnections = clientConnections
	ms.metrics.MessagesSent = messagesSent
	ms.metrics.MessagesReceived = messagesReceived
	ms.metrics.QueueSize = queueSize
	ms.metrics.ServerStats = serverStats
}

// 包初始化函数
func init() {
	// 设置随机数种子
	rand.Seed(time.Now().UnixNano())
}

// GetVersion 获取包版本
func GetVersion() string {
	return Version
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() ServerConfig {
	return DefaultServerConfig()
}