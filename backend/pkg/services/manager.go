package services

import (
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/knight_temples/backend/pkg/services/devicecontrol"
	"github.com/knight_temples/backend/pkg/services/scrcpy"
	"github.com/knight_temples/backend/pkg/services/uiautomator"
)

// Manager 统一服务管理器
type Manager struct {
	mutex  sync.RWMutex
	logger *zap.Logger
	
	// 子服务管理器
	scrcpyManager     *scrcpy.Manager
	uiautomatorManager *uiautomator.Manager
	deviceControlManager *devicecontrol.Manager
	
	// 全局配置
	config Config
	
	// 服务状态跟踪
	activeDevices map[string]*DeviceServices
	
	// 事件回调
	onDeviceConnected    func(deviceSerial string)
	onDeviceDisconnected func(deviceSerial string)
	onServiceStarted     func(deviceSerial string, serviceType ServiceType)
	onServiceStopped     func(deviceSerial string, serviceType ServiceType, err error)
}

// Config 统一服务配置
type Config struct {
	// 默认配置
	DefaultScrcpyConfig     scrcpy.Config     `json:"default_scrcpy_config"`
	DefaultUIAutomatorConfig uiautomator.Config `json:"default_uiautomator_config"`
	DefaultDeviceControlConfig devicecontrol.Config `json:"default_device_control_config"`
	
	// 全局设置
	AutoStartServices    []ServiceType `json:"auto_start_services"`    // 自动启动的服务类型
	MaxDevices          int           `json:"max_devices"`            // 最大设备数量
	ServiceTimeout      time.Duration `json:"service_timeout"`        // 服务启动超时
	HealthCheckInterval time.Duration `json:"health_check_interval"`  // 健康检查间隔
	
	// 资源限制
	MaxMemoryUsage      int64 `json:"max_memory_usage"`       // 最大内存使用(MB)
	MaxCPUUsage         int   `json:"max_cpu_usage"`          // 最大CPU使用百分比
	MaxBandwidthUsage   int64 `json:"max_bandwidth_usage"`    // 最大带宽使用(KB/s)
}

// ServiceType 服务类型
type ServiceType string

const (
	ServiceTypeScrcpy        ServiceType = "scrcpy"
	ServiceTypeUIAutomator   ServiceType = "uiautomator"
	ServiceTypeDeviceControl ServiceType = "device_control"
)

// DeviceServices 设备服务状态
type DeviceServices struct {
	DeviceSerial    string    `json:"device_serial"`
	ConnectedAt     time.Time `json:"connected_at"`
	ScrcpyRunning   bool      `json:"scrcpy_running"`
	UIAutomatorRunning bool   `json:"uiautomator_running"`
	DeviceControlRunning bool `json:"device_control_running"`
	LastActivity    time.Time `json:"last_activity"`
	ErrorCount      int64     `json:"error_count"`
}

// ServiceStats 统一服务统计
type ServiceStats struct {
	TotalDevices     int                           `json:"total_devices"`
	ActiveDevices    int                           `json:"active_devices"`
	TotalServices    int                           `json:"total_services"`
	RunningServices  int                           `json:"running_services"`
	ScrcpyStats      map[string]scrcpy.StreamStats `json:"scrcpy_stats"`
	UIAutomatorStats map[string]uiautomator.ServiceStats `json:"uiautomator_stats"`
	DeviceControlStats map[string]devicecontrol.ControlStats `json:"device_control_stats"`
	SystemResource   SystemResource                `json:"system_resource"`
	Uptime          time.Duration                 `json:"uptime"`
}

// SystemResource 系统资源使用
type SystemResource struct {
	MemoryUsageMB    int64   `json:"memory_usage_mb"`
	CPUUsagePercent  float64 `json:"cpu_usage_percent"`
	BandwidthKBps    int64   `json:"bandwidth_kbps"`
	NetworkConnections int   `json:"network_connections"`
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		DefaultScrcpyConfig:        scrcpy.DefaultConfig(),
		DefaultUIAutomatorConfig:   uiautomator.DefaultConfig(),
		DefaultDeviceControlConfig: devicecontrol.DefaultConfig(),
		AutoStartServices:          []ServiceType{ServiceTypeDeviceControl},
		MaxDevices:                 50,
		ServiceTimeout:            30 * time.Second,
		HealthCheckInterval:       10 * time.Second,
		MaxMemoryUsage:            4096, // 4GB
		MaxCPUUsage:               80,   // 80%
		MaxBandwidthUsage:         10240, // 10MB/s
	}
}

