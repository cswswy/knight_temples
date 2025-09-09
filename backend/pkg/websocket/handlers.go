package websocket

import (
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/knight_temples/backend/pkg/services"
)

// Handlers WebSocket处理器集合
type Handlers struct {
	logger         *zap.Logger
	serviceManager *services.Manager
}

// NewHandlers 创建处理器集合
func NewHandlers(logger *zap.Logger, serviceManager *services.Manager) *Handlers {
	return &Handlers{
		logger:         logger,
		serviceManager: serviceManager,
	}
}

// RegisterRoutes 注册所有路由
func (h *Handlers) RegisterRoutes(router *Router) {
	// 系统消息处理
	systemGroup := router.Group(MessageTypeSystem)
	systemGroup.HandleFunc("ping", h.HandlePing)
	systemGroup.HandleFunc("pong", h.HandlePong)
	systemGroup.HandleFunc("connection_established", h.HandleConnectionEstablished)
	systemGroup.HandleFunc("subscribe_device", h.HandleDeviceSubscription)
	systemGroup.HandleFunc("unsubscribe_device", h.HandleDeviceUnsubscription)

	// 设备注册处理
	router.HandleFunc(MessageTypeDeviceRegister, "register", h.HandleDeviceRegister)
	
	// 客户端注册处理
	router.HandleFunc(MessageTypeClientRegister, "register", h.HandleClientRegister)
	
	// 命令处理
	commandGroup := router.Group(MessageTypeCommand)
	commandGroup.HandleFunc("start_scrcpy", h.HandleStartScrcpy)
	commandGroup.HandleFunc("stop_scrcpy", h.HandleStopScrcpy)
	commandGroup.HandleFunc("start_uiautomator", h.HandleStartUIAutomator)
	commandGroup.HandleFunc("stop_uiautomator", h.HandleStopUIAutomator)
	commandGroup.HandleFunc("start_device_control", h.HandleStartDeviceControl)
	commandGroup.HandleFunc("stop_device_control", h.HandleStopDeviceControl)
	commandGroup.HandleFunc("screenshot", h.HandleScreenshot)
	commandGroup.HandleFunc("get_ui_tree", h.HandleGetUITree)
	commandGroup.HandleFunc("click", h.HandleClick)
	commandGroup.HandleFunc("swipe", h.HandleSwipe)
	commandGroup.HandleFunc("input", h.HandleInput)
	commandGroup.HandleFunc("keypress", h.HandleKeypress)
	commandGroup.HandleFunc("get_device_info", h.HandleGetDeviceInfo)
	
	// 数据处理
	dataGroup := router.Group(MessageTypeData)
	dataGroup.HandleFunc("scrcpy_frame", h.HandleScrcpyFrame)
	dataGroup.HandleFunc("ui_tree", h.HandleUITree)
	dataGroup.HandleFunc("screenshot_data", h.HandleScreenshotData)
	
	// 事件处理
	eventGroup := router.Group(MessageTypeEvent)
	eventGroup.HandleFunc("device_connected", h.HandleDeviceConnected)
	eventGroup.HandleFunc("device_disconnected", h.HandleDeviceDisconnected)
	eventGroup.HandleFunc("service_started", h.HandleServiceStarted)
	eventGroup.HandleFunc("service_stopped", h.HandleServiceStopped)
	
	// 错误处理
	router.HandleFunc(MessageTypeError, "*", h.HandleError)
	
	h.logger.Info("WebSocket路由注册完成")
}

// 系统消息处理器

// HandlePing 处理ping消息
func (h *Handlers) HandlePing(ctx *Context) error {
	ctx.Logger.Debug("收到ping消息", zap.String("connection_id", ctx.Connection.ID))
	
	// 更新最后ping时间
	ctx.Connection.UpdatePing()
	
	// 发送pong响应
	pongMsg := NewMessage(MessageTypeSystem, "pong", map[string]interface{}{
		"server_time": time.Now().Unix(),
	})
	
	return ctx.Send(pongMsg)
}

// HandlePong 处理pong消息
func (h *Handlers) HandlePong(ctx *Context) error {
	ctx.Logger.Debug("收到pong消息", zap.String("connection_id", ctx.Connection.ID))
	
	// 更新最后ping时间
	ctx.Connection.UpdatePing()
	
	return nil
}

