package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// Connection WebSocket连接封装
type Connection struct {
	ID               string                    `json:"id"`
	Type             ConnectionType            `json:"type"`
	DeviceSerial     string                    `json:"device_serial,omitempty"`
	ClientID         string                    `json:"client_id,omitempty"`
	WebSocket        *websocket.Conn           `json:"-"`
	RemoteAddr       string                    `json:"remote_addr"`
	UserAgent        string                    `json:"user_agent"`
	ConnectedAt      time.Time                 `json:"connected_at"`
	LastPing         time.Time                 `json:"last_ping"`
	LastActivity     time.Time                 `json:"last_activity"`
	MessagesSent     int64                     `json:"messages_sent"`
	MessagesReceived int64                     `json:"messages_received"`
	BytesSent        int64                     `json:"bytes_sent"`
	BytesReceived    int64                     `json:"bytes_received"`
	IsAliveFlag      int32                     `json:"-"`
	DeviceInfo       map[string]interface{}    `json:"device_info,omitempty"`
	ClientInfo       map[string]interface{}    `json:"client_info,omitempty"`
	SubscribedDevices map[string]bool          `json:"subscribed_devices,omitempty"`
	Logger           *zap.Logger               `json:"-"`
	SendChannel      chan *Message             `json:"-"`
	CloseChannel     chan struct{}             `json:"-"`
	mutex            sync.RWMutex              `json:"-"`
}

// ConnectionType 连接类型
type ConnectionType string

const (
	ConnectionTypeDevice ConnectionType = "device" // 设备连接
	ConnectionTypeClient ConnectionType = "client" // 客户端连接
)

// NewConnection 创建新连接
func NewConnection(ws *websocket.Conn, r *http.Request, logger *zap.Logger) *Connection {
	now := time.Now()
	conn := &Connection{
		ID:            uuid.New().String(),
		WebSocket:     ws,
		RemoteAddr:    r.RemoteAddr,
		UserAgent:     r.Header.Get("User-Agent"),
		ConnectedAt:   now,
		LastPing:      now,
		LastActivity:  now,
		IsAliveFlag:   1,
		Logger:        logger,
		SendChannel:   make(chan *Message, 256),
		CloseChannel:  make(chan struct{}),
	}
	
	return conn
}

// Start 启动连接处理
func (c *Connection) Start(messageHandler func(*Connection, *Message), unregister chan<- *Connection) {
	defer func() {
		c.Close()
		unregister <- c
	}()
	
	// 设置WebSocket参数
	c.WebSocket.SetReadLimit(512 * 1024) // 512KB
	c.WebSocket.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.WebSocket.SetPongHandler(func(string) error {
		c.UpdatePing()
		c.WebSocket.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	
	// 启动发送协程
	go c.writePump()
	
	// 启动接收协程
	c.readPump(messageHandler)
}

// readPump 读取消息泵
func (c *Connection) readPump(messageHandler func(*Connection, *Message)) {
	defer func() {
		if r := recover(); r != nil {
			c.Logger.Error("连接读取协程发生panic", 
				zap.String("connection_id", c.ID),
				zap.Any("panic", r),
			)
		}
		c.Close()
	}()
	
	for {
		select {
		case <-c.CloseChannel:
			return
		default:
			// 读取消息
			_, messageData, err := c.WebSocket.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					c.Logger.Error("WebSocket连接意外关闭", 
						zap.String("connection_id", c.ID),
						zap.Error(err),
					)
				}
				return
			}
			
			// 更新统计信息
			atomic.AddInt64(&c.MessagesReceived, 1)
			atomic.AddInt64(&c.BytesReceived, int64(len(messageData)))
			c.UpdateLastActivity()
			
			// 解析消息
			var message Message
			if err := json.Unmarshal(messageData, &message); err != nil {
				c.Logger.Error("消息解析失败", 
					zap.String("connection_id", c.ID),
					zap.Error(err),
					zap.ByteString("message", messageData),
				)
				continue
			}
			
			// 调用消息处理器
			if messageHandler != nil {
				go messageHandler(c, &message)
			}
		}
	}
}

