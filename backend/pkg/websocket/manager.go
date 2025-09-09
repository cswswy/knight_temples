package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Manager WebSocket连接管理器
type Manager struct {
	connections    map[string]*Connection    // connectionID -> Connection
	deviceConns    map[string][]*Connection  // deviceSerial -> Connections
	clients        map[string]*Connection    // clientID -> Connection
	register       chan *Connection
	unregister     chan *Connection
	broadcast      chan *Message
	logger         *zap.Logger
	upgrader       *websocket.Upgrader
	connectionPool *ConnectionPool
	messageQueue   *MessageQueue
	mutex          sync.RWMutex
	ctx            context.Context
	cancel         context.CancelFunc
}

// NewManager 创建WebSocket管理器
func NewManager(logger *zap.Logger) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Manager{
		connections:  make(map[string]*Connection),
		deviceConns:  make(map[string][]*Connection),
		clients:      make(map[string]*Connection),
		register:     make(chan *Connection, 256),
		unregister:   make(chan *Connection, 256),
		broadcast:    make(chan *Message, 1024),
		logger:       logger,
		upgrader: &websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// 在生产环境中应该实现更严格的Origin检查
				return true
			},
		},
		connectionPool: NewConnectionPool(),
		messageQueue:   NewMessageQueue(1000),
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start 启动管理器
func (m *Manager) Start() {
	go m.run()
	go m.processMessageQueue()
	m.logger.Info("WebSocket管理器已启动")
}

// Stop 停止管理器
func (m *Manager) Stop() {
	m.cancel()
	
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 关闭所有连接
	for _, conn := range m.connections {
		conn.Close()
	}
	
	close(m.register)
	close(m.unregister)
	close(m.broadcast)
	
	m.logger.Info("WebSocket管理器已停止")
}

// run 运行主事件循环
func (m *Manager) run() {
	defer func() {
		if r := recover(); r != nil {
			m.logger.Error("WebSocket管理器运行时发生panic", zap.Any("panic", r))
		}
	}()
	
	ticker := time.NewTicker(30 * time.Second) // 心跳检查间隔
	defer ticker.Stop()
	
	for {
		select {
		case <-m.ctx.Done():
			return
			
		case conn := <-m.register:
			m.handleRegister(conn)
			
		case conn := <-m.unregister:
			m.handleUnregister(conn)
			
		case message := <-m.broadcast:
			m.handleBroadcast(message)
			
		case <-ticker.C:
			m.performHealthCheck()
		}
	}
}

// handleRegister 处理连接注册
func (m *Manager) handleRegister(conn *Connection) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	m.connections[conn.ID] = conn
	
	// 根据连接类型分类存储
	switch conn.Type {
	case ConnectionTypeDevice:
		m.deviceConns[conn.DeviceSerial] = append(m.deviceConns[conn.DeviceSerial], conn)
	case ConnectionTypeClient:
		m.clients[conn.ClientID] = conn
	}
	
	m.connectionPool.Add(conn)
	
	m.logger.Info("WebSocket连接已注册", 
		zap.String("connection_id", conn.ID),
		zap.String("type", string(conn.Type)),
		zap.String("device_serial", conn.DeviceSerial),
		zap.String("client_id", conn.ClientID),
		zap.String("remote_addr", conn.RemoteAddr),
	)
	
	// 发送连接成功消息
	welcomeMsg := &Message{
		Type:      MessageTypeSystem,
		Action:    "connection_established",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"connection_id": conn.ID,
			"server_time":   time.Now().Unix(),
			"capabilities":  []string{"scrcpy", "uiautomator", "device_control"},
		},
	}
	conn.Send(welcomeMsg)
}

// handleUnregister 处理连接注销
func (m *Manager) handleUnregister(conn *Connection) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 从主连接映射中删除
	delete(m.connections, conn.ID)
	
	// 从设备连接映射中删除
	if conn.Type == ConnectionTypeDevice && conn.DeviceSerial != "" {
		deviceConns := m.deviceConns[conn.DeviceSerial]
		for i, c := range deviceConns {
			if c.ID == conn.ID {
				m.deviceConns[conn.DeviceSerial] = append(deviceConns[:i], deviceConns[i+1:]...)
				break
			}
		}
		// 如果设备没有连接了，删除映射
		if len(m.deviceConns[conn.DeviceSerial]) == 0 {
			delete(m.deviceConns, conn.DeviceSerial)
		}
	}
	
	// 从客户端连接映射中删除
	if conn.Type == ConnectionTypeClient && conn.ClientID != "" {
		delete(m.clients, conn.ClientID)
	}
	
	m.connectionPool.Remove(conn.ID)
	
	m.logger.Info("WebSocket连接已注销", 
		zap.String("connection_id", conn.ID),
		zap.String("type", string(conn.Type)),
		zap.String("device_serial", conn.DeviceSerial),
		zap.Duration("duration", time.Since(conn.ConnectedAt)),
		zap.Int64("messages_sent", conn.MessagesSent),
		zap.Int64("messages_received", conn.MessagesReceived),
	)
}

