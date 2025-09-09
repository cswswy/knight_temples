package scrcpy

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Manager Scrcpy服务管理器
type Manager struct {
	services map[string]*Service // deviceSerial -> Service
	mutex    sync.RWMutex
	logger   *zap.Logger
	
	// 全局配置
	defaultConfig Config
	
	// 事件回调
	onServiceStarted func(deviceSerial string)
	onServiceStopped func(deviceSerial string, error error)
	onFrameReceived  func(deviceSerial string, frame []byte)
	onStatsUpdated   func(deviceSerial string, stats StreamStats)
}

// NewManager 创建Scrcpy服务管理器
func NewManager(logger *zap.Logger) *Manager {
	return &Manager{
		services:      make(map[string]*Service),
		logger:        logger,
		defaultConfig: DefaultConfig(),
	}
}

// SetDefaultConfig 设置默认配置
func (m *Manager) SetDefaultConfig(config Config) {
	m.defaultConfig = config
}

// GetDefaultConfig 获取默认配置
func (m *Manager) GetDefaultConfig() Config {
	return m.defaultConfig
}

// StartService 启动指定设备的Scrcpy服务
func (m *Manager) StartService(deviceSerial string, config *Config) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 检查服务是否已存在
	if service, exists := m.services[deviceSerial]; exists {
		if service.IsRunning() {
			return fmt.Errorf("设备 %s 的Scrcpy服务已在运行", deviceSerial)
		}
		// 如果服务存在但未运行，先清理
		delete(m.services, deviceSerial)
	}
	
	// 使用提供的配置或默认配置
	serviceConfig := m.defaultConfig
	if config != nil {
		serviceConfig = *config
	}
	
	// 创建新服务
	service := NewService(deviceSerial, serviceConfig, m.logger)
	
	// 设置回调函数
	service.SetFrameCallback(func(frame []byte) {
		if m.onFrameReceived != nil {
			m.onFrameReceived(deviceSerial, frame)
		}
	})
	
	service.SetStatsCallback(func(stats StreamStats) {
		if m.onStatsUpdated != nil {
			m.onStatsUpdated(deviceSerial, stats)
		}
	})
	
	service.SetErrorCallback(func(err error) {
		m.logger.Error("Scrcpy服务错误",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
	})
	
	service.SetStoppedCallback(func() {
		if m.onServiceStopped != nil {
			m.onServiceStopped(deviceSerial, nil)
		}
	})
	
	// 启动服务
	if err := service.Start(); err != nil {
		return fmt.Errorf("启动设备 %s 的Scrcpy服务失败: %w", deviceSerial, err)
	}
	
	// 保存服务实例
	m.services[deviceSerial] = service
	
	m.logger.Info("Scrcpy服务启动成功", zap.String("device", deviceSerial))
	
	// 调用启动回调
	if m.onServiceStarted != nil {
		m.onServiceStarted(deviceSerial)
	}
	
	return nil
}

// StopService 停止指定设备的Scrcpy服务
func (m *Manager) StopService(deviceSerial string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return fmt.Errorf("设备 %s 的Scrcpy服务不存在", deviceSerial)
	}
	
	if err := service.Stop(); err != nil {
		return fmt.Errorf("停止设备 %s 的Scrcpy服务失败: %w", deviceSerial, err)
	}
	
	// 移除服务实例
	delete(m.services, deviceSerial)
	
	m.logger.Info("Scrcpy服务停止成功", zap.String("device", deviceSerial))
	
	return nil
}

// StopAllServices 停止所有Scrcpy服务
func (m *Manager) StopAllServices() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	var lastErr error
	
	for deviceSerial, service := range m.services {
		if err := service.Stop(); err != nil {
			m.logger.Error("停止Scrcpy服务失败",
				zap.String("device", deviceSerial),
				zap.Error(err),
			)
			lastErr = err
		}
	}
	
	// 清空服务列表
	m.services = make(map[string]*Service)
	
	m.logger.Info("所有Scrcpy服务已停止")
	
	return lastErr
}

