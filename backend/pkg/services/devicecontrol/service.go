package devicecontrol

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// Service 设备控制服务
type Service struct {
	deviceSerial string
	config       Config
	logger       *zap.Logger
	
	// 进程管理
	ctx        context.Context
	cancel     context.CancelFunc
	mutex      sync.RWMutex
	isRunning  bool
	
	// 命令执行管理
	commandQueue    chan Command
	responseStream  chan CommandResponse
	
	// 事件回调
	onCommandResult func(CommandResponse)
	onError         func(error)
	onStopped       func()
	
	// 统计信息
	stats            ControlStats
	startTime        time.Time
	commandCount     int64
	successCount     int64
	errorCount       int64
	
	// Root权限状态
	hasRootAccess    bool
	rootAccessTested bool
}

// Config 设备控制配置
type Config struct {
	// 基础配置
	EnableRoot      bool  `json:"enable_root"`       // 启用Root权限
	CommandTimeout  int   `json:"command_timeout"`   // 命令超时时间(秒)
	RetryCount      int   `json:"retry_count"`       // 重试次数
	QueueSize       int   `json:"queue_size"`        // 命令队列大小
	
	// 性能配置
	ConcurrentLimit int   `json:"concurrent_limit"`  // 并发命令限制
	BatchSize       int   `json:"batch_size"`        // 批处理大小
	
	// 安全配置
	AllowSystemCommands bool `json:"allow_system_commands"` // 允许系统命令
	AllowRootCommands   bool `json:"allow_root_commands"`   // 允许Root命令
	RestrictedCommands  []string `json:"restricted_commands"` // 受限命令列表
	
	// 电源管理
	EnablePowerControl  bool `json:"enable_power_control"`  // 启用电源控制
	EnableScreenControl bool `json:"enable_screen_control"` // 启用屏幕控制
	EnableVolumeControl bool `json:"enable_volume_control"` // 启用音量控制
	
	// 网络配置
	EnableNetworkControl bool `json:"enable_network_control"` // 启用网络控制
	EnableWifiControl    bool `json:"enable_wifi_control"`    // 启用WiFi控制
	EnableDataControl    bool `json:"enable_data_control"`    // 启用数据控制
	
	// 应用管理
	EnableAppControl     bool `json:"enable_app_control"`     // 启用应用控制
	EnablePackageControl bool `json:"enable_package_control"` // 启用包管理
	
	// 文件系统
	EnableFileSystem     bool `json:"enable_file_system"`     // 启用文件系统操作
	MaxFileSize         int64 `json:"max_file_size"`          // 最大文件大小(字节)
	
	// 调试功能
	EnableDebugMode     bool `json:"enable_debug_mode"`      // 启用调试模式
	EnableLogcatCapture bool `json:"enable_logcat_capture"`  // 启用Logcat捕获
	LogcatBufferSize    int  `json:"logcat_buffer_size"`     // Logcat缓冲区大小
}