// HandleConnectionEstablished 处理连接建立消息
func (h *Handlers) HandleConnectionEstablished(ctx *Context) error {
	return ctx.SendSuccess(map[string]interface{}{
		"message": "连接已建立",
		"connection_id": ctx.Connection.ID,
		"server_time": time.Now().Unix(),
	})
}

// HandleDeviceSubscription 处理设备订阅
func (h *Handlers) HandleDeviceSubscription(ctx *Context) error {
	deviceSerial := ctx.ParamString("device_serial")
	if deviceSerial == "" {
		return ctx.SendError("设备序列号不能为空")
	}
	
	if ctx.Connection.SubscribedDevices == nil {
		ctx.Connection.SubscribedDevices = make(map[string]bool)
	}
	ctx.Connection.SubscribedDevices[deviceSerial] = true
	
	ctx.Logger.Info("客户端订阅设备",
		zap.String("client_id", ctx.Connection.ClientID),
		zap.String("device_serial", deviceSerial),
	)
	
	return ctx.SendSuccess(map[string]interface{}{
		"device_serial": deviceSerial,
		"subscribed": true,
	})
}

// HandleDeviceUnsubscription 处理设备取消订阅
func (h *Handlers) HandleDeviceUnsubscription(ctx *Context) error {
	deviceSerial := ctx.ParamString("device_serial")
	if deviceSerial == "" {
		return ctx.SendError("设备序列号不能为空")
	}
	
	if ctx.Connection.SubscribedDevices != nil {
		delete(ctx.Connection.SubscribedDevices, deviceSerial)
	}
	
	ctx.Logger.Info("客户端取消订阅设备",
		zap.String("client_id", ctx.Connection.ClientID),
		zap.String("device_serial", deviceSerial),
	)
	
	return ctx.SendSuccess(map[string]interface{}{
		"device_serial": deviceSerial,
		"subscribed": false,
	})
}

// 注册处理器

// HandleDeviceRegister 处理设备注册
func (h *Handlers) HandleDeviceRegister(ctx *Context) error {
	var regData DeviceRegisterData
	
	// 解析注册数据
	if err := h.parseMessageData(ctx.Message, &regData); err != nil {
		return ctx.SendError(fmt.Sprintf("注册数据格式错误: %v", err))
	}
	
	if regData.DeviceSerial == "" {
		return ctx.SendError("设备序列号不能为空")
	}
	
	// 更新连接信息
	ctx.Connection.Type = ConnectionTypeDevice
	ctx.Connection.DeviceSerial = regData.DeviceSerial
	ctx.Connection.DeviceInfo = regData.DeviceInfo
	
	ctx.Logger.Info("设备注册成功",
		zap.String("device_serial", regData.DeviceSerial),
		zap.String("connection_id", ctx.Connection.ID),
	)
	
	return ctx.SendSuccess(map[string]interface{}{
		"device_serial": regData.DeviceSerial,
		"connection_id": ctx.Connection.ID,
		"capabilities": regData.Capabilities,
	})
}

// HandleClientRegister 处理客户端注册
func (h *Handlers) HandleClientRegister(ctx *Context) error {
	var regData ClientRegisterData
	
	// 解析注册数据
	if err := h.parseMessageData(ctx.Message, &regData); err != nil {
		return ctx.SendError(fmt.Sprintf("注册数据格式错误: %v", err))
	}
	
	if regData.ClientID == "" {
		regData.ClientID = ctx.Connection.ID // 使用连接ID作为客户端ID
	}
	
	// 更新连接信息
	ctx.Connection.Type = ConnectionTypeClient
	ctx.Connection.ClientID = regData.ClientID
	ctx.Connection.ClientInfo = regData.ClientInfo
	
	ctx.Logger.Info("客户端注册成功",
		zap.String("client_id", regData.ClientID),
		zap.String("connection_id", ctx.Connection.ID),
	)
	
	return ctx.SendSuccess(map[string]interface{}{
		"client_id": regData.ClientID,
		"connection_id": ctx.Connection.ID,
	})
}

// 命令处理器