// IsServiceRunning 检查指定设备的服务是否运行中
func (m *Manager) IsServiceRunning(deviceSerial string) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return false
	}
	
	return service.IsRunning()
}

// GetService 获取指定设备的服务实例
func (m *Manager) GetService(deviceSerial string) (*Service, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	service, exists := m.services[deviceSerial]
	return service, exists
}

// GetRunningServices 获取所有运行中的服务
func (m *Manager) GetRunningServices() map[string]*Service {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	running := make(map[string]*Service)
	for deviceSerial, service := range m.services {
		if service.IsRunning() {
			running[deviceSerial] = service
		}
	}
	
	return running
}

// GetAllServices 获取所有服务（包括未运行的）
func (m *Manager) GetAllServices() map[string]*Service {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	services := make(map[string]*Service)
	for deviceSerial, service := range m.services {
		services[deviceSerial] = service
	}
	
	return services
}

// GetServiceStats 获取指定设备的服务统计信息
func (m *Manager) GetServiceStats(deviceSerial string) (StreamStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return StreamStats{}, fmt.Errorf("设备 %s 的Scrcpy服务不存在", deviceSerial)
	}
	
	return service.GetStats(), nil
}

// GetAllStats 获取所有服务的统计信息
func (m *Manager) GetAllStats() map[string]StreamStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	stats := make(map[string]StreamStats)
	for deviceSerial, service := range m.services {
		stats[deviceSerial] = service.GetStats()
	}
	
	return stats
}

// UpdateServiceConfig 更新指定设备的服务配置
func (m *Manager) UpdateServiceConfig(deviceSerial string, config Config) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return fmt.Errorf("设备 %s 的Scrcpy服务不存在", deviceSerial)
	}
	
	return service.UpdateConfig(config)
}

// RestartService 重启指定设备的服务
func (m *Manager) RestartService(deviceSerial string, config *Config) error {
	// 先停止服务
	if err := m.StopService(deviceSerial); err != nil {
		// 如果停止失败，记录日志但继续尝试启动
		m.logger.Warn("停止服务失败，将强制启动新服务",
			zap.String("device", deviceSerial),
			zap.Error(err),
		)
	}
	
	// 启动服务
	return m.StartService(deviceSerial, config)
}

// SetServiceStartedCallback 设置服务启动回调
func (m *Manager) SetServiceStartedCallback(callback func(string)) {
	m.onServiceStarted = callback
}

// SetServiceStoppedCallback 设置服务停止回调
func (m *Manager) SetServiceStoppedCallback(callback func(string, error)) {
	m.onServiceStopped = callback
}

// SetFrameReceivedCallback 设置帧接收回调
func (m *Manager) SetFrameReceivedCallback(callback func(string, []byte)) {
	m.onFrameReceived = callback
}

// SetStatsUpdatedCallback 设置统计更新回调
func (m *Manager) SetStatsUpdatedCallback(callback func(string, StreamStats)) {
	m.onStatsUpdated = callback
}

// GetManagerStats 获取管理器统计信息
func (m *Manager) GetManagerStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	totalServices := len(m.services)
	runningServices := 0
	totalFrames := int64(0)
	totalBytes := int64(0)
	
	for _, service := range m.services {
		if service.IsRunning() {
			runningServices++
		}
		stats := service.GetStats()
		totalFrames += stats.FrameCount
		totalBytes += stats.ByteCount
	}
	
	return map[string]interface{}{
		"total_services":   totalServices,
		"running_services": runningServices,
		"total_frames":     totalFrames,
		"total_bytes":      totalBytes,
		"services":         m.GetAllStats(),
	}
}

// Cleanup 清理管理器资源
func (m *Manager) Cleanup() error {
	m.logger.Info("正在清理Scrcpy服务管理器...")
	
	// 停止所有服务
	if err := m.StopAllServices(); err != nil {
		m.logger.Error("清理过程中停止服务失败", zap.Error(err))
		return err
	}
	
	m.logger.Info("Scrcpy服务管理器清理完成")
	return nil
}