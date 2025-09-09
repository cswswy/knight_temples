package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/knight_temples/backend/pkg/services"
)

// ActionController 设备操作控制器
type ActionController struct {
	serviceManager *services.Manager
	logger        *zap.Logger
}

// NewActionController 创建操作控制器
func NewActionController(serviceManager *services.Manager, logger *zap.Logger) *ActionController {
	return &ActionController{
		serviceManager: serviceManager,
		logger:        logger,
	}
}

// RegisterRoutes 注册路由
func (ac *ActionController) RegisterRoutes(r *gin.RouterGroup) {
	actions := r.Group("/devices/:serial/actions")
	{
		// UIAutomator操作
		actions.POST("/click", ac.Click)
		actions.POST("/long-click", ac.LongClick)
		actions.POST("/swipe", ac.Swipe)
		actions.POST("/input", ac.Input)
		actions.POST("/keypress", ac.KeyPress)
		actions.POST("/scroll", ac.Scroll)
		actions.POST("/screenshot", ac.Screenshot)
		actions.POST("/ui-tree", ac.GetUITree)
		actions.POST("/find-element", ac.FindElement)

		// 设备控制操作
		actions.POST("/reboot", ac.Reboot)
		actions.POST("/shutdown", ac.Shutdown)
		actions.POST("/screen-on", ac.ScreenOn)
		actions.POST("/screen-off", ac.ScreenOff)
		actions.POST("/volume-up", ac.VolumeUp)
		actions.POST("/volume-down", ac.VolumeDown)
		actions.POST("/volume-set", ac.VolumeSet)
		actions.POST("/wifi-toggle", ac.WiFiToggle)
		actions.POST("/data-toggle", ac.DataToggle)

		// 应用管理
		actions.POST("/app/install", ac.InstallApp)
		actions.POST("/app/start", ac.StartApp)
		actions.POST("/app/stop", ac.StopApp)

		// 系统信息获取
		actions.GET("/device-info", ac.GetDeviceInfo)
		actions.GET("/battery-info", ac.GetBatteryInfo)
		actions.GET("/storage-info", ac.GetStorageInfo)
		actions.GET("/memory-info", ac.GetMemoryInfo)
		actions.GET("/cpu-info", ac.GetCPUInfo)

		// 批量操作
		batch := actions.Group("/batch")
		{
			batch.POST("/click", ac.BatchClick)
			batch.POST("/input", ac.BatchInput)
			batch.POST("/keypress", ac.BatchKeyPress)
			batch.POST("/screenshot", ac.BatchScreenshot)
			batch.POST("/app/start", ac.BatchStartApp)
			batch.POST("/app/stop", ac.BatchStopApp)
		}
	}
}

// UI操作相关请求结构
type ClickRequest struct {
	X int `json:"x" binding:"required"`
	Y int `json:"y" binding:"required"`
}

type SwipeRequest struct {
	StartX int `json:"start_x" binding:"required"`
	StartY int `json:"start_y" binding:"required"`
	EndX   int `json:"end_x" binding:"required"`
	EndY   int `json:"end_y" binding:"required"`
}

type InputRequest struct {
	Text string `json:"text" binding:"required"`
}

type KeyPressRequest struct {
	KeyCode int    `json:"key_code"`
	KeyName string `json:"key_name"`
}

type ScrollRequest struct {
	Direction string `json:"direction" binding:"required"`
	Steps     int    `json:"steps"`
}

type FindElementRequest struct {
	Selector map[string]interface{} `json:"selector" binding:"required"`
}

// 设备控制相关请求结构
type VolumeSetRequest struct {
	Volume     int    `json:"volume" binding:"required,min=0,max=100"`
	StreamType string `json:"stream_type"`
}

type WiFiToggleRequest struct {
	Enabled bool `json:"enabled"`
}

type AppOperationRequest struct {
	PackageName  string `json:"package_name" binding:"required"`
	ActivityName string `json:"activity_name,omitempty"`
	APKPath      string `json:"apk_path,omitempty"`
	Replace      bool   `json:"replace,omitempty"`
	AllowTest    bool   `json:"allow_test,omitempty"`
}

