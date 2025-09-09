package websocket

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Server WebSocket服务器
type Server struct {
	manager     *Manager
	router      *Router
	handlers    *Handlers
	upgrader    *websocket.Upgrader
	logger      *zap.Logger
	config      ServerConfig
	httpServer  *http.Server
	mux         *http.ServeMux
	middleware  []func(http.Handler) http.Handler
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	started     bool
	mutex       sync.RWMutex
}

// ServerConfig WebSocket服务器配置
type ServerConfig struct {
	Host              string        `json:"host" mapstructure:"host"`
	Port              int           `json:"port" mapstructure:"port"`
	Path              string        `json:"path" mapstructure:"path"`
	ReadBufferSize    int           `json:"read_buffer_size" mapstructure:"read_buffer_size"`
	WriteBufferSize   int           `json:"write_buffer_size" mapstructure:"write_buffer_size"`
	HandshakeTimeout  time.Duration `json:"handshake_timeout" mapstructure:"handshake_timeout"`
	ReadTimeout       time.Duration `json:"read_timeout" mapstructure:"read_timeout"`
	WriteTimeout      time.Duration `json:"write_timeout" mapstructure:"write_timeout"`
	PingInterval      time.Duration `json:"ping_interval" mapstructure:"ping_interval"`
	PongTimeout       time.Duration `json:"pong_timeout" mapstructure:"pong_timeout"`
	MaxConnections    int           `json:"max_connections" mapstructure:"max_connections"`
	MaxMessageSize    int64         `json:"max_message_size" mapstructure:"max_message_size"`
	EnableCompression bool          `json:"enable_compression" mapstructure:"enable_compression"`
	CheckOrigin       bool          `json:"check_origin" mapstructure:"check_origin"`
	AllowedOrigins    []string      `json:"allowed_origins" mapstructure:"allowed_origins"`
	EnableCORS        bool          `json:"enable_cors" mapstructure:"enable_cors"`
	CORSOrigins       []string      `json:"cors_origins" mapstructure:"cors_origins"`
	EnableMetrics     bool          `json:"enable_metrics" mapstructure:"enable_metrics"`
	MetricsPath       string        `json:"metrics_path" mapstructure:"metrics_path"`
	EnableHealthCheck bool          `json:"enable_health_check" mapstructure:"enable_health_check"`
	HealthCheckPath   string        `json:"health_check_path" mapstructure:"health_check_path"`
	TLSEnabled        bool          `json:"tls_enabled" mapstructure:"tls_enabled"`
	TLSCertFile       string        `json:"tls_cert_file" mapstructure:"tls_cert_file"`
	TLSKeyFile        string        `json:"tls_key_file" mapstructure:"tls_key_file"`
}

// DefaultServerConfig 默认服务器配置
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Host:              "0.0.0.0",
		Port:              8080,
		Path:              "/ws",
		ReadBufferSize:    4096,
		WriteBufferSize:   4096,
		HandshakeTimeout:  10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      10 * time.Second,
		PingInterval:      54 * time.Second,
		PongTimeout:       10 * time.Second,
		MaxConnections:    1000,
		MaxMessageSize:    1024 * 1024, // 1MB
		EnableCompression: true,
		CheckOrigin:       false,
		AllowedOrigins:    []string{},
		EnableCORS:        true,
		CORSOrigins:       []string{"*"},
		EnableMetrics:     true,
		MetricsPath:       "/metrics",
		EnableHealthCheck: true,
		HealthCheckPath:   "/health",
		TLSEnabled:        false,
	}
}

// NewServer 创建WebSocket服务器
func NewServer(config ServerConfig, logger *zap.Logger) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	
	// 创建管理器
	manager := NewManager(logger)
	
	// 创建路由器
	router := NewRouter(logger)
	
	// 添加全局中间件
	router.Use(LoggingMiddleware(logger))
	router.Use(RecoveryMiddleware(logger))
	router.Use(ValidateMiddleware())
	router.Use(MetricsMiddleware())
	router.Use(TimeoutMiddleware(30 * time.Second))
	router.Use(RateLimitMiddleware(100, time.Minute)) // 每分钟最多100个请求
	
	// 创建处理器
	handlers := NewHandlers(logger)
	handlers.RegisterRoutes(router)
	
	// 创建WebSocket升级器
	upgrader := &websocket.Upgrader{
		ReadBufferSize:    config.ReadBufferSize,
		WriteBufferSize:   config.WriteBufferSize,
		HandshakeTimeout:  config.HandshakeTimeout,
		EnableCompression: config.EnableCompression,
		CheckOrigin:       createOriginChecker(config),
	}
	
	// 创建HTTP多路复用器
	mux := http.NewServeMux()
	
	server := &Server{
		manager:  manager,
		router:   router,
		handlers: handlers,
		upgrader: upgrader,
		logger:   logger,
		config:   config,
		mux:      mux,
		ctx:      ctx,
		cancel:   cancel,
	}
	
	// 注册路由
	server.registerRoutes()
	
	return server
}