// HandleStartScrcpy 处理启动Scrcpy命令
func (h *Handlers) HandleStartScrcpy(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以启动Scrcpy")
	}
	
	// 解析参数
	config := ctx.Param("config")
	resolution := ctx.ParamString("resolution")
	bitrate := ctx.ParamInt("bitrate")
	
	ctx.Logger.Info("启动Scrcpy服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.String("resolution", resolution),
		zap.Int("bitrate", bitrate),
	)
	
	// 启动Scrcpy服务
	if err := h.serviceManager.StartService(ctx.Connection.DeviceSerial, services.ServiceTypeScrcpy, nil); err != nil {
		ctx.Logger.Error("启动Scrcpy服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("启动Scrcpy服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "scrcpy",
		"status": "started",
		"config": config,
		"resolution": resolution,
		"bitrate": bitrate,
	})
}

// HandleStopScrcpy 处理停止Scrcpy命令
func (h *Handlers) HandleStopScrcpy(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以停止Scrcpy")
	}
	
	ctx.Logger.Info("停止Scrcpy服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 停止Scrcpy服务
	if err := h.serviceManager.StopService(ctx.Connection.DeviceSerial, services.ServiceTypeScrcpy); err != nil {
		ctx.Logger.Error("停止Scrcpy服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("停止Scrcpy服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "scrcpy",
		"status": "stopped",
	})
}

// HandleStartUIAutomator 处理启动UIAutomator命令
func (h *Handlers) HandleStartUIAutomator(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以启动UIAutomator")
	}
	
	ctx.Logger.Info("启动UIAutomator服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 启动UIAutomator服务
	if err := h.serviceManager.StartService(ctx.Connection.DeviceSerial, services.ServiceTypeUIAutomator, nil); err != nil {
		ctx.Logger.Error("启动UIAutomator服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("启动UIAutomator服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "uiautomator",
		"status": "started",
	})
}

// HandleStopUIAutomator 处理停止UIAutomator命令
func (h *Handlers) HandleStopUIAutomator(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以停止UIAutomator")
	}
	
	ctx.Logger.Info("停止UIAutomator服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 停止UIAutomator服务
	if err := h.serviceManager.StopService(ctx.Connection.DeviceSerial, services.ServiceTypeUIAutomator); err != nil {
		ctx.Logger.Error("停止UIAutomator服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("停止UIAutomator服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "uiautomator",
		"status": "stopped",
	})
}

// HandleStartDeviceControl 处理启动设备控制命令
func (h *Handlers) HandleStartDeviceControl(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以启动设备控制")
	}
	
	ctx.Logger.Info("启动设备控制服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 启动设备控制服务
	if err := h.serviceManager.StartService(ctx.Connection.DeviceSerial, services.ServiceTypeDeviceControl, nil); err != nil {
		ctx.Logger.Error("启动设备控制服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("启动设备控制服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "device_control",
		"status": "started",
	})
}

// HandleStopDeviceControl 处理停止设备控制命令
func (h *Handlers) HandleStopDeviceControl(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以停止设备控制")
	}
	
	ctx.Logger.Info("停止设备控制服务",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 停止设备控制服务
	if err := h.serviceManager.StopService(ctx.Connection.DeviceSerial, services.ServiceTypeDeviceControl); err != nil {
		ctx.Logger.Error("停止设备控制服务失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("停止设备控制服务失败: %v", err))
	}
	
	return ctx.SendSuccess(map[string]interface{}{
		"service": "device_control",
		"status": "stopped",
	})
}

// HandleScreenshot 处理截图命令
func (h *Handlers) HandleScreenshot(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以执行截图")
	}
	
	quality := ctx.ParamInt("quality")
	if quality == 0 {
		quality = 90 // 默认质量
	}
	
	ctx.Logger.Info("执行截图命令",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.Int("quality", quality),
	)
	
	// 获取UIAutomator管理器并执行截图
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	screenshot, err := uiautomatorManager.ScreenshotDevice(ctx.Connection.DeviceSerial)
	if err != nil {
		ctx.Logger.Error("截图操作失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("截图操作失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "screenshot",
		"status": "completed",
		"quality": quality,
		"image_size": len(screenshot),
		"image_data": screenshot,
	})
}