// 批量操作请求结构
type BatchOperationRequest struct {
	DeviceSerials []string    `json:"device_serials" binding:"required"`
	Action        string      `json:"action" binding:"required"`
	Parameters    interface{} `json:"parameters"`
}

// UIAutomator 操作处理器

// Click 点击操作
func (ac *ActionController) Click(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req ClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("执行点击操作",
		zap.String("device", deviceSerial),
		zap.Int("x", req.X),
		zap.Int("y", req.Y),
	)

	// 获取子管理器
	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.ClickDevice(deviceSerial, req.X, req.Y); err != nil {
		ac.logger.Error("点击操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "点击操作失败",
			"code":    "CLICK_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "点击操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "click",
			"x":             req.X,
			"y":             req.Y,
		},
	})
}

// LongClick 长按操作
func (ac *ActionController) LongClick(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req ClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("执行长按操作",
		zap.String("device", deviceSerial),
		zap.Int("x", req.X),
		zap.Int("y", req.Y),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.LongClickDevice(deviceSerial, req.X, req.Y); err != nil {
		ac.logger.Error("长按操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "长按操作失败",
			"code":    "LONG_CLICK_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "长按操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "long_click",
			"x":             req.X,
			"y":             req.Y,
		},
	})
}

// Swipe 滑动操作
func (ac *ActionController) Swipe(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("执行滑动操作",
		zap.String("device", deviceSerial),
		zap.Int("start_x", req.StartX),
		zap.Int("start_y", req.StartY),
		zap.Int("end_x", req.EndX),
		zap.Int("end_y", req.EndY),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.SwipeDevice(deviceSerial, req.StartX, req.StartY, req.EndX, req.EndY); err != nil {
		ac.logger.Error("滑动操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "滑动操作失败",
			"code":    "SWIPE_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "滑动操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "swipe",
			"start_x":       req.StartX,
			"start_y":       req.StartY,
			"end_x":         req.EndX,
			"end_y":         req.EndY,
		},
	})
}

// Input 输入操作
func (ac *ActionController) Input(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req InputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("执行输入操作",
		zap.String("device", deviceSerial),
		zap.String("text", req.Text),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.InputDevice(deviceSerial, req.Text); err != nil {
		ac.logger.Error("输入操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "输入操作失败",
			"code":    "INPUT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "输入操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "input",
			"text":          req.Text,
		},
	})
}

// KeyPress 按键操作
func (ac *ActionController) KeyPress(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req KeyPressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	if req.KeyCode == 0 && req.KeyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "必须提供按键代码或按键名称",
			"code":    "MISSING_KEY_PARAMETER",
			"message": "Either key_code or key_name must be provided",
		})
		return
	}

	ac.logger.Info("执行按键操作",
		zap.String("device", deviceSerial),
		zap.Int("key_code", req.KeyCode),
		zap.String("key_name", req.KeyName),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	// 使用键码或默认键码
	keyCode := req.KeyCode
	if keyCode == 0 {
		// 这里可以添加按键名称到键码的映射
		// 简化示例，使用默认值
		keyCode = 4 // KEYCODE_BACK
	}

	if err := uiautomatorManager.KeyPressDevice(deviceSerial, keyCode); err != nil {
		ac.logger.Error("按键操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "按键操作失败",
			"code":    "KEYPRESS_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "按键操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "keypress",
			"key_code":      keyCode,
			"key_name":      req.KeyName,
		},
	})
}

// Scroll 滚动操作
func (ac *ActionController) Scroll(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req ScrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	if req.Steps == 0 {
		req.Steps = 3 // 默认滚动步数
	}

	ac.logger.Info("执行滚动操作",
		zap.String("device", deviceSerial),
		zap.String("direction", req.Direction),
		zap.Int("steps", req.Steps),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.ScrollDevice(deviceSerial, req.Direction, req.Steps); err != nil {
		ac.logger.Error("滚动操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "滚动操作失败",
			"code":    "SCROLL_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "滚动操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "scroll",
			"direction":     req.Direction,
			"steps":         req.Steps,
		},
	})
}