// Start 启动服务器
func (s *Server) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if s.started {
		return fmt.Errorf("服务器已经启动")
	}
	
	// 启动管理器
	s.manager.Start()
	
	// 创建HTTP服务器
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.applyMiddleware(s.mux),
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
	}
	
	s.started = true
	
	s.logger.Info("WebSocket服务器启动",
		zap.String("address", addr),
		zap.String("path", s.config.Path),
		zap.Bool("tls_enabled", s.config.TLSEnabled),
	)
	
	// 启动HTTP服务器
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		
		var err error
		if s.config.TLSEnabled {
			err = s.httpServer.ListenAndServeTLS(s.config.TLSCertFile, s.config.TLSKeyFile)
		} else {
			err = s.httpServer.ListenAndServe()
		}
		
		if err != nil && err != http.ErrServerClosed {
			s.logger.Error("HTTP服务器启动失败", zap.Error(err))
		}
	}()
	
	// 启动健康检查
	if s.config.EnableHealthCheck {
		s.wg.Add(1)
		go s.runHealthCheck()
	}
	
	return nil
}

// Stop 停止服务器
func (s *Server) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if !s.started {
		return fmt.Errorf("服务器未启动")
	}
	
	s.logger.Info("正在停止WebSocket服务器...")
	
	// 取消上下文
	s.cancel()
	
	// 停止HTTP服务器
	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		
		if err := s.httpServer.Shutdown(ctx); err != nil {
			s.logger.Error("HTTP服务器停止失败", zap.Error(err))
		}
	}
	
	// 停止管理器
	s.manager.Stop()
	
	// 等待所有goroutine结束
	s.wg.Wait()
	
	s.started = false
	s.logger.Info("WebSocket服务器已停止")
	
	return nil
}

// IsRunning 检查服务器是否正在运行
func (s *Server) IsRunning() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.started
}

// GetManager 获取连接管理器
func (s *Server) GetManager() *Manager {
	return s.manager
}

// GetRouter 获取路由器
func (s *Server) GetRouter() *Router {
	return s.router
}

// AddMiddleware 添加HTTP中间件
func (s *Server) AddMiddleware(middleware func(http.Handler) http.Handler) {
	s.middleware = append(s.middleware, middleware)
}

// registerRoutes 注册HTTP路由
func (s *Server) registerRoutes() {
	// WebSocket端点
	s.mux.HandleFunc(s.config.Path, s.handleWebSocket)
	
	// 健康检查端点
	if s.config.EnableHealthCheck {
		s.mux.HandleFunc(s.config.HealthCheckPath, s.handleHealthCheck)
	}
	
	// 指标端点
	if s.config.EnableMetrics {
		s.mux.HandleFunc(s.config.MetricsPath, s.handleMetrics)
	}
	
	// API端点
	s.mux.HandleFunc("/api/connections", s.handleConnectionsAPI)
	s.mux.HandleFunc("/api/devices", s.handleDevicesAPI)
	s.mux.HandleFunc("/api/stats", s.handleStatsAPI)
}

// handleWebSocket 处理WebSocket升级请求
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 检查连接数限制
	if s.manager.connectionPool.Size() >= s.config.MaxConnections {
		s.logger.Warn("连接数已达上限",
			zap.Int("current_connections", s.manager.connectionPool.Size()),
			zap.Int("max_connections", s.config.MaxConnections),
		)
		http.Error(w, "连接数已达上限", http.StatusServiceUnavailable)
		return
	}
	
	// 设置CORS头
	if s.config.EnableCORS {
		s.setCORSHeaders(w, r)
	}
	
	// 升级WebSocket连接
	wsConn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("WebSocket升级失败", zap.Error(err))
		return
	}
	
	// 设置WebSocket参数
	if s.config.MaxMessageSize > 0 {
		wsConn.SetReadLimit(s.config.MaxMessageSize)
	}
	
	// 创建连接对象
	conn := NewConnection(wsConn, r, s.logger)
	
	// 注册连接
	s.manager.register <- conn
	
	// 启动连接处理
	go s.handleConnection(conn)
}

// handleConnection 处理单个连接
func (s *Server) handleConnection(conn *Connection) {
	defer func() {
		if r := recover(); r != nil {
			s.logger.Error("连接处理发生panic",
				zap.String("connection_id", conn.ID),
				zap.Any("panic", r),
			)
		}
		// 注销连接
		s.manager.unregister <- conn
	}()
	
	// 启动连接处理
	conn.Start(s.handleMessage, s.manager.unregister)
}

// handleMessage 处理接收到的消息
func (s *Server) handleMessage(conn *Connection, msg *Message) {
	// 使用路由器处理消息
	s.router.Route(conn, msg)
}

// handleHealthCheck 处理健康检查请求
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	stats := s.manager.GetConnectionStats()
	
	health := map[string]interface{}{
		"status": "ok",
		"timestamp": time.Now().Unix(),
		"connections": stats,
		"uptime": time.Since(time.Now()).Seconds(), // TODO: 记录启动时间
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(health); err != nil {
		s.logger.Error("编码健康检查响应失败", zap.Error(err))
	}
}