// Command 设备命令
type Command struct {
	ID          string                 `json:"id"`
	Type        CommandType            `json:"type"`
	Command     string                 `json:"command"`
	Args        []string               `json:"args,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
	RequireRoot bool                   `json:"require_root"`
	Timeout     time.Duration          `json:"timeout"`
	Priority    int                    `json:"priority"`
	Timestamp   time.Time              `json:"timestamp"`
}

// CommandType 命令类型
type CommandType string

const (
	// 系统控制
	CommandShell         CommandType = "shell"
	CommandReboot        CommandType = "reboot"
	CommandShutdown      CommandType = "shutdown"
	CommandGetProp       CommandType = "getprop"
	CommandSetProp       CommandType = "setprop"
	
	// 屏幕控制
	CommandScreenOn      CommandType = "screen_on"
	CommandScreenOff     CommandType = "screen_off"
	CommandWakeup        CommandType = "wakeup"
	CommandSleep         CommandType = "sleep"
	CommandBrightness    CommandType = "brightness"
	
	// 音量控制
	CommandVolumeUp      CommandType = "volume_up"
	CommandVolumeDown    CommandType = "volume_down"
	CommandVolumeMute    CommandType = "volume_mute"
	CommandVolumeSet     CommandType = "volume_set"
	
	// 网络控制
	CommandWifiOn        CommandType = "wifi_on"
	CommandWifiOff       CommandType = "wifi_off"
	CommandDataOn        CommandType = "data_on"
	CommandDataOff       CommandType = "data_off"
	CommandAirplaneMode  CommandType = "airplane_mode"
	
	// 应用控制
	CommandAppStart      CommandType = "app_start"
	CommandAppStop       CommandType = "app_stop"
	CommandAppKill       CommandType = "app_kill"
	CommandAppInstall    CommandType = "app_install"
	CommandAppUninstall  CommandType = "app_uninstall"
	CommandAppClear      CommandType = "app_clear"
	
	// 文件操作
	CommandFilePush      CommandType = "file_push"
	CommandFilePull      CommandType = "file_pull"
	CommandFileDelete    CommandType = "file_delete"
	CommandFileList      CommandType = "file_list"
	CommandFileExists    CommandType = "file_exists"
	
	// 设备信息
	CommandDeviceInfo    CommandType = "device_info"
	CommandBatteryInfo   CommandType = "battery_info"
	CommandStorageInfo   CommandType = "storage_info"
	CommandMemoryInfo    CommandType = "memory_info"
	CommandCPUInfo       CommandType = "cpu_info"
	
	// 调试功能
	CommandLogcat        CommandType = "logcat"
	CommandDmesg         CommandType = "dmesg"
	CommandPs            CommandType = "ps"
	CommandTop           CommandType = "top"
	CommandNetstat       CommandType = "netstat"
)

// CommandResponse 命令响应
type CommandResponse struct {
	CommandID   string                 `json:"command_id"`
	CommandType CommandType            `json:"command_type"`
	Success     bool                   `json:"success"`
	Output      string                 `json:"output,omitempty"`
	Error       string                 `json:"error,omitempty"`
	ExitCode    int                    `json:"exit_code"`
	Duration    time.Duration          `json:"duration"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ControlStats 控制服务统计信息
type ControlStats struct {
	IsRunning       bool          `json:"is_running"`
	Uptime          time.Duration `json:"uptime"`
	CommandCount    int64         `json:"command_count"`
	SuccessCount    int64         `json:"success_count"`
	ErrorCount      int64         `json:"error_count"`
	SuccessRate     float64       `json:"success_rate"`
	AverageLatency  time.Duration `json:"average_latency"`
	QueueSize       int           `json:"queue_size"`
	HasRootAccess   bool          `json:"has_root_access"`
	LastCommandTime time.Time     `json:"last_command_time"`
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	Serial       string            `json:"serial"`
	Brand        string            `json:"brand"`
	Model        string            `json:"model"`
	Product      string            `json:"product"`
	Device       string            `json:"device"`
	APILevel     int               `json:"api_level"`
	AndroidID    string            `json:"android_id"`
	BuildID      string            `json:"build_id"`
	Fingerprint  string            `json:"fingerprint"`
	Hardware     string            `json:"hardware"`
	Manufacturer string            `json:"manufacturer"`
	Properties   map[string]string `json:"properties"`
}

// BatteryInfo 电池信息
type BatteryInfo struct {
	Level       int    `json:"level"`
	Status      string `json:"status"`
	Health      string `json:"health"`
	Present     bool   `json:"present"`
	Scale       int    `json:"scale"`
	Voltage     int    `json:"voltage"`
	Temperature int    `json:"temperature"`
	Technology  string `json:"technology"`
	ACPowered   bool   `json:"ac_powered"`
	USBPowered  bool   `json:"usb_powered"`
	Wireless    bool   `json:"wireless"`
}

// StorageInfo 存储信息
type StorageInfo struct {
	TotalSpace     int64 `json:"total_space"`
	UsedSpace      int64 `json:"used_space"`
	FreeSpace      int64 `json:"free_space"`
	UsagePercent   float64 `json:"usage_percent"`
	ExternalTotal  int64 `json:"external_total"`
	ExternalUsed   int64 `json:"external_used"`
	ExternalFree   int64 `json:"external_free"`
}

// MemoryInfo 内存信息
type MemoryInfo struct {
	TotalMemory    int64   `json:"total_memory"`
	AvailableMemory int64   `json:"available_memory"`
	UsedMemory     int64   `json:"used_memory"`
	FreeMemory     int64   `json:"free_memory"`
	UsagePercent   float64 `json:"usage_percent"`
	Cached         int64   `json:"cached"`
	Buffers        int64   `json:"buffers"`
}

// CPUInfo CPU信息
type CPUInfo struct {
	Architecture string  `json:"architecture"`
	Cores        int     `json:"cores"`
	MinFreq      int64   `json:"min_freq"`
	MaxFreq      int64   `json:"max_freq"`
	CurrentFreq  int64   `json:"current_freq"`
	Usage        float64 `json:"usage"`
	Temperature  float64 `json:"temperature"`
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		EnableRoot:           true,
		CommandTimeout:       30,
		RetryCount:           3,
		QueueSize:            1000,
		ConcurrentLimit:      10,
		BatchSize:            50,
		AllowSystemCommands:  true,
		AllowRootCommands:    true,
		RestrictedCommands:   []string{"rm -rf /", "dd if=/dev/zero", ":(){ :|:& };:"},
		EnablePowerControl:   true,
		EnableScreenControl:  true,
		EnableVolumeControl:  true,
		EnableNetworkControl: true,
		EnableWifiControl:    true,
		EnableDataControl:    true,
		EnableAppControl:     true,
		EnablePackageControl: true,
		EnableFileSystem:     true,
		MaxFileSize:          100 * 1024 * 1024, // 100MB
		EnableDebugMode:      false,
		EnableLogcatCapture:  true,
		LogcatBufferSize:     1000,
	}
}

// NewService 创建设备控制服务
func NewService(deviceSerial string, config Config, logger *zap.Logger) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Service{
		deviceSerial:   deviceSerial,
		config:         config,
		logger:         logger,
		ctx:            ctx,
		cancel:         cancel,
		commandQueue:   make(chan Command, config.QueueSize),
		responseStream: make(chan CommandResponse, config.QueueSize),
		stats: ControlStats{
			LastCommandTime: time.Now(),
		},
	}
}

// Start 启动设备控制服务
func (s *Service) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if s.isRunning {
		return fmt.Errorf("设备控制服务已在运行中")
	}
	
	// 检查设备连接
	if err := s.checkDeviceConnection(); err != nil {
		return fmt.Errorf("设备连接检查失败: %w", err)
	}
	
	// 检查Root权限（如果启用）
	if s.config.EnableRoot {
		s.checkRootAccess()
	}
	
	s.isRunning = true
	s.startTime = time.Now()
	s.commandCount = 0
	s.successCount = 0
	s.errorCount = 0
	
	s.logger.Info("设备控制服务启动成功",
		zap.String("device", s.deviceSerial),
		zap.Bool("root_access", s.hasRootAccess),
	)
	
	// 启动命令处理
	go s.processCommands()
	go s.monitorService()
	
	return nil
}

// Stop 停止设备控制服务
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if !s.isRunning {
		return fmt.Errorf("设备控制服务未运行")
	}
	
	s.logger.Info("正在停止设备控制服务", zap.String("device", s.deviceSerial))
	
	// 取消上下文
	s.cancel()
	
	s.isRunning = false
	
	// 关闭通道
	close(s.commandQueue)
	close(s.responseStream)
	
	s.logger.Info("设备控制服务已停止", zap.String("device", s.deviceSerial))
	
	// 调用停止回调
	if s.onStopped != nil {
		s.onStopped()
	}
	
	return nil
}