// Screenshot 截图操作
func (ac *ActionController) Screenshot(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	ac.logger.Info("执行截图操作", zap.String("device", deviceSerial))

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	screenshot, err := uiautomatorManager.ScreenshotDevice(deviceSerial)
	if err != nil {
		ac.logger.Error("截图操作失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "截图操作失败",
			"code":    "SCREENSHOT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "截图操作成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "screenshot",
			"image_size":    len(screenshot),
			"image_data":    screenshot, // base64编码的图片数据
		},
	})
}

// GetUITree 获取UI树
func (ac *ActionController) GetUITree(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	ac.logger.Info("获取UI树", zap.String("device", deviceSerial))

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	if err := uiautomatorManager.GetUITreeDevice(deviceSerial); err != nil {
		ac.logger.Error("获取UI树失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取UI树失败",
			"code":    "UI_TREE_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "UI树获取请求已发送，结果将通过WebSocket推送",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "get_ui_tree",
			"status":        "processing",
		},
	})
}

// FindElement 查找元素
func (ac *ActionController) FindElement(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req FindElementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("查找UI元素",
		zap.String("device", deviceSerial),
		zap.Any("selector", req.Selector),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	elements, err := uiautomatorManager.FindElementDevice(deviceSerial, req.Selector)
	if err != nil {
		ac.logger.Error("查找元素失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "查找元素失败",
			"code":    "FIND_ELEMENT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "查找元素成功",
		"data": gin.H{
			"device_serial":  deviceSerial,
			"action":         "find_element",
			"selector":       req.Selector,
			"elements":       elements,
			"elements_count": len(elements),
		},
	})
}

// 设备控制操作

// Reboot 重启设备
func (ac *ActionController) Reboot(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	ac.logger.Info("重启设备", zap.String("device", deviceSerial))

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	if err := deviceControlManager.RebootDevice(deviceSerial); err != nil {
		ac.logger.Error("重启设备失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "重启设备失败",
			"code":    "REBOOT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "设备重启命令已发送",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "reboot",
			"status":        "processing",
		},
	})
}

// VolumeSet 设置音量
func (ac *ActionController) VolumeSet(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req VolumeSetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	if req.StreamType == "" {
		req.StreamType = "music" // 默认音乐流
	}

	ac.logger.Info("设置音量",
		zap.String("device", deviceSerial),
		zap.Int("volume", req.Volume),
		zap.String("stream_type", req.StreamType),
	)

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	if err := deviceControlManager.SetVolume(deviceSerial, req.Volume, req.StreamType); err != nil {
		ac.logger.Error("设置音量失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "设置音量失败",
			"code":    "VOLUME_SET_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "音量设置成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "volume_set",
			"volume":        req.Volume,
			"stream_type":   req.StreamType,
		},
	})
}

// WiFiToggle 切换WiFi
func (ac *ActionController) WiFiToggle(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req WiFiToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("切换WiFi",
		zap.String("device", deviceSerial),
		zap.Bool("enabled", req.Enabled),
	)

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	if err := deviceControlManager.ToggleWiFi(deviceSerial, req.Enabled); err != nil {
		ac.logger.Error("WiFi切换失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "WiFi切换失败",
			"code":    "WIFI_TOGGLE_FAILED",
			"message": err.Error(),
		})
		return
	}

	status := "disabled"
	if req.Enabled {
		status = "enabled"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "WiFi状态切换成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "wifi_toggle",
			"enabled":       req.Enabled,
			"status":        status,
		},
	})
}

// 应用管理操作

// StartApp 启动应用
func (ac *ActionController) StartApp(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	var req AppOperationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("启动应用",
		zap.String("device", deviceSerial),
		zap.String("package", req.PackageName),
		zap.String("activity", req.ActivityName),
	)

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	if err := deviceControlManager.StartApp(deviceSerial, req.PackageName, req.ActivityName); err != nil {
		ac.logger.Error("启动应用失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "启动应用失败",
			"code":    "APP_START_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "启动应用成功",
		"data": gin.H{
			"device_serial":  deviceSerial,
			"action":         "app_start",
			"package_name":   req.PackageName,
			"activity_name":  req.ActivityName,
		},
	})
}