// handleMetrics 处理指标请求
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	stats := s.manager.connectionPool.GetConnectionStats()
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		s.logger.Error("编码指标响应失败", zap.Error(err))
	}
}

// handleConnectionsAPI 处理连接API请求
func (s *Server) handleConnectionsAPI(w http.ResponseWriter, r *http.Request) {
	connections := s.manager.connectionPool.GetAll()
	
	// 转换为连接信息
	connInfos := make([]*ConnectionInfo, 0, len(connections))
	for _, conn := range connections {
		connInfos = append(connInfos, conn.GetStats())
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(connInfos); err != nil {
		s.logger.Error("编码连接信息失败", zap.Error(err))
	}
}

// handleDevicesAPI 处理设备API请求
func (s *Server) handleDevicesAPI(w http.ResponseWriter, r *http.Request) {
	devices := s.manager.GetConnectedDevices()
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(devices); err != nil {
		s.logger.Error("编码设备信息失败", zap.Error(err))
	}
}

// handleStatsAPI 处理统计API请求
func (s *Server) handleStatsAPI(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"connections": s.manager.GetConnectionStats(),
		"detailed": s.manager.connectionPool.GetConnectionStats(),
		"devices": s.manager.GetConnectedDevices(),
		"queue_size": s.manager.messageQueue.Size(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		s.logger.Error("编码统计信息失败", zap.Error(err))
	}
}

// runHealthCheck 运行健康检查
func (s *Server) runHealthCheck() {
	defer s.wg.Done()
	
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			// 清理死连接
			cleaned := s.manager.connectionPool.CleanupDeadConnections()
			if cleaned > 0 {
				s.logger.Info("清理死连接", zap.Int("count", cleaned))
			}
		}
	}
}

// applyMiddleware 应用HTTP中间件
func (s *Server) applyMiddleware(handler http.Handler) http.Handler {
	for i := len(s.middleware) - 1; i >= 0; i-- {
		handler = s.middleware[i](handler)
	}
	return handler
}

// setCORSHeaders 设置CORS头
func (s *Server) setCORSHeaders(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	
	// 检查是否允许该origin
	if s.isOriginAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	
	// 处理预检请求
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
	}
}

// isOriginAllowed 检查origin是否被允许
func (s *Server) isOriginAllowed(origin string) bool {
	if len(s.config.CORSOrigins) == 0 {
		return true
	}
	
	for _, allowed := range s.config.CORSOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	
	return false
}

// createOriginChecker 创建origin检查器
func createOriginChecker(config ServerConfig) func(*http.Request) bool {
	if !config.CheckOrigin {
		return func(*http.Request) bool { return true }
	}
	
	return func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		
		if len(config.AllowedOrigins) == 0 {
			return true
		}
		
		for _, allowed := range config.AllowedOrigins {
			if allowed == "*" || allowed == origin {
				return true
			}
		}
		
		return false
	}
}

// Broadcast 广播消息给所有连接
func (s *Server) Broadcast(message *Message) {
	s.manager.BroadcastToAll(message)
}

// BroadcastToDevices 广播消息给所有设备
func (s *Server) BroadcastToDevices(message *Message) {
	s.manager.BroadcastToDevices(message)
}

// BroadcastToClients 广播消息给所有客户端
func (s *Server) BroadcastToClients(message *Message) {
	s.manager.broadcastToClients(message)
}

// SendToDevice 发送消息给指定设备
func (s *Server) SendToDevice(deviceSerial string, message *Message) error {
	return s.manager.SendToDevice(deviceSerial, message)
}

// SendToClient 发送消息给指定客户端
func (s *Server) SendToClient(clientID string, message *Message) error {
	return s.manager.SendToClient(clientID, message)
}

// GetConnections 获取所有连接
func (s *Server) GetConnections() []*Connection {
	return s.manager.connectionPool.GetAll()
}

// GetConnection 获取指定连接
func (s *Server) GetConnection(connID string) (*Connection, bool) {
	return s.manager.connectionPool.Get(connID)
}

// GetConnectedDevices 获取已连接设备列表
func (s *Server) GetConnectedDevices() []string {
	return s.manager.GetConnectedDevices()
}

// IsDeviceConnected 检查设备是否已连接
func (s *Server) IsDeviceConnected(deviceSerial string) bool {
	return s.manager.IsDeviceConnected(deviceSerial)
}

// GetStats 获取服务器统计信息
func (s *Server) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"server": map[string]interface{}{
			"running": s.IsRunning(),
			"config":  s.config,
		},
		"connections": s.manager.GetConnectionStats(),
		"detailed":    s.manager.connectionPool.GetConnectionStats(),
		"devices":     s.manager.GetConnectedDevices(),
		"queue_size":  s.manager.messageQueue.Size(),
	}
}