// HandleGetUITree 处理获取UI树命令
func (h *Handlers) HandleGetUITree(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以获取UI树")
	}
	
	compressed := ctx.ParamBool("compressed")
	
	ctx.Logger.Info("获取UI树",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.Bool("compressed", compressed),
	)
	
	// 获取UIAutomator管理器并获取UI树
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	if err := uiautomatorManager.GetUITreeDevice(ctx.Connection.DeviceSerial); err != nil {
		ctx.Logger.Error("获取UI树失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("获取UI树失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "get_ui_tree",
		"status": "processing",
		"compressed": compressed,
		"message": "UI树获取请求已发送，结果将通过数据消息推送",
	})
}

// HandleClick 处理点击命令
func (h *Handlers) HandleClick(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以执行点击")
	}
	
	x := ctx.ParamInt("x")
	y := ctx.ParamInt("y")
	
	if x == 0 || y == 0 {
		return ctx.SendError("坐标参数无效")
	}
	
	ctx.Logger.Info("执行点击操作",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.Int("x", x),
		zap.Int("y", y),
	)
	
	// 获取UIAutomator管理器并执行点击
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	if err := uiautomatorManager.ClickDevice(ctx.Connection.DeviceSerial, x, y); err != nil {
		ctx.Logger.Error("点击操作失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("点击操作失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "click",
		"x": x,
		"y": y,
		"status": "executed",
	})
}

// HandleSwipe 处理滑动命令
func (h *Handlers) HandleSwipe(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以执行滑动")
	}
	
	startX := ctx.ParamInt("start_x")
	startY := ctx.ParamInt("start_y")
	endX := ctx.ParamInt("end_x")
	endY := ctx.ParamInt("end_y")
	duration := ctx.ParamInt("duration")
	
	if startX == 0 || startY == 0 || endX == 0 || endY == 0 {
		return ctx.SendError("滑动坐标参数无效")
	}
	
	if duration == 0 {
		duration = 300 // 默认300ms
	}
	
	ctx.Logger.Info("执行滑动操作",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.Int("start_x", startX),
		zap.Int("start_y", startY),
		zap.Int("end_x", endX),
		zap.Int("end_y", endY),
		zap.Int("duration", duration),
	)
	
	// 获取UIAutomator管理器并执行滑动
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	if err := uiautomatorManager.SwipeDevice(ctx.Connection.DeviceSerial, startX, startY, endX, endY); err != nil {
		ctx.Logger.Error("滑动操作失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("滑动操作失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "swipe",
		"start_x": startX,
		"start_y": startY,
		"end_x": endX,
		"end_y": endY,
		"duration": duration,
		"status": "executed",
	})
}

// HandleInput 处理输入命令
func (h *Handlers) HandleInput(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以执行输入")
	}
	
	text := ctx.ParamString("text")
	if text == "" {
		return ctx.SendError("输入文本不能为空")
	}
	
	ctx.Logger.Info("执行输入操作",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.String("text", text),
	)
	
	// 获取UIAutomator管理器并执行输入
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	if err := uiautomatorManager.InputDevice(ctx.Connection.DeviceSerial, text); err != nil {
		ctx.Logger.Error("输入操作失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("输入操作失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "input",
		"text": text,
		"status": "executed",
	})
}

// HandleKeypress 处理按键命令
func (h *Handlers) HandleKeypress(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以执行按键")
	}
	
	keyCode := ctx.ParamInt("key_code")
	keyName := ctx.ParamString("key_name")
	
	if keyCode == 0 && keyName == "" {
		return ctx.SendError("必须提供按键代码或按键名称")
	}
	
	ctx.Logger.Info("执行按键操作",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.Int("key_code", keyCode),
		zap.String("key_name", keyName),
	)
	
	// 获取UIAutomator管理器并执行按键
	_, uiautomatorManager, _ := h.serviceManager.GetSubManagers()
	if err := uiautomatorManager.KeyPressDevice(ctx.Connection.DeviceSerial, keyCode); err != nil {
		ctx.Logger.Error("按键操作失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("按键操作失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"action": "keypress",
		"key_code": keyCode,
		"key_name": keyName,
		"status": "executed",
	})
}

