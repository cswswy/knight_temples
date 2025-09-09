package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// AndroidDevice Android设备模型
type AndroidDevice struct {
	BaseModel
	Serial           string                 `json:"serial" gorm:"uniqueIndex;not null;comment:设备序列号"`
	Model            string                 `json:"model" gorm:"comment:设备型号"`
	Brand            string                 `json:"brand" gorm:"comment:设备品牌"`
	AndroidVersion   string                 `json:"android_version" gorm:"comment:Android版本"`
	APILevel         int                    `json:"api_level" gorm:"comment:API级别"`
	RootStatus       bool                   `json:"root_status" gorm:"default:false;comment:Root状态"`
	ConnectionType   string                 `json:"connection_type" gorm:"default:'usb';comment:连接类型"`
	IPAddress        string                 `json:"ip_address" gorm:"comment:IP地址"`
	Status           DeviceStatus           `json:"status" gorm:"default:'disconnected';comment:设备状态"`
	LastHeartbeat    *time.Time             `json:"last_heartbeat,omitempty" gorm:"comment:最后心跳时间"`
	ScreenWidth      int                    `json:"screen_width" gorm:"comment:屏幕宽度"`
	ScreenHeight     int                    `json:"screen_height" gorm:"comment:屏幕高度"`
	Density          float32                `json:"density" gorm:"comment:屏幕密度"`
	ScaledDensity    float32                `json:"scaled_density" gorm:"comment:缩放密度"`
	Orientation      DeviceOrientation      `json:"orientation" gorm:"default:'portrait';comment:设备方向"`
	BatteryLevel     int                    `json:"battery_level" gorm:"comment:电池电量"`
	CPUInfo          string                 `json:"cpu_info" gorm:"comment:CPU信息"`
	TotalMemory      int64                  `json:"total_memory" gorm:"comment:总内存"`
	AvailableMemory  int64                  `json:"available_memory" gorm:"comment:可用内存"`
	StorageInfo      JSON                   `json:"storage_info" gorm:"type:json;comment:存储信息"`
	Features         JSON                   `json:"features" gorm:"type:json;comment:设备特性"`
	InstalledApps    JSON                   `json:"installed_apps" gorm:"type:json;comment:已安装应用"`
	SystemProperties JSON                   `json:"system_properties" gorm:"type:json;comment:系统属性"`
	RootCapabilities JSON                   `json:"root_capabilities" gorm:"type:json;comment:Root权限能力"`
	Capabilities     DeviceCapabilities     `json:"capabilities" gorm:"embedded;comment:设备能力"`
	Metadata         JSON                   `json:"metadata" gorm:"type:json;comment:元数据"`
	Tags             JSON                   `json:"tags" gorm:"type:json;comment:标签"`
	Notes            string                 `json:"notes" gorm:"comment:备注"`

	// 关联数据
	Connections []DeviceConnection `json:"connections,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Sessions    []DeviceSession    `json:"sessions,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Events      []DeviceEvent      `json:"events,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// DeviceStatus 设备状态枚举
type DeviceStatus string

const (
	DeviceStatusDisconnected DeviceStatus = "disconnected" // 未连接
	DeviceStatusConnected    DeviceStatus = "connected"    // 已连接
	DeviceStatusBusy         DeviceStatus = "busy"         // 忙碌中
	DeviceStatusError        DeviceStatus = "error"        // 错误状态
	DeviceStatusMaintenance  DeviceStatus = "maintenance"  // 维护中
)

// DeviceOrientation 设备方向枚举
type DeviceOrientation string

const (
	OrientationPortrait           DeviceOrientation = "portrait"            // 竖屏
	OrientationLandscape          DeviceOrientation = "landscape"           // 横屏
	OrientationPortraitUpsideDown DeviceOrientation = "portrait_upside_down" // 倒立竖屏
	OrientationLandscapeLeft      DeviceOrientation = "landscape_left"      // 左横屏
	OrientationLandscapeRight     DeviceOrientation = "landscape_right"     // 右横屏
)

// DeviceCapabilities 设备能力
type DeviceCapabilities struct {
	SupportScrcpy      bool `json:"support_scrcpy" gorm:"default:false;comment:支持Scrcpy"`
	SupportUIAutomator bool `json:"support_uiautomator" gorm:"default:false;comment:支持UIAutomator"`
	SupportAppium      bool `json:"support_appium" gorm:"default:false;comment:支持Appium"`
	SupportWebRTC      bool `json:"support_webrtc" gorm:"default:false;comment:支持WebRTC"`
	SupportInput       bool `json:"support_input" gorm:"default:false;comment:支持输入操作"`
	SupportScreenshot  bool `json:"support_screenshot" gorm:"default:false;comment:支持截图"`
	SupportInstall     bool `json:"support_install" gorm:"default:false;comment:支持应用安装"`
	HasSuBinary        bool `json:"has_su_binary" gorm:"default:false;comment:有su二进制文件"`
	HasBusybox         bool `json:"has_busybox" gorm:"default:false;comment:有Busybox"`
}

// DeviceConnection 设备连接记录
type DeviceConnection struct {
	BaseModel
	DeviceID       uint              `json:"device_id" gorm:"not null;comment:设备ID"`
	ConnectionID   string            `json:"connection_id" gorm:"uniqueIndex;not null;comment:连接ID"`
	Type           ConnectionType    `json:"type" gorm:"not null;comment:连接类型"`
	Status         ConnectionStatus  `json:"status" gorm:"not null;comment:连接状态"`
	RemoteAddr     string            `json:"remote_addr" gorm:"comment:远程地址"`
	UserAgent      string            `json:"user_agent" gorm:"comment:用户代理"`
	StartTime      time.Time         `json:"start_time" gorm:"comment:开始时间"`
	EndTime        *time.Time        `json:"end_time,omitempty" gorm:"comment:结束时间"`
	Duration       int64             `json:"duration" gorm:"comment:持续时间(秒)"`
	BytesReceived  int64             `json:"bytes_received" gorm:"comment:接收字节数"`
	BytesSent      int64             `json:"bytes_sent" gorm:"comment:发送字节数"`
	MessagesCount  int64             `json:"messages_count" gorm:"comment:消息数量"`
	ErrorsCount    int64             `json:"errors_count" gorm:"comment:错误数量"`
	LastActivity   time.Time         `json:"last_activity" gorm:"comment:最后活动时间"`
	Metadata       JSON              `json:"metadata" gorm:"type:json;comment:连接元数据"`
	
	// 外键关联
	Device AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// ConnectionType 连接类型枚举
type ConnectionType string

const (
	ConnectionTypeWebSocket ConnectionType = "websocket" // WebSocket连接
	ConnectionTypeWebRTC    ConnectionType = "webrtc"    // WebRTC连接
	ConnectionTypeHTTP      ConnectionType = "http"      // HTTP连接
	ConnectionTypeADB       ConnectionType = "adb"       // ADB连接
)

// ConnectionStatus 连接状态枚举
type ConnectionStatus string

const (
	ConnectionStatusConnecting    ConnectionStatus = "connecting"    // 连接中
	ConnectionStatusConnected     ConnectionStatus = "connected"     // 已连接
	ConnectionStatusDisconnecting ConnectionStatus = "disconnecting" // 断开连接中
	ConnectionStatusDisconnected  ConnectionStatus = "disconnected"  // 已断开
	ConnectionStatusError         ConnectionStatus = "error"         // 错误
)

// DeviceSession 设备会话记录
type DeviceSession struct {
	BaseModel
	DeviceID     uint           `json:"device_id" gorm:"not null;comment:设备ID"`
	SessionID    string         `json:"session_id" gorm:"uniqueIndex;not null;comment:会话ID"`
	Type         SessionType    `json:"type" gorm:"not null;comment:会话类型"`
	Status       SessionStatus  `json:"status" gorm:"not null;comment:会话状态"`
	StartTime    time.Time      `json:"start_time" gorm:"comment:开始时间"`
	EndTime      *time.Time     `json:"end_time,omitempty" gorm:"comment:结束时间"`
	Duration     int64          `json:"duration" gorm:"comment:持续时间(秒)"`
	UserID       string         `json:"user_id" gorm:"comment:用户ID"`
	ClientInfo   JSON           `json:"client_info" gorm:"type:json;comment:客户端信息"`
	Config       JSON           `json:"config" gorm:"type:json;comment:会话配置"`
	Stats        JSON           `json:"stats" gorm:"type:json;comment:会话统计"`
	Logs         JSON           `json:"logs" gorm:"type:json;comment:会话日志"`
	Metadata     JSON           `json:"metadata" gorm:"type:json;comment:会话元数据"`
	
	// 外键关联
	Device AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// SessionType 会话类型枚举
type SessionType string

const (
	SessionTypeScrcpy      SessionType = "scrcpy"       // Scrcpy会话
	SessionTypeUIAutomator SessionType = "uiautomator"  // UIAutomator会话
	SessionTypeControl     SessionType = "control"      // 控制会话
	SessionTypeMonitoring  SessionType = "monitoring"   // 监控会话
)

// SessionStatus 会话状态枚举
type SessionStatus string

const (
	SessionStatusStarting SessionStatus = "starting" // 启动中
	SessionStatusActive   SessionStatus = "active"   // 活跃
	SessionStatusPaused   SessionStatus = "paused"   // 暂停
	SessionStatusStopping SessionStatus = "stopping" // 停止中
	SessionStatusStopped  SessionStatus = "stopped"  // 已停止
	SessionStatusError    SessionStatus = "error"    // 错误
)

// DeviceEvent 设备事件记录
type DeviceEvent struct {
	BaseModel
	DeviceID    uint       `json:"device_id" gorm:"not null;comment:设备ID"`
	EventType   EventType  `json:"event_type" gorm:"not null;comment:事件类型"`
	Level       EventLevel `json:"level" gorm:"not null;comment:事件级别"`
	Title       string     `json:"title" gorm:"not null;comment:事件标题"`
	Message     string     `json:"message" gorm:"comment:事件消息"`
	Source      string     `json:"source" gorm:"comment:事件源"`
	Category    string     `json:"category" gorm:"comment:事件分类"`
	Tags        JSON       `json:"tags" gorm:"type:json;comment:事件标签"`
	Data        JSON       `json:"data" gorm:"type:json;comment:事件数据"`
	Context     JSON       `json:"context" gorm:"type:json;comment:事件上下文"`
	Timestamp   time.Time  `json:"timestamp" gorm:"not null;comment:事件时间戳"`
	Resolved    bool       `json:"resolved" gorm:"default:false;comment:是否已解决"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty" gorm:"comment:解决时间"`
	ResolvedBy  string     `json:"resolved_by" gorm:"comment:解决人"`
	
	// 外键关联
	Device AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// EventType 事件类型枚举
type EventType string

const (
	EventTypeConnection    EventType = "connection"     // 连接事件
	EventTypeDisconnection EventType = "disconnection"  // 断开连接事件
	EventTypeError         EventType = "error"          // 错误事件
	EventTypeWarning       EventType = "warning"        // 警告事件
	EventTypeInfo          EventType = "info"           // 信息事件
	EventTypePerformance   EventType = "performance"    // 性能事件
	EventTypeSecurity      EventType = "security"       // 安全事件
	EventTypeSystem        EventType = "system"         // 系统事件
	EventTypeUser          EventType = "user"           // 用户事件
)

// EventLevel 事件级别枚举
type EventLevel string

const (
	EventLevelDebug    EventLevel = "debug"    // 调试
	EventLevelInfo     EventLevel = "info"     // 信息
	EventLevelWarning  EventLevel = "warning"  // 警告
	EventLevelError    EventLevel = "error"    // 错误
	EventLevelCritical EventLevel = "critical" // 严重
)

// JSON 自定义JSON类型
type JSON map[string]interface{}

// Scan 实现sql.Scanner接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSON)
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("无法将 %T 转换为JSON", value)
	}
	
	result := make(JSON)
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}
	
	*j = result
	return nil
}

// Value 实现driver.Valuer接口
func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// TableName 指定表名
func (AndroidDevice) TableName() string {
	return "android_devices"
}

func (DeviceConnection) TableName() string {
	return "device_connections"
}

func (DeviceSession) TableName() string {
	return "device_sessions"
}

func (DeviceEvent) TableName() string {
	return "device_events"
}

// BeforeCreate GORM钩子 - 创建前
func (d *AndroidDevice) BeforeCreate(tx *gorm.DB) error {
	if d.Status == "" {
		d.Status = DeviceStatusDisconnected
	}
	if d.Orientation == "" {
		d.Orientation = OrientationPortrait
	}
	if d.Features == nil {
		d.Features = make(JSON)
	}
	if d.Metadata == nil {
		d.Metadata = make(JSON)
	}
	return nil
}

// BeforeUpdate GORM钩子 - 更新前
func (d *AndroidDevice) BeforeUpdate(tx *gorm.DB) error {
	// 如果状态变为连接，更新心跳时间
	if d.Status == DeviceStatusConnected {
		now := time.Now()
		d.LastHeartbeat = &now
	}
	return nil
}

// AfterCreate GORM钩子 - 创建后
func (d *AndroidDevice) AfterCreate(tx *gorm.DB) error {
	// 创建设备连接事件
	event := DeviceEvent{
		DeviceID:  d.ID,
		EventType: EventTypeInfo,
		Level:     EventLevelInfo,
		Title:     "设备注册",
		Message:   fmt.Sprintf("设备 %s 已注册到平台", d.Serial),
		Source:    "system",
		Category:  "device_management",
		Timestamp: time.Now(),
	}
	
	return tx.Create(&event).Error
}

// IsConnected 检查设备是否已连接
func (d *AndroidDevice) IsConnected() bool {
	return d.Status == DeviceStatusConnected
}

// IsRoot 检查设备是否有Root权限
func (d *AndroidDevice) IsRoot() bool {
	return d.RootStatus
}

// UpdateLastHeartbeat 更新最后心跳时间
func (d *AndroidDevice) UpdateLastHeartbeat(tx *gorm.DB) error {
	now := time.Now()
	d.LastHeartbeat = &now
	return tx.Model(d).Update("last_heartbeat", now).Error
}

// GetActiveConnections 获取设备的活跃连接
func (d *AndroidDevice) GetActiveConnections(tx *gorm.DB) ([]DeviceConnection, error) {
	var connections []DeviceConnection
	err := tx.Where("device_id = ? AND status = ?", d.ID, ConnectionStatusConnected).
		Find(&connections).Error
	return connections, err
}

// GetActiveSessions 获取设备的活跃会话
func (d *AndroidDevice) GetActiveSessions(tx *gorm.DB) ([]DeviceSession, error) {
	var sessions []DeviceSession
	err := tx.Where("device_id = ? AND status IN ?", d.ID, 
		[]SessionStatus{SessionStatusStarting, SessionStatusActive}).
		Find(&sessions).Error
	return sessions, err
}