// IsRunning 检查服务是否运行中
func (s *Service) IsRunning() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.isRunning
}

// GetStats 获取统计信息
func (s *Service) GetStats() ControlStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	stats := s.stats
	if s.isRunning {
		stats.Uptime = time.Since(s.startTime)
		stats.IsRunning = true
		stats.CommandCount = atomic.LoadInt64(&s.commandCount)
		stats.SuccessCount = atomic.LoadInt64(&s.successCount)
		stats.ErrorCount = atomic.LoadInt64(&s.errorCount)
		stats.QueueSize = len(s.commandQueue)
		stats.HasRootAccess = s.hasRootAccess
		
		// 计算成功率
		totalCommands := stats.CommandCount
		if totalCommands > 0 {
			stats.SuccessRate = float64(stats.SuccessCount) / float64(totalCommands) * 100
		}
	}
	
	return stats
}

// checkDeviceConnection 检查设备连接
func (s *Service) checkDeviceConnection() error {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "get-state")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("无法连接设备: %w", err)
	}
	
	state := strings.TrimSpace(string(output))
	if state != "device" {
		return fmt.Errorf("设备状态异常: %s", state)
	}
	
	return nil
}

// checkRootAccess 检查Root权限
func (s *Service) checkRootAccess() {
	if s.rootAccessTested {
		return
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "su", "-c", "id")
	output, err := cmd.Output()
	if err == nil && strings.Contains(string(output), "uid=0") {
		s.hasRootAccess = true
		s.logger.Info("检测到Root权限", zap.String("device", s.deviceSerial))
	} else {
		s.hasRootAccess = false
		s.logger.Info("无Root权限", zap.String("device", s.deviceSerial))
	}
	
	s.rootAccessTested = true
}

// processCommands 处理命令队列
func (s *Service) processCommands() {
	semaphore := make(chan struct{}, s.config.ConcurrentLimit)
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case command := <-s.commandQueue:
			// 获取信号量
			semaphore <- struct{}{}
			
			go func(cmd Command) {
				defer func() { <-semaphore }()
				s.executeCommand(cmd)
			}(command)
		}
	}
}

// monitorService 监控服务状态
func (s *Service) monitorService() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			if err := s.checkDeviceConnection(); err != nil {
				s.logger.Warn("设备连接检查失败", 
					zap.String("device", s.deviceSerial),
					zap.Error(err),
				)
				
				if s.onError != nil {
					s.onError(fmt.Errorf("设备连接丢失: %w", err))
				}
			}
		}
	}
}

// executeCommand 执行命令
func (s *Service) executeCommand(command Command) {
	startTime := time.Now()
	response := CommandResponse{
		CommandID:   command.ID,
		CommandType: command.Type,
		Timestamp:   time.Now(),
		Metadata:    make(map[string]interface{}),
	}
	
	atomic.AddInt64(&s.commandCount, 1)
	
	// 检查命令权限
	if command.RequireRoot && !s.hasRootAccess {
		response.Success = false
		response.Error = "需要Root权限但设备未Root"
		response.ExitCode = -1
		s.sendResponse(response)
		atomic.AddInt64(&s.errorCount, 1)
		return
	}
	
	// 检查受限命令
	if s.isRestrictedCommand(command.Command) {
		response.Success = false
		response.Error = "命令被限制执行"
		response.ExitCode = -1
		s.sendResponse(response)
		atomic.AddInt64(&s.errorCount, 1)
		return
	}
	
	// 根据命令类型执行
	var output string
	var err error
	var exitCode int
	
	switch command.Type {
	case CommandShell:
		output, exitCode, err = s.executeShellCommand(command)
	case CommandReboot:
		output, exitCode, err = s.executeReboot(command)
	case CommandShutdown:
		output, exitCode, err = s.executeShutdown(command)
	case CommandGetProp:
		output, exitCode, err = s.executeGetProp(command)
	case CommandSetProp:
		output, exitCode, err = s.executeSetProp(command)
	case CommandScreenOn:
		output, exitCode, err = s.executeScreenOn(command)
	case CommandScreenOff:
		output, exitCode, err = s.executeScreenOff(command)
	case CommandWakeup:
		output, exitCode, err = s.executeWakeup(command)
	case CommandSleep:
		output, exitCode, err = s.executeSleep(command)
	case CommandBrightness:
		output, exitCode, err = s.executeBrightness(command)
	case CommandVolumeUp:
		output, exitCode, err = s.executeVolumeUp(command)
	case CommandVolumeDown:
		output, exitCode, err = s.executeVolumeDown(command)
	case CommandVolumeMute:
		output, exitCode, err = s.executeVolumeMute(command)
	case CommandVolumeSet:
		output, exitCode, err = s.executeVolumeSet(command)
	case CommandWifiOn:
		output, exitCode, err = s.executeWifiOn(command)
	case CommandWifiOff:
		output, exitCode, err = s.executeWifiOff(command)
	case CommandDataOn:
		output, exitCode, err = s.executeDataOn(command)
	case CommandDataOff:
		output, exitCode, err = s.executeDataOff(command)
	case CommandAirplaneMode:
		output, exitCode, err = s.executeAirplaneMode(command)
	case CommandAppStart:
		output, exitCode, err = s.executeAppStart(command)
	case CommandAppStop:
		output, exitCode, err = s.executeAppStop(command)
	case CommandAppKill:
		output, exitCode, err = s.executeAppKill(command)
	case CommandAppInstall:
		output, exitCode, err = s.executeAppInstall(command)
	case CommandAppUninstall:
		output, exitCode, err = s.executeAppUninstall(command)
	case CommandAppClear:
		output, exitCode, err = s.executeAppClear(command)
	case CommandFilePush:
		output, exitCode, err = s.executeFilePush(command)
	case CommandFilePull:
		output, exitCode, err = s.executeFilePull(command)
	case CommandFileDelete:
		output, exitCode, err = s.executeFileDelete(command)
	case CommandFileList:
		output, exitCode, err = s.executeFileList(command)
	case CommandFileExists:
		output, exitCode, err = s.executeFileExists(command)
	case CommandDeviceInfo:
		output, exitCode, err = s.executeDeviceInfo(command)
	case CommandBatteryInfo:
		output, exitCode, err = s.executeBatteryInfo(command)
	case CommandStorageInfo:
		output, exitCode, err = s.executeStorageInfo(command)
	case CommandMemoryInfo:
		output, exitCode, err = s.executeMemoryInfo(command)
	case CommandCPUInfo:
		output, exitCode, err = s.executeCPUInfo(command)
	case CommandLogcat:
		output, exitCode, err = s.executeLogcat(command)
	case CommandDmesg:
		output, exitCode, err = s.executeDmesg(command)
	case CommandPs:
		output, exitCode, err = s.executePs(command)
	case CommandTop:
		output, exitCode, err = s.executeTop(command)
	case CommandNetstat:
		output, exitCode, err = s.executeNetstat(command)
	default:
		output = ""
		exitCode = -1
		err = fmt.Errorf("不支持的命令类型: %s", command.Type)
	}
	
	// 构建响应
	response.Duration = time.Since(startTime)
	response.Output = output
	response.ExitCode = exitCode
	
	if err != nil {
		response.Success = false
		response.Error = err.Error()
		atomic.AddInt64(&s.errorCount, 1)
	} else {
		response.Success = true
		atomic.AddInt64(&s.successCount, 1)
	}
	
	s.sendResponse(response)
}