// handleBroadcast 处理广播消息
func (m *Manager) handleBroadcast(message *Message) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	switch message.Target {
	case "all":
		// 广播给所有连接
		for _, conn := range m.connections {
			if conn.IsAlive() {
				conn.Send(message)
			}
		}
		
	case "devices":
		// 广播给所有设备
		for _, deviceConns := range m.deviceConns {
			for _, conn := range deviceConns {
				if conn.IsAlive() {
					conn.Send(message)
				}
			}
		}
		
	case "clients":
		// 广播给所有客户端
		for _, conn := range m.clients {
			if conn.IsAlive() {
				conn.Send(message)
			}
		}
		
	default:
		// 发送给特定目标
		if conn, exists := m.connections[message.Target]; exists && conn.IsAlive() {
			conn.Send(message)
		}
	}
}

// performHealthCheck 执行健康检查
func (m *Manager) performHealthCheck() {
	m.mutex.RLock()
	deadConnections := make([]*Connection, 0)
	
	for _, conn := range m.connections {
		if !conn.IsAlive() || time.Since(conn.LastPing) > 60*time.Second {
			deadConnections = append(deadConnections, conn)
		} else {
			// 发送ping消息
			pingMsg := &Message{
				Type:      MessageTypeSystem,
				Action:    "ping",
				Timestamp: time.Now().Unix(),
			}
			conn.Send(pingMsg)
		}
	}
	m.mutex.RUnlock()
	
	// 关闭死连接
	for _, conn := range deadConnections {
		m.logger.Warn("关闭死连接", 
			zap.String("connection_id", conn.ID),
			zap.Duration("inactive_time", time.Since(conn.LastPing)),
		)
		conn.Close()
		m.unregister <- conn
	}
}

// HandleConnection 处理WebSocket连接
func (m *Manager) HandleConnection(w http.ResponseWriter, r *http.Request) {
	// 升级HTTP连接为WebSocket
	wsConn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		m.logger.Error("WebSocket升级失败", zap.Error(err))
		return
	}
	
	// 创建连接对象
	conn := NewConnection(wsConn, r, m.logger)
	
	// 注册连接
	m.register <- conn
	
	// 启动连接处理
	go conn.Start(m.handleMessage, m.unregister)
}

// handleMessage 处理接收到的消息
func (m *Manager) handleMessage(conn *Connection, message *Message) {
	// 更新连接活跃时间
	conn.UpdateLastActivity()
	
	// 根据消息类型处理
	switch message.Type {
	case MessageTypeDeviceRegister:
		m.handleDeviceRegister(conn, message)
	case MessageTypeClientRegister:
		m.handleClientRegister(conn, message)
	case MessageTypeCommand:
		m.handleCommand(conn, message)
	case MessageTypeData:
		m.handleData(conn, message)
	case MessageTypeSystem:
		m.handleSystemMessage(conn, message)
	default:
		m.logger.Warn("未知消息类型", 
			zap.String("type", string(message.Type)),
			zap.String("connection_id", conn.ID),
		)
	}
}

// handleDeviceRegister 处理设备注册
func (m *Manager) handleDeviceRegister(conn *Connection, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		m.logger.Error("设备注册消息格式错误", zap.String("connection_id", conn.ID))
		return
	}
	
	deviceSerial, _ := data["device_serial"].(string)
	if deviceSerial == "" {
		m.logger.Error("设备序列号为空", zap.String("connection_id", conn.ID))
		return
	}
	
	// 更新连接信息
	conn.Type = ConnectionTypeDevice
	conn.DeviceSerial = deviceSerial
	
	// 提取设备信息
	if deviceInfo, exists := data["device_info"]; exists {
		conn.DeviceInfo = deviceInfo.(map[string]interface{})
	}
	
	m.logger.Info("设备已注册", 
		zap.String("connection_id", conn.ID),
		zap.String("device_serial", deviceSerial),
	)
	
	// 发送注册成功响应
	response := &Message{
		Type:      MessageTypeSystem,
		Action:    "device_registered",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"success":       true,
			"device_serial": deviceSerial,
			"connection_id": conn.ID,
		},
	}
	conn.Send(response)
}