// NewManager 创建统一服务管理器
func NewManager(logger *zap.Logger) *Manager {
	manager := &Manager{
		logger:               logger,
		config:               DefaultConfig(),
		activeDevices:        make(map[string]*DeviceServices),
		scrcpyManager:        scrcpy.NewManager(logger),
		uiautomatorManager:   uiautomator.NewManager(logger),
		deviceControlManager: devicecontrol.NewManager(logger),
	}
	
	// 设置子管理器回调
	manager.setupCallbacks()
	
	return manager
}

// setupCallbacks 设置子管理器回调
func (m *Manager) setupCallbacks() {
	// Scrcpy服务回调
	m.scrcpyManager.SetServiceStartedCallback(func(deviceSerial string) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeScrcpy, true)
	})
	
	m.scrcpyManager.SetServiceStoppedCallback(func(deviceSerial string, err error) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeScrcpy, false)
		if m.onServiceStopped != nil {
			m.onServiceStopped(deviceSerial, ServiceTypeScrcpy, err)
		}
	})
	
	// UIAutomator服务回调
	m.uiautomatorManager.SetServiceStartedCallback(func(deviceSerial string) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeUIAutomator, true)
	})
	
	m.uiautomatorManager.SetServiceStoppedCallback(func(deviceSerial string, err error) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeUIAutomator, false)
		if m.onServiceStopped != nil {
			m.onServiceStopped(deviceSerial, ServiceTypeUIAutomator, err)
		}
	})
	
	// 设备控制服务回调
	m.deviceControlManager.SetServiceStartedCallback(func(deviceSerial string) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeDeviceControl, true)
	})
	
	m.deviceControlManager.SetServiceStoppedCallback(func(deviceSerial string, err error) {
		m.onServiceStateChanged(deviceSerial, ServiceTypeDeviceControl, false)
		if m.onServiceStopped != nil {
			m.onServiceStopped(deviceSerial, ServiceTypeDeviceControl, err)
		}
	})
}

// onServiceStateChanged 服务状态变化处理
func (m *Manager) onServiceStateChanged(deviceSerial string, serviceType ServiceType, running bool) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	device, exists := m.activeDevices[deviceSerial]
	if !exists {
		return
	}
	
	// 更新服务状态
	switch serviceType {
	case ServiceTypeScrcpy:
		device.ScrcpyRunning = running
	case ServiceTypeUIAutomator:
		device.UIAutomatorRunning = running
	case ServiceTypeDeviceControl:
		device.DeviceControlRunning = running
	}
	
	device.LastActivity = time.Now()
	
	// 调用回调
	if running && m.onServiceStarted != nil {
		m.onServiceStarted(deviceSerial, serviceType)
	}
}

// ConnectDevice 连接设备
func (m *Manager) ConnectDevice(deviceSerial string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 检查设备数量限制
	if len(m.activeDevices) >= m.config.MaxDevices {
		return fmt.Errorf("已达到最大设备连接数量限制: %d", m.config.MaxDevices)
	}
	
	// 检查设备是否已连接
	if _, exists := m.activeDevices[deviceSerial]; exists {
		return fmt.Errorf("设备 %s 已连接", deviceSerial)
	}
	
	// 创建设备状态记录
	device := &DeviceServices{
		DeviceSerial:         deviceSerial,
		ConnectedAt:          time.Now(),
		ScrcpyRunning:        false,
		UIAutomatorRunning:   false,
		DeviceControlRunning: false,
		LastActivity:         time.Now(),
		ErrorCount:          0,
	}
	
	m.activeDevices[deviceSerial] = device
	
	m.logger.Info("设备已连接", zap.String("device", deviceSerial))
	
	// 自动启动配置的服务
	go m.autoStartServices(deviceSerial)
	
	// 调用连接回调
	if m.onDeviceConnected != nil {
		m.onDeviceConnected(deviceSerial)
	}
	
	return nil
}

