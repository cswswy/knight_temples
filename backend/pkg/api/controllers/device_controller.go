package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/knight_temples/backend/pkg/services"
)

// DeviceController 设备管理控制器
type DeviceController struct {
	serviceManager *services.Manager
	logger        *zap.Logger
}

// NewDeviceController 创建设备控制器
func NewDeviceController(serviceManager *services.Manager, logger *zap.Logger) *DeviceController {
	return &DeviceController{
		serviceManager: serviceManager,
		logger:        logger,
	}
}

// RegisterRoutes 注册路由
func (dc *DeviceController) RegisterRoutes(r *gin.RouterGroup) {
	devices := r.Group("/devices")
	{
		// 设备管理
		devices.POST("/:serial/connect", dc.ConnectDevice)
		devices.DELETE("/:serial/disconnect", dc.DisconnectDevice)
		devices.GET("/", dc.GetAllDevices)
		devices.GET("/:serial", dc.GetDevice)
		devices.GET("/:serial/status", dc.GetDeviceStatus)

		// 服务管理
		devices.POST("/:serial/services/:type/start", dc.StartService)
		devices.POST("/:serial/services/:type/stop", dc.StopService)
		devices.POST("/:serial/services/:type/restart", dc.RestartService)
		devices.GET("/:serial/services", dc.GetDeviceServices)
		devices.GET("/:serial/services/:type/stats", dc.GetServiceStats)

		// 统计信息
		devices.GET("/stats", dc.GetStats)
		devices.GET("/:serial/stats", dc.GetDeviceStats)
	}
}

// 设备管理API

// ConnectDevice 连接设备
func (dc *DeviceController) ConnectDevice(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	dc.logger.Info("接收设备连接请求", zap.String("device", deviceSerial))

	if err := dc.serviceManager.ConnectDevice(deviceSerial); err != nil {
		dc.logger.Error("设备连接失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "设备连接失败",
			"code":    "DEVICE_CONNECT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "设备连接成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"connected_at":  "now",
		},
	})
}

// DisconnectDevice 断开设备
func (dc *DeviceController) DisconnectDevice(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	dc.logger.Info("接收设备断开请求", zap.String("device", deviceSerial))

	if err := dc.serviceManager.DisconnectDevice(deviceSerial); err != nil {
		dc.logger.Error("设备断开失败",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "设备断开失败",
			"code":    "DEVICE_DISCONNECT_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "设备断开成功",
		"data": gin.H{
			"device_serial": deviceSerial,
		},
	})
}

// GetAllDevices 获取所有设备
func (dc *DeviceController) GetAllDevices(c *gin.Context) {
	devices := dc.serviceManager.GetAllDevices()

	deviceList := make([]gin.H, 0, len(devices))
	for serial, device := range devices {
		deviceList = append(deviceList, gin.H{
			"device_serial":          serial,
			"connected_at":           device.ConnectedAt,
			"last_activity":          device.LastActivity,
			"scrcpy_running":         device.ScrcpyRunning,
			"uiautomator_running":    device.UIAutomatorRunning,
			"device_control_running": device.DeviceControlRunning,
			"error_count":            device.ErrorCount,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备列表成功",
		"data": gin.H{
			"devices": deviceList,
			"total":   len(deviceList),
		},
	})
}

// GetDevice 获取单个设备信息
func (dc *DeviceController) GetDevice(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	device, exists := dc.serviceManager.GetDeviceServices(deviceSerial)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "设备不存在",
			"code":    "DEVICE_NOT_FOUND",
			"message": "Device not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备信息成功",
		"data": gin.H{
			"device_serial":          deviceSerial,
			"connected_at":           device.ConnectedAt,
			"last_activity":          device.LastActivity,
			"scrcpy_running":         device.ScrcpyRunning,
			"uiautomator_running":    device.UIAutomatorRunning,
			"device_control_running": device.DeviceControlRunning,
			"error_count":            device.ErrorCount,
		},
	})
}