// 系统信息获取操作

// GetDeviceInfo 获取设备信息
func (ac *ActionController) GetDeviceInfo(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	ac.logger.Info("获取设备信息", zap.String("device", deviceSerial))

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	info, err := deviceControlManager.GetDeviceInfo(deviceSerial)
	if err != nil {
		ac.logger.Error("获取设备信息失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取设备信息失败",
			"code":    "DEVICE_INFO_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备信息成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "device_info",
			"info":          info,
		},
	})
}

// GetBatteryInfo 获取电池信息
func (ac *ActionController) GetBatteryInfo(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	ac.logger.Info("获取电池信息", zap.String("device", deviceSerial))

	_, _, deviceControlManager := ac.serviceManager.GetSubManagers()

	info, err := deviceControlManager.GetBatteryInfo(deviceSerial)
	if err != nil {
		ac.logger.Error("获取电池信息失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取电池信息失败",
			"code":    "BATTERY_INFO_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取电池信息成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"action":        "battery_info",
			"info":          info,
		},
	})
}

// 批量操作（这里只展示几个关键的批量操作实现）

// BatchClick 批量点击
func (ac *ActionController) BatchClick(c *gin.Context) {
	var req struct {
		DeviceSerials []string `json:"device_serials" binding:"required"`
		X             int      `json:"x" binding:"required"`
		Y             int      `json:"y" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数格式错误",
			"code":    "INVALID_REQUEST",
			"message": err.Error(),
		})
		return
	}

	ac.logger.Info("执行批量点击操作",
		zap.Strings("devices", req.DeviceSerials),
		zap.Int("x", req.X),
		zap.Int("y", req.Y),
	)

	_, uiautomatorManager, _ := ac.serviceManager.GetSubManagers()

	results := make(map[string]interface{})
	for _, deviceSerial := range req.DeviceSerials {
		if err := uiautomatorManager.ClickDevice(deviceSerial, req.X, req.Y); err != nil {
			results[deviceSerial] = gin.H{
				"success": false,
				"error":   err.Error(),
			}
		} else {
			results[deviceSerial] = gin.H{
				"success": true,
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "批量点击操作完成",
		"data": gin.H{
			"action":       "batch_click",
			"x":            req.X,
			"y":            req.Y,
			"device_count": len(req.DeviceSerials),
			"results":      results,
		},
	})
}

// 添加其他批量操作的占位符实现...
func (ac *ActionController) BatchInput(c *gin.Context)      { /* 实现批量输入 */ }
func (ac *ActionController) BatchKeyPress(c *gin.Context)   { /* 实现批量按键 */ }
func (ac *ActionController) BatchScreenshot(c *gin.Context) { /* 实现批量截图 */ }
func (ac *ActionController) BatchStartApp(c *gin.Context)   { /* 实现批量启动应用 */ }
func (ac *ActionController) BatchStopApp(c *gin.Context)    { /* 实现批量停止应用 */ }

// 添加其他设备控制操作的占位符实现...
func (ac *ActionController) Shutdown(c *gin.Context)       { /* 实现关机 */ }
func (ac *ActionController) ScreenOn(c *gin.Context)       { /* 实现屏幕开启 */ }
func (ac *ActionController) ScreenOff(c *gin.Context)      { /* 实现屏幕关闭 */ }
func (ac *ActionController) VolumeUp(c *gin.Context)       { /* 实现音量增加 */ }
func (ac *ActionController) VolumeDown(c *gin.Context)     { /* 实现音量减少 */ }
func (ac *ActionController) DataToggle(c *gin.Context)     { /* 实现数据切换 */ }
func (ac *ActionController) InstallApp(c *gin.Context)     { /* 实现应用安装 */ }
func (ac *ActionController) StopApp(c *gin.Context)        { /* 实现应用停止 */ }
func (ac *ActionController) GetStorageInfo(c *gin.Context) { /* 实现存储信息获取 */ }
func (ac *ActionController) GetMemoryInfo(c *gin.Context)  { /* 实现内存信息获取 */ }
func (ac *ActionController) GetCPUInfo(c *gin.Context)     { /* 实现CPU信息获取 */ }