// DisconnectDevice 断开设备
func (m *Manager) DisconnectDevice(deviceSerial string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	device, exists := m.activeDevices[deviceSerial]
	if !exists {
		return fmt.Errorf("设备 %s 未连接", deviceSerial)
	}
	
	// 停止所有服务
	if device.ScrcpyRunning {
		m.scrcpyManager.StopService(deviceSerial)
	}
	if device.UIAutomatorRunning {
		m.uiautomatorManager.StopService(deviceSerial)
	}
	if device.DeviceControlRunning {
		m.deviceControlManager.StopService(deviceSerial)
	}
	
	// 移除设备记录
	delete(m.activeDevices, deviceSerial)
	
	m.logger.Info("设备已断开", zap.String("device", deviceSerial))
	
	// 调用断开回调
	if m.onDeviceDisconnected != nil {
		m.onDeviceDisconnected(deviceSerial)
	}
	
	return nil
}

// autoStartServices 自动启动配置的服务
func (m *Manager) autoStartServices(deviceSerial string) {
	for _, serviceType := range m.config.AutoStartServices {
		if err := m.StartService(deviceSerial, serviceType, nil); err != nil {
			m.logger.Error("自动启动服务失败",
				zap.String("device", deviceSerial),
				zap.String("service", string(serviceType)),
				zap.Error(err),
			)
		}
	}
}

// StartService 启动服务
func (m *Manager) StartService(deviceSerial string, serviceType ServiceType, config interface{}) error {
	m.mutex.RLock()
	device, exists := m.activeDevices[deviceSerial]
	m.mutex.RUnlock()
	
	if !exists {
		return fmt.Errorf("设备 %s 未连接", deviceSerial)
	}
	
	// 检查服务是否已运行
	switch serviceType {
	case ServiceTypeScrcpy:
		if device.ScrcpyRunning {
			return fmt.Errorf("设备 %s 的Scrcpy服务已在运行", deviceSerial)
		}
		scrcpyConfig, ok := config.(*scrcpy.Config)
		if !ok {
			scrcpyConfig = &m.config.DefaultScrcpyConfig
		}
		return m.scrcpyManager.StartService(deviceSerial, scrcpyConfig)
		
	case ServiceTypeUIAutomator:
		if device.UIAutomatorRunning {
			return fmt.Errorf("设备 %s 的UIAutomator服务已在运行", deviceSerial)
		}
		uiautomatorConfig, ok := config.(*uiautomator.Config)
		if !ok {
			uiautomatorConfig = &m.config.DefaultUIAutomatorConfig
		}
		return m.uiautomatorManager.StartService(deviceSerial, uiautomatorConfig)
		
	case ServiceTypeDeviceControl:
		if device.DeviceControlRunning {
			return fmt.Errorf("设备 %s 的设备控制服务已在运行", deviceSerial)
		}
		deviceControlConfig, ok := config.(*devicecontrol.Config)
		if !ok {
			deviceControlConfig = &m.config.DefaultDeviceControlConfig
		}
		return m.deviceControlManager.StartService(deviceSerial, deviceControlConfig)
		
	default:
		return fmt.Errorf("不支持的服务类型: %s", serviceType)
	}
}

// StopService 停止服务
func (m *Manager) StopService(deviceSerial string, serviceType ServiceType) error {
	m.mutex.RLock()
	device, exists := m.activeDevices[deviceSerial]
	m.mutex.RUnlock()
	
	if !exists {
		return fmt.Errorf("设备 %s 未连接", deviceSerial)
	}
	
	switch serviceType {
	case ServiceTypeScrcpy:
		if !device.ScrcpyRunning {
			return fmt.Errorf("设备 %s 的Scrcpy服务未运行", deviceSerial)
		}
		return m.scrcpyManager.StopService(deviceSerial)
		
	case ServiceTypeUIAutomator:
		if !device.UIAutomatorRunning {
			return fmt.Errorf("设备 %s 的UIAutomator服务未运行", deviceSerial)
		}
		return m.uiautomatorManager.StopService(deviceSerial)
		
	case ServiceTypeDeviceControl:
		if !device.DeviceControlRunning {
			return fmt.Errorf("设备 %s 的设备控制服务未运行", deviceSerial)
		}
		return m.deviceControlManager.StopService(deviceSerial)
		
	default:
		return fmt.Errorf("不支持的服务类型: %s", serviceType)
	}
}

// GetDeviceServices 获取设备服务状态
func (m *Manager) GetDeviceServices(deviceSerial string) (*DeviceServices, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	device, exists := m.activeDevices[deviceSerial]
	if !exists {
		return nil, false
	}
	
	// 创建副本避免并发修改
	deviceCopy := *device
	return &deviceCopy, true
}

