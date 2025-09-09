package websocket

import (
	"encoding/json"
	"time"
)

// Message WebSocket消息结构
type Message struct {
	ID        string      `json:"id"`                  // 消息ID
	Type      MessageType `json:"type"`               // 消息类型
	Action    string      `json:"action"`             // 操作
	Target    string      `json:"target,omitempty"`   // 目标（用于路由）
	Data      interface{} `json:"data,omitempty"`     // 数据载荷
	Timestamp int64       `json:"timestamp"`          // 时间戳
	RequestID string      `json:"request_id,omitempty"` // 请求ID（用于响应匹配）
	Status    string      `json:"status,omitempty"`   // 状态
	Error     string      `json:"error,omitempty"`    // 错误信息
	Metadata  JSON        `json:"metadata,omitempty"` // 元数据
}

// MessageType 消息类型枚举
type MessageType string

const (
	// 系统消息
	MessageTypeSystem         MessageType = "system"          // 系统消息
	MessageTypeHeartbeat      MessageType = "heartbeat"       // 心跳消息
	MessageTypeError          MessageType = "error"           // 错误消息
	MessageTypeAck            MessageType = "ack"             // 确认消息
	
	// 连接管理
	MessageTypeDeviceRegister MessageType = "device_register" // 设备注册
	MessageTypeClientRegister MessageType = "client_register" // 客户端注册
	MessageTypeDisconnect     MessageType = "disconnect"      // 断开连接
	
	// 命令消息
	MessageTypeCommand        MessageType = "command"         // 命令消息
	MessageTypeResponse       MessageType = "response"        // 响应消息
	MessageTypeEvent          MessageType = "event"           // 事件消息
	
	// 数据消息
	MessageTypeData           MessageType = "data"            // 数据消息
	MessageTypeStream         MessageType = "stream"          // 流数据
	MessageTypeBinary         MessageType = "binary"          // 二进制数据
	
	// 服务特定消息
	MessageTypeScrcpy         MessageType = "scrcpy"          // Scrcpy消息
	MessageTypeUIAutomator    MessageType = "uiautomator"     // UIAutomator消息
	MessageTypeDeviceControl  MessageType = "device_control"  // 设备控制消息
	MessageTypeFileTransfer   MessageType = "file_transfer"   // 文件传输消息
)

// CommandType 命令类型枚举
type CommandType string

const (
	// 服务控制命令
	CommandStartScrcpy      CommandType = "start_scrcpy"      // 启动Scrcpy
	CommandStopScrcpy       CommandType = "stop_scrcpy"       // 停止Scrcpy
	CommandStartUIAutomator CommandType = "start_uiautomator" // 启动UIAutomator
	CommandStopUIAutomator  CommandType = "stop_uiautomator"  // 停止UIAutomator
	CommandStartDeviceControl CommandType = "start_device_control" // 启动设备控制
	CommandStopDeviceControl  CommandType = "stop_device_control"  // 停止设备控制
	
	// 设备操作命令
	CommandScreenshot       CommandType = "screenshot"        // 截图
	CommandGetUITree        CommandType = "get_ui_tree"       // 获取UI树
	CommandClick            CommandType = "click"             // 点击
	CommandSwipe            CommandType = "swipe"             // 滑动
	CommandInput            CommandType = "input"             // 输入文本
	CommandKeypress         CommandType = "keypress"          // 按键
	CommandInstallApp       CommandType = "install_app"       // 安装应用
	CommandUninstallApp     CommandType = "uninstall_app"     // 卸载应用
	CommandLaunchApp        CommandType = "launch_app"        // 启动应用
	CommandKillApp          CommandType = "kill_app"          // 终止应用
	
	// 系统操作命令
	CommandReboot           CommandType = "reboot"            // 重启设备
	CommandShell            CommandType = "shell"             // Shell命令
	CommandGetDeviceInfo    CommandType = "get_device_info"   // 获取设备信息
	CommandGetApps          CommandType = "get_apps"          // 获取应用列表
	CommandGetFiles         CommandType = "get_files"         // 获取文件列表
	CommandUploadFile       CommandType = "upload_file"       // 上传文件
	CommandDownloadFile     CommandType = "download_file"     // 下载文件
)

// EventType 事件类型枚举
type EventType string