// GetDeviceStatus 获取设备状态
func (dc *DeviceController) GetDeviceStatus(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	device, exists := dc.serviceManager.GetDeviceServices(deviceSerial)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "设备不存在",
			"code":    "DEVICE_NOT_FOUND",
			"message": "Device not found",
		})
		return
	}

	// 获取子管理器状态
	scrcpyManager, uiautomatorManager, deviceControlManager := dc.serviceManager.GetSubManagers()

	status := gin.H{
		"device_serial": deviceSerial,
		"online":        true,
		"last_activity": device.LastActivity,
		"services": gin.H{
			"scrcpy": gin.H{
				"running": device.ScrcpyRunning,
				"stats":   nil,
			},
			"uiautomator": gin.H{
				"running": device.UIAutomatorRunning,
				"stats":   nil,
			},
			"device_control": gin.H{
				"running": device.DeviceControlRunning,
				"stats":   nil,
			},
		},
	}

	// 获取各服务详细统计
	if device.ScrcpyRunning {
		if stats, err := scrcpyManager.GetServiceStats(deviceSerial); err == nil {
			status["services"].(gin.H)["scrcpy"].(gin.H)["stats"] = stats
		}
	}

	if device.UIAutomatorRunning {
		if stats, err := uiautomatorManager.GetServiceStats(deviceSerial); err == nil {
			status["services"].(gin.H)["uiautomator"].(gin.H)["stats"] = stats
		}
	}

	if device.DeviceControlRunning {
		if stats, err := deviceControlManager.GetServiceStats(deviceSerial); err == nil {
			status["services"].(gin.H)["device_control"].(gin.H)["stats"] = stats
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备状态成功",
		"data":    status,
	})
}

// 服务管理API

// StartService 启动服务
func (dc *DeviceController) StartService(c *gin.Context) {
	deviceSerial := c.Param("serial")
	serviceTypeStr := c.Param("type")

	if deviceSerial == "" || serviceTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号和服务类型不能为空",
			"code":    "INVALID_PARAMETERS",
			"message": "Device serial and service type cannot be empty",
		})
		return
	}

	serviceType := services.ServiceType(serviceTypeStr)
	
	// 验证服务类型
	validTypes := []services.ServiceType{
		services.ServiceTypeScrcpy,
		services.ServiceTypeUIAutomator,
		services.ServiceTypeDeviceControl,
	}
	
	valid := false
	for _, validType := range validTypes {
		if serviceType == validType {
			valid = true
			break
		}
	}
	
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "不支持的服务类型",
			"code":    "INVALID_SERVICE_TYPE",
			"message": "Unsupported service type",
		})
		return
	}

	dc.logger.Info("接收启动服务请求",
		zap.String("device", deviceSerial),
		zap.String("service", serviceTypeStr),
	)

	if err := dc.serviceManager.StartService(deviceSerial, serviceType, nil); err != nil {
		dc.logger.Error("启动服务失败",
			zap.String("device", deviceSerial),
			zap.String("service", serviceTypeStr),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "启动服务失败",
			"code":    "SERVICE_START_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "启动服务成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"service_type":  serviceTypeStr,
			"status":        "starting",
		},
	})
}

// StopService 停止服务
func (dc *DeviceController) StopService(c *gin.Context) {
	deviceSerial := c.Param("serial")
	serviceTypeStr := c.Param("type")

	if deviceSerial == "" || serviceTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号和服务类型不能为空",
			"code":    "INVALID_PARAMETERS",
			"message": "Device serial and service type cannot be empty",
		})
		return
	}

	serviceType := services.ServiceType(serviceTypeStr)

	dc.logger.Info("接收停止服务请求",
		zap.String("device", deviceSerial),
		zap.String("service", serviceTypeStr),
	)

	if err := dc.serviceManager.StopService(deviceSerial, serviceType); err != nil {
		dc.logger.Error("停止服务失败",
			zap.String("device", deviceSerial),
			zap.String("service", serviceTypeStr),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "停止服务失败",
			"code":    "SERVICE_STOP_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "停止服务成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"service_type":  serviceTypeStr,
			"status":        "stopped",
		},
	})
}

// RestartService 重启服务
func (dc *DeviceController) RestartService(c *gin.Context) {
	deviceSerial := c.Param("serial")
	serviceTypeStr := c.Param("type")

	if deviceSerial == "" || serviceTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号和服务类型不能为空",
			"code":    "INVALID_PARAMETERS",
			"message": "Device serial and service type cannot be empty",
		})
		return
	}

	serviceType := services.ServiceType(serviceTypeStr)

	dc.logger.Info("接收重启服务请求",
		zap.String("device", deviceSerial),
		zap.String("service", serviceTypeStr),
	)

	// 先停止服务
	if err := dc.serviceManager.StopService(deviceSerial, serviceType); err != nil {
		dc.logger.Warn("停止服务时出现错误，继续尝试启动",
			zap.String("device", deviceSerial),
			zap.String("service", serviceTypeStr),
			zap.Error(err),
		)
	}

	// 再启动服务
	if err := dc.serviceManager.StartService(deviceSerial, serviceType, nil); err != nil {
		dc.logger.Error("重启服务失败",
			zap.String("device", deviceSerial),
			zap.String("service", serviceTypeStr),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "重启服务失败",
			"code":    "SERVICE_RESTART_FAILED",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "重启服务成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"service_type":  serviceTypeStr,
			"status":        "restarted",
		},
	})
}