// isRestrictedCommand 检查是否为受限命令
func (s *Service) isRestrictedCommand(command string) bool {
	for _, restricted := range s.config.RestrictedCommands {
		if strings.Contains(command, restricted) {
			return true
		}
	}
	return false
}

// sendResponse 发送响应
func (s *Service) sendResponse(response CommandResponse) {
	select {
	case s.responseStream <- response:
	default:
		// 如果通道满了，记录警告
		s.logger.Warn("响应通道已满，丢弃响应", 
			zap.String("command_id", response.CommandID))
	}
	
	// 调用回调
	if s.onCommandResult != nil {
		s.onCommandResult(response)
	}
	
	// 更新统计
	s.mutex.Lock()
	s.stats.LastCommandTime = time.Now()
	s.mutex.Unlock()
}

// 各种命令执行方法

// executeShellCommand 执行Shell命令
func (s *Service) executeShellCommand(command Command) (string, int, error) {
	args := []string{"-s", s.deviceSerial, "shell"}
	
	if command.RequireRoot {
		args = append(args, "su", "-c")
	}
	
	args = append(args, command.Command)
	if len(command.Args) > 0 {
		args = append(args, command.Args...)
	}
	
	ctx, cancel := context.WithTimeout(s.ctx, command.Timeout)
	defer cancel()
	
	cmd := exec.CommandContext(ctx, "adb", args...)
	output, err := cmd.Output()
	
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	
	return string(output), exitCode, err
}