const (
	// 设备事件
	EventDeviceConnected    EventType = "device_connected"    // 设备连接
	EventDeviceDisconnected EventType = "device_disconnected" // 设备断开
	EventDeviceStatusChanged EventType = "device_status_changed" // 设备状态变化
	EventDeviceError        EventType = "device_error"        // 设备错误
	
	// 服务事件
	EventServiceStarted     EventType = "service_started"     // 服务启动
	EventServiceStopped     EventType = "service_stopped"     // 服务停止
	EventServiceError       EventType = "service_error"       // 服务错误
	
	// UI事件
	EventUITreeUpdated      EventType = "ui_tree_updated"     // UI树更新
	EventUIActionExecuted   EventType = "ui_action_executed"  // UI操作执行
	EventAppLaunched        EventType = "app_launched"        // 应用启动
	EventAppClosed          EventType = "app_closed"          // 应用关闭
	
	// 文件传输事件
	EventFileUploadStarted  EventType = "file_upload_started"  // 文件上传开始
	EventFileUploadProgress EventType = "file_upload_progress" // 文件上传进度
	EventFileUploadComplete EventType = "file_upload_complete" // 文件上传完成
	EventFileDownloadStarted EventType = "file_download_started" // 文件下载开始
	EventFileDownloadProgress EventType = "file_download_progress" // 文件下载进度
	EventFileDownloadComplete EventType = "file_download_complete" // 文件下载完成
)

// StatusType 状态类型枚举
type StatusType string

const (
	StatusSuccess   StatusType = "success"   // 成功
	StatusError     StatusType = "error"     // 错误
	StatusPending   StatusType = "pending"   // 待处理
	StatusProgress  StatusType = "progress"  // 进行中
	StatusTimeout   StatusType = "timeout"   // 超时
	StatusCancelled StatusType = "cancelled" // 已取消
)

// 消息数据结构定义

// DeviceRegisterData 设备注册数据
type DeviceRegisterData struct {
	DeviceSerial string                 `json:"device_serial"`
	DeviceInfo   map[string]interface{} `json:"device_info"`
	Capabilities []string               `json:"capabilities"`
	Version      string                 `json:"version"`
}

// ClientRegisterData 客户端注册数据
type ClientRegisterData struct {
	ClientID    string                 `json:"client_id"`
	ClientInfo  map[string]interface{} `json:"client_info"`
	UserAgent   string                 `json:"user_agent"`
	Version     string                 `json:"version"`
}

// CommandData 命令数据
type CommandData struct {
	Command    CommandType            `json:"command"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	Timeout    int                    `json:"timeout,omitempty"` // 超时时间(秒)
	Async      bool                   `json:"async,omitempty"`   // 是否异步执行
}

// ResponseData 响应数据
type ResponseData struct {
	Success   bool                   `json:"success"`
	Data      interface{}            `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Duration  int64                  `json:"duration,omitempty"` // 执行时长(毫秒)
	Timestamp int64                  `json:"timestamp"`
}

// EventData 事件数据
type EventData struct {
	Event     EventType              `json:"event"`
	Data      interface{}            `json:"data,omitempty"`
	Source    string                 `json:"source,omitempty"`   // 事件来源
	Severity  string                 `json:"severity,omitempty"` // 严重程度
	Timestamp int64                  `json:"timestamp"`
}

// StreamData 流数据
type StreamData struct {
	StreamType string      `json:"stream_type"` // video, audio, ui_tree, etc.
	Format     string      `json:"format"`      // h264, pcm, json, etc.
	Data       interface{} `json:"data"`
	Sequence   int64       `json:"sequence"`    // 序列号
	Timestamp  int64       `json:"timestamp"`
}

// BinaryData 二进制数据
type BinaryData struct {
	Type     string `json:"type"`     // 数据类型
	Size     int64  `json:"size"`     // 数据大小
	Checksum string `json:"checksum"` // 校验和
	Metadata JSON   `json:"metadata,omitempty"`
}

// ScrcpyData Scrcpy专用数据
type ScrcpyData struct {
	Action     string      `json:"action"`     // start, stop, config, frame
	Config     JSON        `json:"config,omitempty"`
	Frame      interface{} `json:"frame,omitempty"`
	Resolution string      `json:"resolution,omitempty"`
	Bitrate    int         `json:"bitrate,omitempty"`
}

// UIAutomatorData UIAutomator专用数据
type UIAutomatorData struct {
	Action   string      `json:"action"` // get_tree, click, swipe, input
	Target   interface{} `json:"target,omitempty"`
	UITree   interface{} `json:"ui_tree,omitempty"`
	Result   interface{} `json:"result,omitempty"`
}