// GetDeviceServices 获取设备所有服务状态
func (dc *DeviceController) GetDeviceServices(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	device, exists := dc.serviceManager.GetDeviceServices(deviceSerial)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "设备不存在",
			"code":    "DEVICE_NOT_FOUND",
			"message": "Device not found",
		})
		return
	}

	services := gin.H{
		"scrcpy": gin.H{
			"running":    device.ScrcpyRunning,
			"type":       "scrcpy",
			"name":       "Scrcpy视频流",
			"description": "提供设备屏幕镜像和视频流",
		},
		"uiautomator": gin.H{
			"running":    device.UIAutomatorRunning,
			"type":       "uiautomator",
			"name":       "UI自动化",
			"description": "提供UI元素检测和自动化操作",
		},
		"device_control": gin.H{
			"running":    device.DeviceControlRunning,
			"type":       "device_control",
			"name":       "设备控制",
			"description": "提供设备系统级控制功能",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备服务成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"services":      services,
		},
	})
}

// GetServiceStats 获取服务统计
func (dc *DeviceController) GetServiceStats(c *gin.Context) {
	deviceSerial := c.Param("serial")
	serviceTypeStr := c.Param("type")

	if deviceSerial == "" || serviceTypeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号和服务类型不能为空",
			"code":    "INVALID_PARAMETERS",
			"message": "Device serial and service type cannot be empty",
		})
		return
	}

	scrcpyManager, uiautomatorManager, deviceControlManager := dc.serviceManager.GetSubManagers()

	var stats interface{}
	var err error

	switch serviceTypeStr {
	case "scrcpy":
		stats, err = scrcpyManager.GetServiceStats(deviceSerial)
	case "uiautomator":
		stats, err = uiautomatorManager.GetServiceStats(deviceSerial)
	case "device_control":
		stats, err = deviceControlManager.GetServiceStats(deviceSerial)
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "不支持的服务类型",
			"code":    "INVALID_SERVICE_TYPE",
			"message": "Unsupported service type",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "获取服务统计失败",
			"code":    "SERVICE_STATS_NOT_FOUND",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取服务统计成功",
		"data": gin.H{
			"device_serial": deviceSerial,
			"service_type":  serviceTypeStr,
			"stats":         stats,
		},
	})
}

// 统计API

// GetStats 获取全局统计
func (dc *DeviceController) GetStats(c *gin.Context) {
	stats := dc.serviceManager.GetServiceStats()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取统计信息成功",
		"data":    stats,
	})
}

// GetDeviceStats 获取设备统计
func (dc *DeviceController) GetDeviceStats(c *gin.Context) {
	deviceSerial := c.Param("serial")
	if deviceSerial == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "设备序列号不能为空",
			"code":    "INVALID_DEVICE_SERIAL",
			"message": "Device serial cannot be empty",
		})
		return
	}

	device, exists := dc.serviceManager.GetDeviceServices(deviceSerial)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "设备不存在",
			"code":    "DEVICE_NOT_FOUND",
			"message": "Device not found",
		})
		return
	}

	// 获取子管理器统计
	scrcpyManager, uiautomatorManager, deviceControlManager := dc.serviceManager.GetSubManagers()
	
	deviceStats := gin.H{
		"device_serial":          deviceSerial,
		"connected_at":           device.ConnectedAt,
		"last_activity":          device.LastActivity,
		"error_count":            device.ErrorCount,
		"services_running_count": 0,
		"services": gin.H{},
	}

	runningCount := 0
	if device.ScrcpyRunning {
		runningCount++
		if stats, err := scrcpyManager.GetServiceStats(deviceSerial); err == nil {
			deviceStats["services"].(gin.H)["scrcpy"] = stats
		}
	}

	if device.UIAutomatorRunning {
		runningCount++
		if stats, err := uiautomatorManager.GetServiceStats(deviceSerial); err == nil {
			deviceStats["services"].(gin.H)["uiautomator"] = stats
		}
	}

	if device.DeviceControlRunning {
		runningCount++
		if stats, err := deviceControlManager.GetServiceStats(deviceSerial); err == nil {
			deviceStats["services"].(gin.H)["device_control"] = stats
		}
	}

	deviceStats["services_running_count"] = runningCount

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "获取设备统计成功",
		"data":    deviceStats,
	})
}