// handleClientRegister 处理客户端注册
func (m *Manager) handleClientRegister(conn *Connection, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		m.logger.Error("客户端注册消息格式错误", zap.String("connection_id", conn.ID))
		return
	}
	
	clientID, _ := data["client_id"].(string)
	if clientID == "" {
		clientID = conn.ID // 使用连接ID作为客户端ID
	}
	
	// 更新连接信息
	conn.Type = ConnectionTypeClient
	conn.ClientID = clientID
	
	// 提取客户端信息
	if clientInfo, exists := data["client_info"]; exists {
		conn.ClientInfo = clientInfo.(map[string]interface{})
	}
	
	m.logger.Info("客户端已注册", 
		zap.String("connection_id", conn.ID),
		zap.String("client_id", clientID),
	)
	
	// 发送注册成功响应
	response := &Message{
		Type:      MessageTypeSystem,
		Action:    "client_registered",
		Timestamp: time.Now().Unix(),
		Data: map[string]interface{}{
			"success":   true,
			"client_id": clientID,
			"connection_id": conn.ID,
		},
	}
	conn.Send(response)
}

// handleCommand 处理命令消息
func (m *Manager) handleCommand(conn *Connection, message *Message) {
	// 将命令消息加入处理队列
	m.messageQueue.Enqueue(&QueuedMessage{
		Connection: conn,
		Message:    message,
		EnqueuedAt: time.Now(),
	})
}

// handleData 处理数据消息
func (m *Manager) handleData(conn *Connection, message *Message) {
	// 根据数据类型路由到相应的处理器
	if message.Action == "scrcpy_frame" {
		m.handleScrcpyFrame(conn, message)
	} else if message.Action == "ui_tree" {
		m.handleUITree(conn, message)
	} else {
		// 转发给订阅的客户端
		m.broadcastToClients(message)
	}
}

// handleScrcpyFrame 处理Scrcpy视频帧
func (m *Manager) handleScrcpyFrame(conn *Connection, message *Message) {
	// 转发给订阅该设备的所有客户端
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	for _, clientConn := range m.clients {
		// 检查客户端是否订阅了该设备
		if m.isClientSubscribedToDevice(clientConn, conn.DeviceSerial) {
			clientConn.Send(message)
		}
	}
}

// handleUITree 处理UI树数据
func (m *Manager) handleUITree(conn *Connection, message *Message) {
	// 转发给订阅该设备的所有客户端
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	for _, clientConn := range m.clients {
		if m.isClientSubscribedToDevice(clientConn, conn.DeviceSerial) {
			clientConn.Send(message)
		}
	}
}

// handleSystemMessage 处理系统消息
func (m *Manager) handleSystemMessage(conn *Connection, message *Message) {
	switch message.Action {
	case "pong":
		conn.UpdatePing()
	case "subscribe_device":
		m.handleDeviceSubscription(conn, message)
	case "unsubscribe_device":
		m.handleDeviceUnsubscription(conn, message)
	default:
		m.logger.Debug("未处理的系统消息", 
			zap.String("action", message.Action),
			zap.String("connection_id", conn.ID),
		)
	}
}

// handleDeviceSubscription 处理设备订阅
func (m *Manager) handleDeviceSubscription(conn *Connection, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		return
	}
	
	deviceSerial, _ := data["device_serial"].(string)
	if deviceSerial == "" {
		return
	}
	
	if conn.SubscribedDevices == nil {
		conn.SubscribedDevices = make(map[string]bool)
	}
	conn.SubscribedDevices[deviceSerial] = true
	
	m.logger.Info("客户端订阅设备", 
		zap.String("client_id", conn.ClientID),
		zap.String("device_serial", deviceSerial),
	)
}

// handleDeviceUnsubscription 处理设备取消订阅
func (m *Manager) handleDeviceUnsubscription(conn *Connection, message *Message) {
	data, ok := message.Data.(map[string]interface{})
	if !ok {
		return
	}
	
	deviceSerial, _ := data["device_serial"].(string)
	if deviceSerial == "" {
		return
	}
	
	if conn.SubscribedDevices != nil {
		delete(conn.SubscribedDevices, deviceSerial)
	}
	
	m.logger.Info("客户端取消订阅设备", 
		zap.String("client_id", conn.ClientID),
		zap.String("device_serial", deviceSerial),
	)
}