// writePump 写入消息泵
func (c *Connection) writePump() {
	ticker := time.NewTicker(54 * time.Second) // 心跳间隔
	defer func() {
		ticker.Stop()
		if r := recover(); r != nil {
			c.Logger.Error("连接写入协程发生panic", 
				zap.String("connection_id", c.ID),
				zap.Any("panic", r),
			)
		}
		c.Close()
	}()
	
	for {
		select {
		case <-c.CloseChannel:
			return
			
		case message, ok := <-c.SendChannel:
			c.WebSocket.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.WebSocket.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			if err := c.writeMessage(message); err != nil {
				c.Logger.Error("发送消息失败", 
					zap.String("connection_id", c.ID),
					zap.Error(err),
				)
				return
			}
			
		case <-ticker.C:
			c.WebSocket.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.WebSocket.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// writeMessage 写入消息
func (c *Connection) writeMessage(message *Message) error {
	// 序列化消息
	messageData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("消息序列化失败: %w", err)
	}
	
	// 发送消息
	if err := c.WebSocket.WriteMessage(websocket.TextMessage, messageData); err != nil {
		return fmt.Errorf("发送WebSocket消息失败: %w", err)
	}
	
	// 更新统计信息
	atomic.AddInt64(&c.MessagesSent, 1)
	atomic.AddInt64(&c.BytesSent, int64(len(messageData)))
	
	return nil
}

// Send 发送消息
func (c *Connection) Send(message *Message) {
	if !c.IsAlive() {
		return
	}
	
	select {
	case c.SendChannel <- message:
	case <-time.After(5 * time.Second):
		c.Logger.Warn("发送消息超时", 
			zap.String("connection_id", c.ID),
			zap.String("message_type", string(message.Type)),
		)
	}
}

// SendJSON 发送JSON消息
func (c *Connection) SendJSON(msgType MessageType, action string, data interface{}) {
	message := &Message{
		Type:      msgType,
		Action:    action,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
	c.Send(message)
}

// Close 关闭连接
func (c *Connection) Close() {
	if !atomic.CompareAndSwapInt32(&c.IsAliveFlag, 1, 0) {
		return // 已经关闭
	}
	
	// 关闭通道
	select {
	case <-c.CloseChannel:
	default:
		close(c.CloseChannel)
	}
	
	// 关闭发送通道
	close(c.SendChannel)
	
	// 关闭WebSocket连接
	if c.WebSocket != nil {
		c.WebSocket.Close()
	}
	
	c.Logger.Info("连接已关闭", 
		zap.String("connection_id", c.ID),
		zap.String("type", string(c.Type)),
		zap.Duration("duration", time.Since(c.ConnectedAt)),
		zap.Int64("messages_sent", c.MessagesSent),
		zap.Int64("messages_received", c.MessagesReceived),
	)
}

// IsAlive 检查连接是否存活
func (c *Connection) IsAlive() bool {
	return atomic.LoadInt32(&c.IsAliveFlag) == 1
}

// UpdateLastActivity 更新最后活动时间
func (c *Connection) UpdateLastActivity() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.LastActivity = time.Now()
}

// UpdatePing 更新最后ping时间
func (c *Connection) UpdatePing() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.LastPing = time.Now()
}

// GetStats 获取连接统计信息
func (c *Connection) GetStats() *ConnectionInfo {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	
	return &ConnectionInfo{
		ID:               c.ID,
		Type:             c.Type,
		DeviceSerial:     c.DeviceSerial,
		ClientID:         c.ClientID,
		RemoteAddr:       c.RemoteAddr,
		UserAgent:        c.UserAgent,
		ConnectedAt:      c.ConnectedAt,
		LastPing:         c.LastPing,
		LastActivity:     c.LastActivity,
		Duration:         time.Since(c.ConnectedAt),
		MessagesSent:     c.MessagesSent,
		MessagesReceived: c.MessagesReceived,
		BytesSent:        c.BytesSent,
		BytesReceived:    c.BytesReceived,
		IsAlive:          c.IsAlive(),
		DeviceInfo:       c.DeviceInfo,
		ClientInfo:       c.ClientInfo,
		SubscribedDevices: c.getSubscribedDevicesList(),
	}
}

// getSubscribedDevicesList 获取订阅设备列表
func (c *Connection) getSubscribedDevicesList() []string {
	if c.SubscribedDevices == nil {
		return nil
	}
	
	devices := make([]string, 0, len(c.SubscribedDevices))
	for device := range c.SubscribedDevices {
		devices = append(devices, device)
	}
	
	return devices
}

// ConnectionInfo 连接信息
type ConnectionInfo struct {
	ID                string                 `json:"id"`
	Type              ConnectionType         `json:"type"`
	DeviceSerial      string                 `json:"device_serial,omitempty"`
	ClientID          string                 `json:"client_id,omitempty"`
	RemoteAddr        string                 `json:"remote_addr"`
	UserAgent         string                 `json:"user_agent"`
	ConnectedAt       time.Time              `json:"connected_at"`
	LastPing          time.Time              `json:"last_ping"`
	LastActivity      time.Time              `json:"last_activity"`
	Duration          time.Duration          `json:"duration"`
	MessagesSent      int64                  `json:"messages_sent"`
	MessagesReceived  int64                  `json:"messages_received"`
	BytesSent         int64                  `json:"bytes_sent"`
	BytesReceived     int64                  `json:"bytes_received"`
	IsAlive           bool                   `json:"is_alive"`
	DeviceInfo        map[string]interface{} `json:"device_info,omitempty"`
	ClientInfo        map[string]interface{} `json:"client_info,omitempty"`
	SubscribedDevices []string               `json:"subscribed_devices,omitempty"`
}

// ConnectionPool 连接池
type ConnectionPool struct {
	connections map[string]*Connection
	mutex       sync.RWMutex
}

// NewConnectionPool 创建连接池
func NewConnectionPool() *ConnectionPool {
	return &ConnectionPool{
		connections: make(map[string]*Connection),
	}
}

// Add 添加连接到池
func (p *ConnectionPool) Add(conn *Connection) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.connections[conn.ID] = conn
}