// DeviceControlData 设备控制专用数据
type DeviceControlData struct {
	Action     string                 `json:"action"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	Result     interface{}            `json:"result,omitempty"`
}

// FileTransferData 文件传输数据
type FileTransferData struct {
	Action       string `json:"action"`        // upload, download, progress
	FileName     string `json:"file_name"`
	FilePath     string `json:"file_path"`
	FileSize     int64  `json:"file_size"`
	TransferID   string `json:"transfer_id"`
	Progress     int    `json:"progress"`      // 0-100
	Speed        int64  `json:"speed"`         // bytes/second
	Status       string `json:"status"`
}

// JSON 自定义JSON类型
type JSON map[string]interface{}

// NewMessage 创建新消息
func NewMessage(msgType MessageType, action string, data interface{}) *Message {
	return &Message{
		ID:        generateMessageID(),
		Type:      msgType,
		Action:    action,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

// NewCommandMessage 创建命令消息
func NewCommandMessage(command CommandType, params map[string]interface{}) *Message {
	data := CommandData{
		Command:    command,
		Parameters: params,
	}
	return NewMessage(MessageTypeCommand, string(command), data)
}

// NewResponseMessage 创建响应消息
func NewResponseMessage(requestID string, success bool, data interface{}, err string) *Message {
	respData := ResponseData{
		Success:   success,
		Data:      data,
		Error:     err,
		Timestamp: time.Now().Unix(),
	}
	
	msg := NewMessage(MessageTypeResponse, "response", respData)
	msg.RequestID = requestID
	
	if success {
		msg.Status = string(StatusSuccess)
	} else {
		msg.Status = string(StatusError)
	}
	
	return msg
}

// NewEventMessage 创建事件消息
func NewEventMessage(eventType EventType, eventData interface{}) *Message {
	data := EventData{
		Event:     eventType,
		Data:      eventData,
		Timestamp: time.Now().Unix(),
	}
	return NewMessage(MessageTypeEvent, string(eventType), data)
}

// NewErrorMessage 创建错误消息
func NewErrorMessage(error string, requestID string) *Message {
	msg := NewMessage(MessageTypeError, "error", map[string]string{"error": error})
	msg.RequestID = requestID
	msg.Status = string(StatusError)
	msg.Error = error
	return msg
}

// ToJSON 转换为JSON字节数组
func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// FromJSON 从JSON字节数组解析
func (m *Message) FromJSON(data []byte) error {
	return json.Unmarshal(data, m)
}

// IsCommand 判断是否为命令消息
func (m *Message) IsCommand() bool {
	return m.Type == MessageTypeCommand
}

// IsResponse 判断是否为响应消息
func (m *Message) IsResponse() bool {
	return m.Type == MessageTypeResponse
}

// IsEvent 判断是否为事件消息
func (m *Message) IsEvent() bool {
	return m.Type == MessageTypeEvent
}

// IsError 判断是否为错误消息
func (m *Message) IsError() bool {
	return m.Type == MessageTypeError || m.Status == string(StatusError)
}

// IsSuccess 判断是否为成功消息
func (m *Message) IsSuccess() bool {
	return m.Status == string(StatusSuccess)
}

// GetCommandType 获取命令类型
func (m *Message) GetCommandType() (CommandType, bool) {
	if !m.IsCommand() {
		return "", false
	}
	
	if data, ok := m.Data.(map[string]interface{}); ok {
		if command, exists := data["command"]; exists {
			if commandStr, ok := command.(string); ok {
				return CommandType(commandStr), true
			}
		}
	}
	
	// 备选方案：从Action字段获取
	return CommandType(m.Action), true
}

// GetEventType 获取事件类型
func (m *Message) GetEventType() (EventType, bool) {
	if !m.IsEvent() {
		return "", false
	}
	
	if data, ok := m.Data.(map[string]interface{}); ok {
		if event, exists := data["event"]; exists {
			if eventStr, ok := event.(string); ok {
				return EventType(eventStr), true
			}
		}
	}
	
	// 备选方案：从Action字段获取
	return EventType(m.Action), true
}

// SetRequestID 设置请求ID
func (m *Message) SetRequestID(requestID string) *Message {
	m.RequestID = requestID
	return m
}

// SetTarget 设置目标
func (m *Message) SetTarget(target string) *Message {
	m.Target = target
	return m
}

// SetMetadata 设置元数据
func (m *Message) SetMetadata(metadata JSON) *Message {
	m.Metadata = metadata
	return m
}

// generateMessageID 生成消息ID
func generateMessageID() string {
	return fmt.Sprintf("msg_%d_%d", time.Now().UnixNano(), rand.Int63())
}

// 辅助函数
import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func init() {
	// 初始化随机数生成器
}

// 消息验证

// Validate 验证消息格式
func (m *Message) Validate() error {
	if m.Type == "" {
		return fmt.Errorf("消息类型不能为空")
	}
	
	if m.Action == "" {
		return fmt.Errorf("消息操作不能为空")
	}
	
	if m.Timestamp <= 0 {
		m.Timestamp = time.Now().Unix()
	}
	
	if m.ID == "" {
		m.ID = generateMessageID()
	}
	
	return nil
}

// IsExpired 判断消息是否过期
func (m *Message) IsExpired(timeout time.Duration) bool {
	if timeout <= 0 {
		return false
	}
	
	messageTime := time.Unix(m.Timestamp, 0)
	return time.Since(messageTime) > timeout
}