// isClientSubscribedToDevice 检查客户端是否订阅了设备
func (m *Manager) isClientSubscribedToDevice(clientConn *Connection, deviceSerial string) bool {
	if clientConn.SubscribedDevices == nil {
		return false
	}
	return clientConn.SubscribedDevices[deviceSerial]
}

// 公共API方法

// SendToDevice 发送消息给指定设备
func (m *Manager) SendToDevice(deviceSerial string, message *Message) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	deviceConns, exists := m.deviceConns[deviceSerial]
	if !exists || len(deviceConns) == 0 {
		return fmt.Errorf("设备 %s 未连接", deviceSerial)
	}
	
	// 发送给设备的所有连接
	for _, conn := range deviceConns {
		if conn.IsAlive() {
			conn.Send(message)
		}
	}
	
	return nil
}

// SendToClient 发送消息给指定客户端
func (m *Manager) SendToClient(clientID string, message *Message) error {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	conn, exists := m.clients[clientID]
	if !exists {
		return fmt.Errorf("客户端 %s 未连接", clientID)
	}
	
	if !conn.IsAlive() {
		return fmt.Errorf("客户端 %s 连接已断开", clientID)
	}
	
	conn.Send(message)
	return nil
}

// BroadcastToAll 广播消息给所有连接
func (m *Manager) BroadcastToAll(message *Message) {
	message.Target = "all"
	m.broadcast <- message
}

// BroadcastToDevices 广播消息给所有设备
func (m *Manager) BroadcastToDevices(message *Message) {
	message.Target = "devices"
	m.broadcast <- message
}

// BroadcastToClients 广播消息给所有客户端
func (m *Manager) broadcastToClients(message *Message) {
	message.Target = "clients"
	m.broadcast <- message
}

// GetConnectionStats 获取连接统计信息
func (m *Manager) GetConnectionStats() *ConnectionStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	stats := &ConnectionStats{
		TotalConnections:  len(m.connections),
		DeviceConnections: len(m.deviceConns),
		ClientConnections: len(m.clients),
		ActiveConnections: 0,
		MessageQueueSize:  m.messageQueue.Size(),
	}
	
	// 计算活跃连接数
	for _, conn := range m.connections {
		if conn.IsAlive() {
			stats.ActiveConnections++
		}
	}
	
	return stats
}

// GetConnectedDevices 获取已连接的设备列表
func (m *Manager) GetConnectedDevices() []string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	devices := make([]string, 0, len(m.deviceConns))
	for deviceSerial := range m.deviceConns {
		devices = append(devices, deviceSerial)
	}
	
	return devices
}

// IsDeviceConnected 检查设备是否已连接
func (m *Manager) IsDeviceConnected(deviceSerial string) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	conns, exists := m.deviceConns[deviceSerial]
	if !exists {
		return false
	}
	
	// 检查是否有活跃连接
	for _, conn := range conns {
		if conn.IsAlive() {
			return true
		}
	}
	
	return false
}

// processMessageQueue 处理消息队列
func (m *Manager) processMessageQueue() {
	for {
		select {
		case <-m.ctx.Done():
			return
		default:
			queuedMsg := m.messageQueue.Dequeue()
			if queuedMsg != nil {
				// 处理队列中的消息
				m.processQueuedMessage(queuedMsg)
			} else {
				// 队列为空，等待一段时间
				time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

// processQueuedMessage 处理队列中的消息
func (m *Manager) processQueuedMessage(queuedMsg *QueuedMessage) {
	// 检查消息是否已过期
	if time.Since(queuedMsg.EnqueuedAt) > 30*time.Second {
		m.logger.Warn("丢弃过期消息", 
			zap.String("connection_id", queuedMsg.Connection.ID),
			zap.String("message_type", string(queuedMsg.Message.Type)),
		)
		return
	}
	
	// 这里可以实现具体的命令处理逻辑
	// 例如：启动服务、停止服务、执行操作等
	m.logger.Debug("处理队列消息", 
		zap.String("connection_id", queuedMsg.Connection.ID),
		zap.String("message_type", string(queuedMsg.Message.Type)),
		zap.String("action", queuedMsg.Message.Action),
	)
}