// HandleGetDeviceInfo 处理获取设备信息命令
func (h *Handlers) HandleGetDeviceInfo(ctx *Context) error {
	if ctx.Connection.Type != ConnectionTypeDevice {
		return ctx.SendError("只有设备连接可以获取设备信息")
	}
	
	ctx.Logger.Info("获取设备信息",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 获取设备控制管理器并获取设备信息
	_, _, deviceControlManager := h.serviceManager.GetSubManagers()
	deviceInfo, err := deviceControlManager.GetDeviceInfo(ctx.Connection.DeviceSerial)
	if err != nil {
		ctx.Logger.Error("获取设备信息失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
		return ctx.SendError(fmt.Sprintf("获取设备信息失败: %v", err))
	}

	return ctx.SendSuccess(map[string]interface{}{
		"device_info": deviceInfo,
		"connection_time": ctx.Connection.ConnectedAt,
		"messages_sent": ctx.Connection.MessagesSent,
		"messages_received": ctx.Connection.MessagesReceived,
	})
}

// 数据处理器

// HandleScrcpyFrame 处理Scrcpy视频帧数据
func (h *Handlers) HandleScrcpyFrame(ctx *Context) error {
	// 转发给订阅的客户端
	// TODO: 实现转发逻辑
	
	ctx.Logger.Debug("收到Scrcpy视频帧",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	return nil
}

// HandleUITree 处理UI树数据
func (h *Handlers) HandleUITree(ctx *Context) error {
	// 转发给订阅的客户端
	// TODO: 实现转发逻辑
	
	ctx.Logger.Debug("收到UI树数据",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	return nil
}

// HandleScreenshotData 处理截图数据
func (h *Handlers) HandleScreenshotData(ctx *Context) error {
	// 转发给订阅的客户端
	// TODO: 实现转发逻辑
	
	ctx.Logger.Debug("收到截图数据",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	return nil
}

// 事件处理器

// HandleDeviceConnected 处理设备连接事件
func (h *Handlers) HandleDeviceConnected(ctx *Context) error {
	ctx.Logger.Info("设备连接事件",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 通知服务管理器设备连接事件
	if err := h.serviceManager.ConnectDevice(ctx.Connection.DeviceSerial); err != nil {
		ctx.Logger.Error("处理设备连接事件失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
	}

	return nil
}

// HandleDeviceDisconnected 处理设备断开事件
func (h *Handlers) HandleDeviceDisconnected(ctx *Context) error {
	ctx.Logger.Info("设备断开事件",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
	)
	
	// 通知服务管理器设备断开事件
	if err := h.serviceManager.DisconnectDevice(ctx.Connection.DeviceSerial); err != nil {
		ctx.Logger.Error("处理设备断开事件失败",
			zap.String("device_serial", ctx.Connection.DeviceSerial),
			zap.Error(err),
		)
	}

	return nil
}

// HandleServiceStarted 处理服务启动事件
func (h *Handlers) HandleServiceStarted(ctx *Context) error {
	serviceName := ctx.ParamString("service")
	
	ctx.Logger.Info("服务启动事件",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.String("service", serviceName),
	)
	
	// 记录服务启动事件，无需额外处理
	// 服务管理器已经处理了服务状态管理

	return nil
}

// HandleServiceStopped 处理服务停止事件
func (h *Handlers) HandleServiceStopped(ctx *Context) error {
	serviceName := ctx.ParamString("service")
	
	ctx.Logger.Info("服务停止事件",
		zap.String("device_serial", ctx.Connection.DeviceSerial),
		zap.String("service", serviceName),
	)
	
	// 记录服务停止事件，无需额外处理
	// 服务管理器已经处理了服务状态管理

	return nil
}

// HandleError 处理错误消息
func (h *Handlers) HandleError(ctx *Context) error {
	errorMsg := ctx.ParamString("error")
	
	ctx.Logger.Error("收到错误消息",
		zap.String("connection_id", ctx.Connection.ID),
		zap.String("error", errorMsg),
	)
	
	// 记录错误消息，可以在此处添加错误统计或告警逻辑
	// 暂时只记录日志，不进行额外处理
	
	return nil
}

// 辅助方法

// parseMessageData 解析消息数据
func (h *Handlers) parseMessageData(msg *Message, dest interface{}) error {
	if msg.Data == nil {
		return fmt.Errorf("消息数据为空")
	}
	
	// 先转换为JSON字节，再解析到目标结构
	jsonData, err := json.Marshal(msg.Data)
	if err != nil {
		return fmt.Errorf("序列化消息数据失败: %w", err)
	}
	
	if err := json.Unmarshal(jsonData, dest); err != nil {
		return fmt.Errorf("解析消息数据失败: %w", err)
	}
	
	return nil
}