// GetAllDevices 获取所有连接的设备
func (m *Manager) GetAllDevices() map[string]*DeviceServices {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	devices := make(map[string]*DeviceServices)
	for serial, device := range m.activeDevices {
		deviceCopy := *device
		devices[serial] = &deviceCopy
	}
	
	return devices
}

// GetServiceStats 获取统一服务统计
func (m *Manager) GetServiceStats() ServiceStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	stats := ServiceStats{
		TotalDevices:       len(m.activeDevices),
		ScrcpyStats:        m.scrcpyManager.GetAllStats(),
		UIAutomatorStats:   m.uiautomatorManager.GetAllStats(),
		DeviceControlStats: m.deviceControlManager.GetAllStats(),
		SystemResource:     m.getSystemResource(),
	}
	
	// 计算活跃设备和运行服务数量
	activeDevices := 0
	runningServices := 0
	
	for _, device := range m.activeDevices {
		if time.Since(device.LastActivity) < 5*time.Minute {
			activeDevices++
		}
		
		if device.ScrcpyRunning {
			runningServices++
		}
		if device.UIAutomatorRunning {
			runningServices++
		}
		if device.DeviceControlRunning {
			runningServices++
		}
	}
	
	stats.ActiveDevices = activeDevices
	stats.TotalServices = len(m.activeDevices) * 3 // 每个设备最多3个服务
	stats.RunningServices = runningServices
	
	return stats
}

// getSystemResource 获取系统资源使用情况
func (m *Manager) getSystemResource() SystemResource {
	// 这里应该实现实际的系统资源监控
	// 为简化演示，返回模拟数据
	return SystemResource{
		MemoryUsageMB:      1024,
		CPUUsagePercent:    35.5,
		BandwidthKBps:      2048,
		NetworkConnections: len(m.activeDevices),
	}
}

// GetSubManagers 获取子管理器
func (m *Manager) GetSubManagers() (
	*scrcpy.Manager, 
	*uiautomator.Manager, 
	*devicecontrol.Manager,
) {
	return m.scrcpyManager, m.uiautomatorManager, m.deviceControlManager
}

// SetConfig 设置配置
func (m *Manager) SetConfig(config Config) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	m.config = config
	
	// 更新子管理器配置
	m.scrcpyManager.SetDefaultConfig(config.DefaultScrcpyConfig)
	m.uiautomatorManager.SetDefaultConfig(config.DefaultUIAutomatorConfig)
	m.deviceControlManager.SetDefaultConfig(config.DefaultDeviceControlConfig)
	
	m.logger.Info("统一服务管理器配置已更新")
}

// GetConfig 获取配置
func (m *Manager) GetConfig() Config {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	return m.config
}

// 事件回调设置

// SetDeviceConnectedCallback 设置设备连接回调
func (m *Manager) SetDeviceConnectedCallback(callback func(string)) {
	m.onDeviceConnected = callback
}

// SetDeviceDisconnectedCallback 设置设备断开回调
func (m *Manager) SetDeviceDisconnectedCallback(callback func(string)) {
	m.onDeviceDisconnected = callback
}

// SetServiceStartedCallback 设置服务启动回调
func (m *Manager) SetServiceStartedCallback(callback func(string, ServiceType)) {
	m.onServiceStarted = callback
}

// SetServiceStoppedCallback 设置服务停止回调
func (m *Manager) SetServiceStoppedCallback(callback func(string, ServiceType, error)) {
	m.onServiceStopped = callback
}

// Cleanup 清理所有资源
func (m *Manager) Cleanup() error {
	m.logger.Info("正在清理统一服务管理器...")
	
	// 清理所有子管理器
	if err := m.scrcpyManager.Cleanup(); err != nil {
		m.logger.Error("清理Scrcpy管理器失败", zap.Error(err))
	}
	
	if err := m.uiautomatorManager.Cleanup(); err != nil {
		m.logger.Error("清理UIAutomator管理器失败", zap.Error(err))
	}
	
	if err := m.deviceControlManager.Cleanup(); err != nil {
		m.logger.Error("清理设备控制管理器失败", zap.Error(err))
	}
	
	// 清理设备记录
	m.mutex.Lock()
	m.activeDevices = make(map[string]*DeviceServices)
	m.mutex.Unlock()
	
	m.logger.Info("统一服务管理器清理完成")
	return nil
}