// executeReboot 执行重启命令
func (s *Service) executeReboot(command Command) (string, int, error) {
	if !s.config.EnablePowerControl {
		return "", -1, fmt.Errorf("电源控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "reboot")
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return "设备重启中", 0, nil
}

// executeShutdown 执行关机命令
func (s *Service) executeShutdown(command Command) (string, int, error) {
	if !s.config.EnablePowerControl {
		return "", -1, fmt.Errorf("电源控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "su", "-c", "reboot -p")
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return "设备关机中", 0, nil
}

// executeGetProp 获取系统属性
func (s *Service) executeGetProp(command Command) (string, int, error) {
	prop := ""
	if len(command.Args) > 0 {
		prop = command.Args[0]
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "getprop", prop)
	output, err := cmd.Output()
	
	return strings.TrimSpace(string(output)), 0, err
}

// executeSetProp 设置系统属性
func (s *Service) executeSetProp(command Command) (string, int, error) {
	if !s.hasRootAccess {
		return "", -1, fmt.Errorf("设置系统属性需要Root权限")
	}
	
	if len(command.Args) < 2 {
		return "", -1, fmt.Errorf("setprop需要属性名和值参数")
	}
	
	prop := command.Args[0]
	value := command.Args[1]
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "su", "-c", 
		fmt.Sprintf("setprop %s %s", prop, value))
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return fmt.Sprintf("属性 %s 设置为 %s", prop, value), 0, nil
}

// executeScreenOn 打开屏幕
func (s *Service) executeScreenOn(command Command) (string, int, error) {
	if !s.config.EnableScreenControl {
		return "", -1, fmt.Errorf("屏幕控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "input", "keyevent", "KEYCODE_WAKEUP")
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return "屏幕已打开", 0, nil
}

// executeScreenOff 关闭屏幕
func (s *Service) executeScreenOff(command Command) (string, int, error) {
	if !s.config.EnableScreenControl {
		return "", -1, fmt.Errorf("屏幕控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "input", "keyevent", "KEYCODE_POWER")
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return "屏幕已关闭", 0, nil
}

// executeWakeup 唤醒设备
func (s *Service) executeWakeup(command Command) (string, int, error) {
	return s.executeScreenOn(command)
}

// executeSleep 设备休眠
func (s *Service) executeSleep(command Command) (string, int, error) {
	return s.executeScreenOff(command)
}

// executeBrightness 设置亮度
func (s *Service) executeBrightness(command Command) (string, int, error) {
	if !s.config.EnableScreenControl {
		return "", -1, fmt.Errorf("屏幕控制功能未启用")
	}
	
	brightness, ok := command.Parameters["brightness"]
	if !ok {
		return "", -1, fmt.Errorf("缺少brightness参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "settings", "put", "system", 
		"screen_brightness", fmt.Sprintf("%v", brightness))
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	return fmt.Sprintf("亮度设置为 %v", brightness), 0, nil
}

// executeVolumeUp 音量+
func (s *Service) executeVolumeUp(command Command) (string, int, error) {
	if !s.config.EnableVolumeControl {
		return "", -1, fmt.Errorf("音量控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "input", "keyevent", "KEYCODE_VOLUME_UP")
	err := cmd.Run()
	
	return "音量增加", 0, err
}

// executeVolumeDown 音量-
func (s *Service) executeVolumeDown(command Command) (string, int, error) {
	if !s.config.EnableVolumeControl {
		return "", -1, fmt.Errorf("音量控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "input", "keyevent", "KEYCODE_VOLUME_DOWN")
	err := cmd.Run()
	
	return "音量减少", 0, err
}

// executeVolumeMute 静音
func (s *Service) executeVolumeMute(command Command) (string, int, error) {
	if !s.config.EnableVolumeControl {
		return "", -1, fmt.Errorf("音量控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "input", "keyevent", "KEYCODE_VOLUME_MUTE")
	err := cmd.Run()
	
	return "静音切换", 0, err
}

// executeVolumeSet 设置音量
func (s *Service) executeVolumeSet(command Command) (string, int, error) {
	if !s.config.EnableVolumeControl {
		return "", -1, fmt.Errorf("音量控制功能未启用")
	}
	
	volume, ok := command.Parameters["volume"]
	if !ok {
		return "", -1, fmt.Errorf("缺少volume参数")
	}
	
	streamType := "music"
	if st, exists := command.Parameters["stream_type"]; exists {
		streamType = fmt.Sprintf("%v", st)
	}
	
	// 使用media volume命令设置音量
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "media", "volume", 
		"--stream", streamType, "--set", fmt.Sprintf("%v", volume))
	output, err := cmd.Output()
	
	if err != nil {
		return string(output), -1, err
	}
	
	return fmt.Sprintf("音量设置为 %v", volume), 0, nil
}

// executeWifiOn 打开WiFi
func (s *Service) executeWifiOn(command Command) (string, int, error) {
	if !s.config.EnableWifiControl {
		return "", -1, fmt.Errorf("WiFi控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "svc", "wifi", "enable")
	err := cmd.Run()
	
	return "WiFi已打开", 0, err
}

// executeWifiOff 关闭WiFi
func (s *Service) executeWifiOff(command Command) (string, int, error) {
	if !s.config.EnableWifiControl {
		return "", -1, fmt.Errorf("WiFi控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "svc", "wifi", "disable")
	err := cmd.Run()
	
	return "WiFi已关闭", 0, err
}

// executeDataOn 打开移动数据
func (s *Service) executeDataOn(command Command) (string, int, error) {
	if !s.config.EnableDataControl {
		return "", -1, fmt.Errorf("数据控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "svc", "data", "enable")
	err := cmd.Run()
	
	return "移动数据已打开", 0, err
}

// executeDataOff 关闭移动数据
func (s *Service) executeDataOff(command Command) (string, int, error) {
	if !s.config.EnableDataControl {
		return "", -1, fmt.Errorf("数据控制功能未启用")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "svc", "data", "disable")
	err := cmd.Run()
	
	return "移动数据已关闭", 0, err
}

// executeAirplaneMode 飞行模式
func (s *Service) executeAirplaneMode(command Command) (string, int, error) {
	if !s.config.EnableNetworkControl {
		return "", -1, fmt.Errorf("网络控制功能未启用")
	}
	
	enabled, ok := command.Parameters["enabled"]
	if !ok {
		return "", -1, fmt.Errorf("缺少enabled参数")
	}
	
	value := "0"
	if fmt.Sprintf("%v", enabled) == "true" {
		value = "1"
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "settings", "put", "global", 
		"airplane_mode_on", value)
	err := cmd.Run()
	
	if err != nil {
		return "", -1, err
	}
	
	// 发送广播通知系统
	broadcastCmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "am", "broadcast", 
		"-a", "android.intent.action.AIRPLANE_MODE", "--ez", "state", fmt.Sprintf("%v", enabled))
	broadcastCmd.Run()
	
	if value == "1" {
		return "飞行模式已打开", 0, nil
	}
	return "飞行模式已关闭", 0, nil
}

// 应用管理相关方法将在下一部分继续实现...

// executeAppStart 启动应用
func (s *Service) executeAppStart(command Command) (string, int, error) {
	if !s.config.EnableAppControl {
		return "", -1, fmt.Errorf("应用控制功能未启用")
	}
	
	packageName, ok := command.Parameters["package_name"]
	if !ok {
		return "", -1, fmt.Errorf("缺少package_name参数")
	}
	
	activityName := ""
	if activity, exists := command.Parameters["activity_name"]; exists {
		activityName = fmt.Sprintf("%v", activity)
	}
	
	args := []string{"-s", s.deviceSerial, "shell", "am", "start", "-n"}
	if activityName != "" {
		args = append(args, fmt.Sprintf("%s/%s", packageName, activityName))
	} else {
		// 使用默认启动Activity
		args = append(args, fmt.Sprintf("%s", packageName))
		args[len(args)-2] = "monkey"
		args[len(args)-1] = "-p"
		args = append(args, fmt.Sprintf("%s", packageName), "-c", "android.intent.category.LAUNCHER", "1")
	}
	
	cmd := exec.Command("adb", args...)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeAppStop 停止应用
func (s *Service) executeAppStop(command Command) (string, int, error) {
	if !s.config.EnableAppControl {
		return "", -1, fmt.Errorf("应用控制功能未启用")
	}
	
	packageName, ok := command.Parameters["package_name"]
	if !ok {
		return "", -1, fmt.Errorf("缺少package_name参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "am", "force-stop", fmt.Sprintf("%v", packageName))
	err := cmd.Run()
	
	return fmt.Sprintf("应用 %v 已停止", packageName), 0, err
}

// executeAppKill 杀死应用进程
func (s *Service) executeAppKill(command Command) (string, int, error) {
	if !s.config.EnableAppControl {
		return "", -1, fmt.Errorf("应用控制功能未启用")
	}
	
	packageName, ok := command.Parameters["package_name"]
	if !ok {
		return "", -1, fmt.Errorf("缺少package_name参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "am", "kill", fmt.Sprintf("%v", packageName))
	err := cmd.Run()
	
	return fmt.Sprintf("应用 %v 进程已杀死", packageName), 0, err
}

// executeAppInstall 安装应用
func (s *Service) executeAppInstall(command Command) (string, int, error) {
	if !s.config.EnablePackageControl {
		return "", -1, fmt.Errorf("包管理功能未启用")
	}
	
	apkPath, ok := command.Parameters["apk_path"]
	if !ok {
		return "", -1, fmt.Errorf("缺少apk_path参数")
	}
	
	args := []string{"-s", s.deviceSerial, "install"}
	
	// 检查是否替换安装
	if replace, exists := command.Parameters["replace"]; exists && fmt.Sprintf("%v", replace) == "true" {
		args = append(args, "-r")
	}
	
	// 检查是否允许测试APK
	if allowTest, exists := command.Parameters["allow_test"]; exists && fmt.Sprintf("%v", allowTest) == "true" {
		args = append(args, "-t")
	}
	
	args = append(args, fmt.Sprintf("%v", apkPath))
	
	cmd := exec.Command("adb", args...)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeAppUninstall 卸载应用
func (s *Service) executeAppUninstall(command Command) (string, int, error) {
	if !s.config.EnablePackageControl {
		return "", -1, fmt.Errorf("包管理功能未启用")
	}
	
	packageName, ok := command.Parameters["package_name"]
	if !ok {
		return "", -1, fmt.Errorf("缺少package_name参数")
	}
	
	args := []string{"-s", s.deviceSerial, "uninstall"}
	
	// 检查是否保留数据
	if keepData, exists := command.Parameters["keep_data"]; exists && fmt.Sprintf("%v", keepData) == "true" {
		args = append(args, "-k")
	}
	
	args = append(args, fmt.Sprintf("%v", packageName))
	
	cmd := exec.Command("adb", args...)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeAppClear 清除应用数据
func (s *Service) executeAppClear(command Command) (string, int, error) {
	if !s.config.EnableAppControl {
		return "", -1, fmt.Errorf("应用控制功能未启用")
	}
	
	packageName, ok := command.Parameters["package_name"]
	if !ok {
		return "", -1, fmt.Errorf("缺少package_name参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "pm", "clear", fmt.Sprintf("%v", packageName))
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// 文件操作方法

// executeFilePush 推送文件到设备
func (s *Service) executeFilePush(command Command) (string, int, error) {
	if !s.config.EnableFileSystem {
		return "", -1, fmt.Errorf("文件系统操作功能未启用")
	}
	
	localPath, ok1 := command.Parameters["local_path"]
	remotePath, ok2 := command.Parameters["remote_path"]
	
	if !ok1 || !ok2 {
		return "", -1, fmt.Errorf("缺少local_path或remote_path参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "push", 
		fmt.Sprintf("%v", localPath), fmt.Sprintf("%v", remotePath))
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeFilePull 从设备拉取文件
func (s *Service) executeFilePull(command Command) (string, int, error) {
	if !s.config.EnableFileSystem {
		return "", -1, fmt.Errorf("文件系统操作功能未启用")
	}
	
	remotePath, ok1 := command.Parameters["remote_path"]
	localPath, ok2 := command.Parameters["local_path"]
	
	if !ok1 || !ok2 {
		return "", -1, fmt.Errorf("缺少remote_path或local_path参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "pull", 
		fmt.Sprintf("%v", remotePath), fmt.Sprintf("%v", localPath))
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeFileDelete 删除设备上的文件
func (s *Service) executeFileDelete(command Command) (string, int, error) {
	if !s.config.EnableFileSystem {
		return "", -1, fmt.Errorf("文件系统操作功能未启用")
	}
	
	filePath, ok := command.Parameters["file_path"]
	if !ok {
		return "", -1, fmt.Errorf("缺少file_path参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "rm", fmt.Sprintf("%v", filePath))
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeFileList 列出目录内容
func (s *Service) executeFileList(command Command) (string, int, error) {
	if !s.config.EnableFileSystem {
		return "", -1, fmt.Errorf("文件系统操作功能未启用")
	}
	
	dirPath := "/sdcard"
	if path, exists := command.Parameters["dir_path"]; exists {
		dirPath = fmt.Sprintf("%v", path)
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "ls", "-la", dirPath)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeFileExists 检查文件是否存在
func (s *Service) executeFileExists(command Command) (string, int, error) {
	if !s.config.EnableFileSystem {
		return "", -1, fmt.Errorf("文件系统操作功能未启用")
	}
	
	filePath, ok := command.Parameters["file_path"]
	if !ok {
		return "", -1, fmt.Errorf("缺少file_path参数")
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "test", "-e", fmt.Sprintf("%v", filePath))
	err := cmd.Run()
	
	if err == nil {
		return "文件存在", 0, nil
	}
	return "文件不存在", 1, nil
}

// 设备信息获取方法

// executeDeviceInfo 获取设备信息
func (s *Service) executeDeviceInfo(command Command) (string, int, error) {
	deviceInfo := DeviceInfo{
		Serial:     s.deviceSerial,
		Properties: make(map[string]string),
	}
	
	// 获取各种设备属性
	properties := []string{
		"ro.product.brand",
		"ro.product.model", 
		"ro.product.name",
		"ro.product.device",
		"ro.build.version.sdk",
		"ro.build.id",
		"ro.build.fingerprint",
		"ro.product.manufacturer",
		"ro.hardware",
		"gsm.sim.operator.alpha",
	}
	
	for _, prop := range properties {
		cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "getprop", prop)
		if output, err := cmd.Output(); err == nil {
			value := strings.TrimSpace(string(output))
			deviceInfo.Properties[prop] = value
			
			// 设置特定字段
			switch prop {
			case "ro.product.brand":
				deviceInfo.Brand = value
			case "ro.product.model":
				deviceInfo.Model = value
			case "ro.product.name":
				deviceInfo.Product = value
			case "ro.product.device":
				deviceInfo.Device = value
			case "ro.product.manufacturer":
				deviceInfo.Manufacturer = value
			case "ro.hardware":
				deviceInfo.Hardware = value
			case "ro.build.id":
				deviceInfo.BuildID = value
			case "ro.build.fingerprint":
				deviceInfo.Fingerprint = value
			case "ro.build.version.sdk":
				if level, parseErr := fmt.Sscanf(value, "%d", &deviceInfo.APILevel); parseErr != nil || level != 1 {
					deviceInfo.APILevel = 0
				}
			}
		}
	}
	
	// 获取Android ID
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "settings", "get", "secure", "android_id")
	if output, err := cmd.Output(); err == nil {
		deviceInfo.AndroidID = strings.TrimSpace(string(output))
	}
	
	// 转换为JSON
	jsonData, err := json.Marshal(deviceInfo)
	if err != nil {
		return "", -1, err
	}
	
	return string(jsonData), 0, nil
}

// executeBatteryInfo 获取电池信息
func (s *Service) executeBatteryInfo(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "dumpsys", "battery")
	output, err := cmd.Output()
	if err != nil {
		return "", -1, err
	}
	
	batteryInfo := BatteryInfo{}
	lines := strings.Split(string(output), "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		parts := strings.Split(line, ": ")
		if len(parts) == 2 {
			key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
			
			switch key {
			case "level":
				if level, parseErr := fmt.Sscanf(value, "%d", &batteryInfo.Level); parseErr != nil || level != 1 {
					batteryInfo.Level = 0
				}
			case "status":
				batteryInfo.Status = value
			case "health":
				batteryInfo.Health = value
			case "present":
				batteryInfo.Present = value == "true"
			case "scale":
				if scale, parseErr := fmt.Sscanf(value, "%d", &batteryInfo.Scale); parseErr != nil || scale != 1 {
					batteryInfo.Scale = 100
				}
			case "voltage":
				if voltage, parseErr := fmt.Sscanf(value, "%d", &batteryInfo.Voltage); parseErr != nil || voltage != 1 {
					batteryInfo.Voltage = 0
				}
			case "temperature":
				if temp, parseErr := fmt.Sscanf(value, "%d", &batteryInfo.Temperature); parseErr != nil || temp != 1 {
					batteryInfo.Temperature = 0
				}
			case "technology":
				batteryInfo.Technology = value
			case "AC powered":
				batteryInfo.ACPowered = value == "true"
			case "USB powered":
				batteryInfo.USBPowered = value == "true"
			case "Wireless powered":
				batteryInfo.Wireless = value == "true"
			}
		}
	}
	
	jsonData, err := json.Marshal(batteryInfo)
	if err != nil {
		return "", -1, err
	}
	
	return string(jsonData), 0, nil
}

// executeStorageInfo 获取存储信息
func (s *Service) executeStorageInfo(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "df", "/data")
	output, err := cmd.Output()
	if err != nil {
		return "", -1, err
	}
	
	lines := strings.Split(string(output), "\n")
	storageInfo := StorageInfo{}
	
	// 解析df输出
	for _, line := range lines[1:] { // 跳过标题行
		fields := strings.Fields(line)
		if len(fields) >= 6 {
			if total, parseErr := fmt.Sscanf(fields[1], "%d", &storageInfo.TotalSpace); parseErr == nil {
				// 转换为字节（df默认输出KB）
				storageInfo.TotalSpace *= 1024
			}
			if used, parseErr := fmt.Sscanf(fields[2], "%d", &storageInfo.UsedSpace); parseErr == nil {
				storageInfo.UsedSpace *= 1024
			}
			if free, parseErr := fmt.Sscanf(fields[3], "%d", &storageInfo.FreeSpace); parseErr == nil {
				storageInfo.FreeSpace *= 1024
			}
			break
		}
	}
	
	// 计算使用百分比
	if storageInfo.TotalSpace > 0 {
		storageInfo.UsagePercent = float64(storageInfo.UsedSpace) / float64(storageInfo.TotalSpace) * 100
	}
	
	jsonData, err := json.Marshal(storageInfo)
	if err != nil {
		return "", -1, err
	}
	
	return string(jsonData), 0, nil
}

// executeMemoryInfo 获取内存信息
func (s *Service) executeMemoryInfo(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "cat", "/proc/meminfo")
	output, err := cmd.Output()
	if err != nil {
		return "", -1, err
	}
	
	memoryInfo := MemoryInfo{}
	lines := strings.Split(string(output), "\n")
	
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			key := strings.TrimSuffix(fields[0], ":")
			var value int64
			if len(fields) >= 3 && fields[2] == "kB" {
				if val, parseErr := fmt.Sscanf(fields[1], "%d", &value); parseErr == nil && val == 1 {
					value *= 1024 // 转换为字节
				}
			}
			
			switch key {
			case "MemTotal":
				memoryInfo.TotalMemory = value
			case "MemAvailable":
				memoryInfo.AvailableMemory = value
			case "MemFree":
				memoryInfo.FreeMemory = value
			case "Cached":
				memoryInfo.Cached = value
			case "Buffers":
				memoryInfo.Buffers = value
			}
		}
	}
	
	// 计算已使用内存
	memoryInfo.UsedMemory = memoryInfo.TotalMemory - memoryInfo.AvailableMemory
	
	// 计算使用百分比
	if memoryInfo.TotalMemory > 0 {
		memoryInfo.UsagePercent = float64(memoryInfo.UsedMemory) / float64(memoryInfo.TotalMemory) * 100
	}
	
	jsonData, err := json.Marshal(memoryInfo)
	if err != nil {
		return "", -1, err
	}
	
	return string(jsonData), 0, nil
}

// executeCPUInfo 获取CPU信息
func (s *Service) executeCPUInfo(command Command) (string, int, error) {
	cpuInfo := CPUInfo{}
	
	// 获取CPU架构
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "getprop", "ro.product.cpu.abi")
	if output, err := cmd.Output(); err == nil {
		cpuInfo.Architecture = strings.TrimSpace(string(output))
	}
	
	// 获取CPU核心数
	cmd = exec.Command("adb", "-s", s.deviceSerial, "shell", "cat", "/proc/cpuinfo")
	if output, err := cmd.Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		processorCount := 0
		for _, line := range lines {
			if strings.Contains(line, "processor") {
				processorCount++
			}
		}
		cpuInfo.Cores = processorCount
	}
	
	// 获取CPU使用率（简单实现）
	cmd = exec.Command("adb", "-s", s.deviceSerial, "shell", "top", "-n", "1")
	if output, err := cmd.Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "CPU:") {
				// 解析CPU使用率行
				fields := strings.Fields(line)
				for i, field := range fields {
					if strings.Contains(field, "%") && i > 0 {
						if usage, parseErr := fmt.Sscanf(field, "%f%%", &cpuInfo.Usage); parseErr == nil {
							break
						}
					}
				}
				break
			}
		}
	}
	
	jsonData, err := json.Marshal(cpuInfo)
	if err != nil {
		return "", -1, err
	}
	
	return string(jsonData), 0, nil
}

// 调试功能方法

// executeLogcat 获取Logcat日志
func (s *Service) executeLogcat(command Command) (string, int, error) {
	if !s.config.EnableLogcatCapture {
		return "", -1, fmt.Errorf("Logcat捕获功能未启用")
	}
	
	args := []string{"-s", s.deviceSerial, "logcat"}
	
	// 设置日志级别
	if level, exists := command.Parameters["level"]; exists {
		args = append(args, "*:"+fmt.Sprintf("%v", level))
	}
	
	// 设置标签过滤
	if tag, exists := command.Parameters["tag"]; exists {
		args = append(args, fmt.Sprintf("%v:V", tag))
	}
	
	// 设置行数限制
	if lines, exists := command.Parameters["lines"]; exists {
		args = append(args, "-t", fmt.Sprintf("%v", lines))
	} else {
		args = append(args, "-t", "100") // 默认100行
	}
	
	cmd := exec.Command("adb", args...)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeDmesg 获取内核日志
func (s *Service) executeDmesg(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "dmesg")
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executePs 获取进程列表
func (s *Service) executePs(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "ps")
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeTop 获取系统资源使用情况
func (s *Service) executeTop(command Command) (string, int, error) {
	lines := "10"
	if l, exists := command.Parameters["lines"]; exists {
		lines = fmt.Sprintf("%v", l)
	}
	
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "top", "-n", "1", "-m", lines)
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// executeNetstat 获取网络连接状态
func (s *Service) executeNetstat(command Command) (string, int, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "netstat")
	output, err := cmd.Output()
	
	return string(output), 0, err
}

// 公共API方法

// ExecuteCommand 执行命令（同步）
func (s *Service) ExecuteCommand(command Command) (CommandResponse, error) {
	if !s.isRunning {
		return CommandResponse{}, fmt.Errorf("设备控制服务未运行")
	}
	
	// 设置默认超时
	if command.Timeout == 0 {
		command.Timeout = time.Duration(s.config.CommandTimeout) * time.Second
	}
	
	// 设置命令ID
	if command.ID == "" {
		command.ID = fmt.Sprintf("cmd_%d", time.Now().UnixNano())
	}
	
	command.Timestamp = time.Now()
	
	// 执行命令
	s.executeCommand(command)
	
	// 等待响应
	timeout := time.After(command.Timeout + 5*time.Second)
	for {
		select {
		case response := <-s.responseStream:
			if response.CommandID == command.ID {
				return response, nil
			}
		case <-timeout:
			return CommandResponse{}, fmt.Errorf("命令执行超时")
		case <-s.ctx.Done():
			return CommandResponse{}, fmt.Errorf("服务已停止")
		}
	}
}

// ExecuteCommandAsync 执行命令（异步）
func (s *Service) ExecuteCommandAsync(command Command) error {
	if !s.isRunning {
		return fmt.Errorf("设备控制服务未运行")
	}
	
	// 设置默认超时
	if command.Timeout == 0 {
		command.Timeout = time.Duration(s.config.CommandTimeout) * time.Second
	}
	
	// 设置命令ID
	if command.ID == "" {
		command.ID = fmt.Sprintf("cmd_%d", time.Now().UnixNano())
	}
	
	command.Timestamp = time.Now()
	
	// 添加到队列
	select {
	case s.commandQueue <- command:
		return nil
	default:
		return fmt.Errorf("命令队列已满")
	}
}

// SetCommandResultCallback 设置命令结果回调
func (s *Service) SetCommandResultCallback(callback func(CommandResponse)) {
	s.onCommandResult = callback
}

// SetErrorCallback 设置错误回调
func (s *Service) SetErrorCallback(callback func(error)) {
	s.onError = callback
}

// SetStoppedCallback 设置停止回调
func (s *Service) SetStoppedCallback(callback func()) {
	s.onStopped = callback
}

// GetResponseStream 获取响应流通道
func (s *Service) GetResponseStream() <-chan CommandResponse {
	return s.responseStream
}