// Remove 从池中移除连接
func (p *ConnectionPool) Remove(connID string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	delete(p.connections, connID)
}

// Get 获取连接
func (p *ConnectionPool) Get(connID string) (*Connection, bool) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	conn, exists := p.connections[connID]
	return conn, exists
}

// GetAll 获取所有连接
func (p *ConnectionPool) GetAll() []*Connection {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	
	conns := make([]*Connection, 0, len(p.connections))
	for _, conn := range p.connections {
		conns = append(conns, conn)
	}
	
	return conns
}

// Size 获取连接数量
func (p *ConnectionPool) Size() int {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return len(p.connections)
}

// CleanupDeadConnections 清理死连接
func (p *ConnectionPool) CleanupDeadConnections() int {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	
	deadConnections := make([]string, 0)
	
	for connID, conn := range p.connections {
		if !conn.IsAlive() {
			deadConnections = append(deadConnections, connID)
		}
	}
	
	// 删除死连接
	for _, connID := range deadConnections {
		delete(p.connections, connID)
	}
	
	return len(deadConnections)
}

// ConnectionStats 连接统计信息
type ConnectionStats struct {
	TotalConnections  int `json:"total_connections"`
	DeviceConnections int `json:"device_connections"`
	ClientConnections int `json:"client_connections"`
	ActiveConnections int `json:"active_connections"`
	MessageQueueSize  int `json:"message_queue_size"`
}

// GetConnectionStats 获取详细的连接统计信息
func (p *ConnectionPool) GetConnectionStats() *DetailedConnectionStats {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	
	stats := &DetailedConnectionStats{
		TotalConnections: len(p.connections),
		ConnectionsByType: make(map[string]int),
		ActiveConnections: 0,
		TotalMessagesSent: 0,
		TotalMessagesReceived: 0,
		TotalBytesSent: 0,
		TotalBytesReceived: 0,
	}
	
	for _, conn := range p.connections {
		// 按类型统计
		typeStr := string(conn.Type)
		stats.ConnectionsByType[typeStr]++
		
		// 活跃连接统计
		if conn.IsAlive() {
			stats.ActiveConnections++
		}
		
		// 消息统计
		stats.TotalMessagesSent += conn.MessagesSent
		stats.TotalMessagesReceived += conn.MessagesReceived
		stats.TotalBytesSent += conn.BytesSent
		stats.TotalBytesReceived += conn.BytesReceived
	}
	
	return stats
}

// DetailedConnectionStats 详细连接统计信息
type DetailedConnectionStats struct {
	TotalConnections       int            `json:"total_connections"`
	ConnectionsByType      map[string]int `json:"connections_by_type"`
	ActiveConnections      int            `json:"active_connections"`
	TotalMessagesSent      int64          `json:"total_messages_sent"`
	TotalMessagesReceived  int64          `json:"total_messages_received"`
	TotalBytesSent         int64          `json:"total_bytes_sent"`
	TotalBytesReceived     int64          `json:"total_bytes_received"`
}