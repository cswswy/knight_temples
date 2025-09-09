package devicecontrol

import (
	"fmt"
	"sync"

	"go.uber.org/zap"
)

// Manager 设备控制服务管理器
type Manager struct {
	services map[string]*Service // deviceSerial -> Service
	mutex    sync.RWMutex
	logger   *zap.Logger
	
	// 全局配置
	defaultConfig Config
	
	// 事件回调
	onServiceStarted    func(deviceSerial string)
	onServiceStopped    func(deviceSerial string, error error)
	onCommandResult     func(deviceSerial string, result CommandResponse)
	onStatsUpdated      func(deviceSerial string, stats ControlStats)
}

// NewManager 创建设备控制服务管理器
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

// StartService 启动指定设备的设备控制服务
func (m *Manager) StartService(deviceSerial string, config *Config) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 检查服务是否已存在
	if service, exists := m.services[deviceSerial]; exists {
		if service.IsRunning() {
			return fmt.Errorf("设备 %s 的设备控制服务已在运行", deviceSerial)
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
	service.SetCommandResultCallback(func(result CommandResponse) {
		if m.onCommandResult != nil {
			m.onCommandResult(deviceSerial, result)
		}
	})
	
	service.SetErrorCallback(func(err error) {
		m.logger.Error("设备控制服务错误",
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
		return fmt.Errorf("启动设备 %s 的设备控制服务失败: %w", deviceSerial, err)
	}
	
	// 保存服务实例
	m.services[deviceSerial] = service
	
	m.logger.Info("设备控制服务启动成功", zap.String("device", deviceSerial))
	
	// 调用启动回调
	if m.onServiceStarted != nil {
		m.onServiceStarted(deviceSerial)
	}
	
	return nil
}

// StopService 停止指定设备的设备控制服务
func (m *Manager) StopService(deviceSerial string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return fmt.Errorf("设备 %s 的设备控制服务不存在", deviceSerial)
	}
	
	if err := service.Stop(); err != nil {
		return fmt.Errorf("停止设备 %s 的设备控制服务失败: %w", deviceSerial, err)
	}
	
	// 移除服务实例
	delete(m.services, deviceSerial)
	
	m.logger.Info("设备控制服务停止成功", zap.String("device", deviceSerial))
	
	return nil
}

// StopAllServices 停止所有设备控制服务
func (m *Manager) StopAllServices() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	var lastErr error
	
	for deviceSerial, service := range m.services {
		if err := service.Stop(); err != nil {
			m.logger.Error("停止设备控制服务失败",
				zap.String("device", deviceSerial),
				zap.Error(err),
			)
			lastErr = err
		}
	}
	
	// 清空服务列表
	m.services = make(map[string]*Service)
	
	m.logger.Info("所有设备控制服务已停止")
	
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
func (m *Manager) GetServiceStats(deviceSerial string) (ControlStats, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	service, exists := m.services[deviceSerial]
	if !exists {
		return ControlStats{}, fmt.Errorf("设备 %s 的设备控制服务不存在", deviceSerial)
	}
	
	return service.GetStats(), nil
}

// GetAllStats 获取所有服务的统计信息
func (m *Manager) GetAllStats() map[string]ControlStats {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	stats := make(map[string]ControlStats)
	for deviceSerial, service := range m.services {
		stats[deviceSerial] = service.GetStats()
	}
	
	return stats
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

// 设备操作方法 - 通过管理器调用设备服务的操作

// ExecuteCommand 在指定设备上执行命令（同步）
func (m *Manager) ExecuteCommand(deviceSerial string, command Command) (CommandResponse, error) {
	service, exists := m.GetService(deviceSerial)
	if !exists {
		return CommandResponse{}, fmt.Errorf("设备 %s 的设备控制服务不存在", deviceSerial)
	}
	
	return service.ExecuteCommand(command)
}

// ExecuteCommandAsync 在指定设备上异步执行命令
func (m *Manager) ExecuteCommandAsync(deviceSerial string, command Command) error {
	service, exists := m.GetService(deviceSerial)
	if !exists {
		return fmt.Errorf("设备 %s 的设备控制服务不存在", deviceSerial)
	}
	
	return service.ExecuteCommandAsync(command)
}

// RebootDevice 重启指定设备
func (m *Manager) RebootDevice(deviceSerial string) error {
	command := Command{
		Type: CommandReboot,
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// GetDeviceInfo 获取指定设备信息
func (m *Manager) GetDeviceInfo(deviceSerial string) (CommandResponse, error) {
	command := Command{
		Type: CommandDeviceInfo,
		RequireRoot: false,
	}
	
	return m.ExecuteCommand(deviceSerial, command)
}

// GetBatteryInfo 获取指定设备电池信息
func (m *Manager) GetBatteryInfo(deviceSerial string) (CommandResponse, error) {
	command := Command{
		Type: CommandBatteryInfo,
		RequireRoot: false,
	}
	
	return m.ExecuteCommand(deviceSerial, command)
}

// InstallApp 在指定设备安装应用
func (m *Manager) InstallApp(deviceSerial string, apkPath string, replace, allowTest bool) error {
	command := Command{
		Type: CommandAppInstall,
		Parameters: map[string]interface{}{
			"apk_path":   apkPath,
			"replace":    replace,
			"allow_test": allowTest,
		},
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// StartApp 在指定设备启动应用
func (m *Manager) StartApp(deviceSerial string, packageName, activityName string) error {
	command := Command{
		Type: CommandAppStart,
		Parameters: map[string]interface{}{
			"package_name":  packageName,
			"activity_name": activityName,
		},
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// StopApp 在指定设备停止应用
func (m *Manager) StopApp(deviceSerial string, packageName string) error {
	command := Command{
		Type: CommandAppStop,
		Parameters: map[string]interface{}{
			"package_name": packageName,
		},
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// SetVolume 设置指定设备音量
func (m *Manager) SetVolume(deviceSerial string, volume int, streamType string) error {
	command := Command{
		Type: CommandVolumeSet,
		Parameters: map[string]interface{}{
			"volume":      volume,
			"stream_type": streamType,
		},
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// SetBrightness 设置指定设备亮度
func (m *Manager) SetBrightness(deviceSerial string, brightness int) error {
	command := Command{
		Type: CommandBrightness,
		Parameters: map[string]interface{}{
			"brightness": brightness,
		},
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// ToggleWiFi 切换指定设备WiFi状态
func (m *Manager) ToggleWiFi(deviceSerial string, enabled bool) error {
	var commandType CommandType
	if enabled {
		commandType = CommandWifiOn
	} else {
		commandType = CommandWifiOff
	}
	
	command := Command{
		Type: commandType,
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// ToggleData 切换指定设备移动数据状态
func (m *Manager) ToggleData(deviceSerial string, enabled bool) error {
	var commandType CommandType
	if enabled {
		commandType = CommandDataOn
	} else {
		commandType = CommandDataOff
	}
	
	command := Command{
		Type: commandType,
		RequireRoot: false,
	}
	
	_, err := m.ExecuteCommand(deviceSerial, command)
	return err
}

// 批量操作方法

// ExecuteCommandOnAllDevices 在所有运行中的设备执行命令
func (m *Manager) ExecuteCommandOnAllDevices(command Command) map[string]CommandResponse {
	results := make(map[string]CommandResponse)
	
	for deviceSerial, service := range m.GetRunningServices() {
		if response, err := service.ExecuteCommand(command); err == nil {
			results[deviceSerial] = response
		}
	}
	
	return results
}

// RebootAllDevices 重启所有运行中的设备
func (m *Manager) RebootAllDevices() map[string]error {
	results := make(map[string]error)
	
	for deviceSerial := range m.GetRunningServices() {
		results[deviceSerial] = m.RebootDevice(deviceSerial)
	}
	
	return results
}

// GetAllDevicesInfo 获取所有设备信息
func (m *Manager) GetAllDevicesInfo() map[string]CommandResponse {
	results := make(map[string]CommandResponse)
	
	for deviceSerial := range m.GetRunningServices() {
		if info, err := m.GetDeviceInfo(deviceSerial); err == nil {
			results[deviceSerial] = info
		}
	}
	
	return results
}

// GetAllBatteryInfo 获取所有设备电池信息
func (m *Manager) GetAllBatteryInfo() map[string]CommandResponse {
	results := make(map[string]CommandResponse)
	
	for deviceSerial := range m.GetRunningServices() {
		if info, err := m.GetBatteryInfo(deviceSerial); err == nil {
			results[deviceSerial] = info
		}
	}
	
	return results
}

// StartAppOnAllDevices 在所有设备启动应用
func (m *Manager) StartAppOnAllDevices(packageName, activityName string) map[string]error {
	results := make(map[string]error)
	
	for deviceSerial := range m.GetRunningServices() {
		results[deviceSerial] = m.StartApp(deviceSerial, packageName, activityName)
	}
	
	return results
}

// StopAppOnAllDevices 在所有设备停止应用
func (m *Manager) StopAppOnAllDevices(packageName string) map[string]error {
	results := make(map[string]error)
	
	for deviceSerial := range m.GetRunningServices() {
		results[deviceSerial] = m.StopApp(deviceSerial, packageName)
	}
	
	return results
}

// SetVolumeOnAllDevices 设置所有设备音量
func (m *Manager) SetVolumeOnAllDevices(volume int, streamType string) map[string]error {
	results := make(map[string]error)
	
	for deviceSerial := range m.GetRunningServices() {
		results[deviceSerial] = m.SetVolume(deviceSerial, volume, streamType)
	}
	
	return results
}

// 事件回调设置

// SetServiceStartedCallback 设置服务启动回调
func (m *Manager) SetServiceStartedCallback(callback func(string)) {
	m.onServiceStarted = callback
}

// SetServiceStoppedCallback 设置服务停止回调
func (m *Manager) SetServiceStoppedCallback(callback func(string, error)) {
	m.onServiceStopped = callback
}

// SetCommandResultCallback 设置命令结果回调
func (m *Manager) SetCommandResultCallback(callback func(string, CommandResponse)) {
	m.onCommandResult = callback
}

// SetStatsUpdatedCallback 设置统计更新回调
func (m *Manager) SetStatsUpdatedCallback(callback func(string, ControlStats)) {
	m.onStatsUpdated = callback
}

// GetManagerStats 获取管理器统计信息
func (m *Manager) GetManagerStats() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	totalServices := len(m.services)
	runningServices := 0
	totalCommands := int64(0)
	totalSuccesses := int64(0)
	totalErrors := int64(0)
	
	for _, service := range m.services {
		if service.IsRunning() {
			runningServices++
		}
		stats := service.GetStats()
		totalCommands += stats.CommandCount
		totalSuccesses += stats.SuccessCount
		totalErrors += stats.ErrorCount
	}
	
	successRate := 0.0
	if totalCommands > 0 {
		successRate = float64(totalSuccesses) / float64(totalCommands) * 100
	}
	
	return map[string]interface{}{
		"total_services":   totalServices,
		"running_services": runningServices,
		"total_commands":   totalCommands,
		"total_successes":  totalSuccesses,
		"total_errors":     totalErrors,
		"success_rate":     successRate,
		"services":         m.GetAllStats(),
	}
}

// Cleanup 清理管理器资源
func (m *Manager) Cleanup() error {
	m.logger.Info("正在清理设备控制服务管理器...")
	
	// 停止所有服务
	if err := m.StopAllServices(); err != nil {
		m.logger.Error("清理过程中停止服务失败", zap.Error(err))
		return err
	}
	
	m.logger.Info("设备控制服务管理器清理完成")
	return nil
}