package uiautomator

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

// Service UIAutomator服务
type Service struct {
	deviceSerial string
	config       Config
	logger       *zap.Logger
	
	// 进程管理
	cmd        *exec.Cmd
	ctx        context.Context
	cancel     context.CancelFunc
	mutex      sync.RWMutex
	isRunning  bool
	
	// UI数据管理
	uiTreeStream    chan UITreeData
	actionStream    chan ActionResult
	
	// 事件回调
	onUITreeUpdated func(UITreeData)
	onActionResult  func(ActionResult)
	onError         func(error)
	onStopped       func()
	
	// 统计信息
	stats         ServiceStats
	startTime     time.Time
	actionCount   int64
	parseCount    int64
	errorCount    int64
}

// Config UIAutomator配置
type Config struct {
	// 基础配置
	Port            int    `json:"port"`             // UIAutomator服务端口
	Timeout         int    `json:"timeout"`          // 命令超时时间(秒)
	RetryCount      int    `json:"retry_count"`      // 重试次数
	
	// UI树解析配置
	AutoParseUI     bool   `json:"auto_parse_ui"`    // 自动解析UI树
	ParseInterval   int    `json:"parse_interval"`   // 解析间隔(毫秒)
	CompressUITree  bool   `json:"compress_ui_tree"` // 压缩UI树
	FilterNonVisible bool  `json:"filter_non_visible"` // 过滤不可见元素
	
	// 操作配置
	ClickDelay      int    `json:"click_delay"`      // 点击延迟(毫秒)
	SwipeDuration   int    `json:"swipe_duration"`   // 滑动持续时间(毫秒)
	InputDelay      int    `json:"input_delay"`      // 输入延迟(毫秒)
	WaitTimeout     int    `json:"wait_timeout"`     // 等待超时(秒)
	
	// Root增强功能
	UseRootAccess   bool   `json:"use_root_access"`   // 使用Root权限
	AccessSystemUI  bool   `json:"access_system_ui"`  // 访问系统UI
	BypassSecurity  bool   `json:"bypass_security"`   // 绕过安全限制
	DirectAccess    bool   `json:"direct_access"`     // 直接访问模式
	
	// 高级配置
	EnableScreenshot bool  `json:"enable_screenshot"` // 启用截图功能
	EnableGesture   bool   `json:"enable_gesture"`    // 启用手势操作
	EnableMultiTouch bool  `json:"enable_multi_touch"` // 启用多点触控
	MaxRetries      int    `json:"max_retries"`       // 最大重试次数
}

// UITreeData UI树数据
type UITreeData struct {
	Timestamp   time.Time   `json:"timestamp"`
	Hierarchy   UINode      `json:"hierarchy"`
	WindowInfo  WindowInfo  `json:"window_info"`
	DeviceInfo  DeviceInfo  `json:"device_info"`
	Compressed  bool        `json:"compressed"`
	Size        int         `json:"size"`
}

// UINode UI节点
type UINode struct {
	Index           int              `json:"index"`
	Text            string           `json:"text"`
	ResourceID      string           `json:"resource_id"`
	ClassName       string           `json:"class_name"`
	Package         string           `json:"package"`
	ContentDesc     string           `json:"content_desc"`
	Checkable       bool             `json:"checkable"`
	Checked         bool             `json:"checked"`
	Clickable       bool             `json:"clickable"`
	Enabled         bool             `json:"enabled"`
	Focusable       bool             `json:"focusable"`
	Focused         bool             `json:"focused"`
	Scrollable      bool             `json:"scrollable"`
	LongClickable   bool             `json:"long_clickable"`
	Password        bool             `json:"password"`
	Selected        bool             `json:"selected"`
	Visible         bool             `json:"visible"`
	Bounds          Bounds           `json:"bounds"`
	Children        []UINode         `json:"children,omitempty"`
	Attributes      map[string]interface{} `json:"attributes,omitempty"`
}

// Bounds 边界信息
type Bounds struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// WindowInfo 窗口信息
type WindowInfo struct {
	Width           int    `json:"width"`
	Height          int    `json:"height"`
	Density         float64 `json:"density"`
	Orientation     int    `json:"orientation"`
	CurrentPackage  string `json:"current_package"`
	CurrentActivity string `json:"current_activity"`
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	Serial      string `json:"serial"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	APILevel    int    `json:"api_level"`
	Resolution  string `json:"resolution"`
}

// ActionResult 操作结果
type ActionResult struct {
	ActionID    string                 `json:"action_id"`
	ActionType  ActionType             `json:"action_type"`
	Success     bool                   `json:"success"`
	Error       string                 `json:"error,omitempty"`
	Result      interface{}            `json:"result,omitempty"`
	Duration    time.Duration          `json:"duration"`
	Timestamp   time.Time              `json:"timestamp"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// ActionType 操作类型
type ActionType string

const (
	ActionClick      ActionType = "click"
	ActionLongClick  ActionType = "long_click"
	ActionSwipe      ActionType = "swipe"
	ActionInput      ActionType = "input"
	ActionKeyPress   ActionType = "key_press"
	ActionScroll     ActionType = "scroll"
	ActionDrag       ActionType = "drag"
	ActionWait       ActionType = "wait"
	ActionScreenshot ActionType = "screenshot"
	ActionGetUITree  ActionType = "get_ui_tree"
	ActionFindElement ActionType = "find_element"
)

// ServiceStats 服务统计信息
type ServiceStats struct {
	IsRunning        bool          `json:"is_running"`
	Uptime           time.Duration `json:"uptime"`
	ActionCount      int64         `json:"action_count"`
	ParseCount       int64         `json:"parse_count"`
	ErrorCount       int64         `json:"error_count"`
	SuccessRate      float64       `json:"success_rate"`
	AverageLatency   time.Duration `json:"average_latency"`
	LastParseTime    time.Time     `json:"last_parse_time"`
	UITreeSize       int           `json:"ui_tree_size"`
	CurrentPackage   string        `json:"current_package"`
	CurrentActivity  string        `json:"current_activity"`
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		Port:             7912,
		Timeout:          30,
		RetryCount:       3,
		AutoParseUI:      true,
		ParseInterval:    1000, // 1秒
		CompressUITree:   true,
		FilterNonVisible: true,
		ClickDelay:       100,
		SwipeDuration:    500,
		InputDelay:       50,
		WaitTimeout:      10,
		UseRootAccess:    true,
		AccessSystemUI:   true,
		BypassSecurity:   true,
		DirectAccess:     true,
		EnableScreenshot: true,
		EnableGesture:    true,
		EnableMultiTouch: true,
		MaxRetries:       5,
	}
}

// NewService 创建UIAutomator服务
func NewService(deviceSerial string, config Config, logger *zap.Logger) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Service{
		deviceSerial: deviceSerial,
		config:       config,
		logger:       logger,
		ctx:          ctx,
		cancel:       cancel,
		uiTreeStream: make(chan UITreeData, 10),
		actionStream: make(chan ActionResult, 50),
		stats: ServiceStats{
			CurrentPackage:  "unknown",
			CurrentActivity: "unknown",
		},
	}
}

// Start 启动UIAutomator服务
func (s *Service) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if s.isRunning {
		return fmt.Errorf("UIAutomator服务已在运行中")
	}
	
	// 首先安装UIAutomator APK（如果需要）
	if err := s.installUIAutomator(); err != nil {
		return fmt.Errorf("安装UIAutomator失败: %w", err)
	}
	
	// 启动UIAutomator服务
	if err := s.startUIAutomatorService(); err != nil {
		return fmt.Errorf("启动UIAutomator服务失败: %w", err)
	}
	
	s.isRunning = true
	s.startTime = time.Now()
	s.actionCount = 0
	s.parseCount = 0
	s.errorCount = 0
	
	s.logger.Info("UIAutomator服务启动成功",
		zap.String("device", s.deviceSerial),
		zap.Int("port", s.config.Port),
	)
	
	// 启动监控和数据处理
	go s.monitorService()
	if s.config.AutoParseUI {
		go s.autoParseUI()
	}
	
	return nil
}

// Stop 停止UIAutomator服务
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if !s.isRunning {
		return fmt.Errorf("UIAutomator服务未运行")
	}
	
	s.logger.Info("正在停止UIAutomator服务", zap.String("device", s.deviceSerial))
	
	// 取消上下文
	s.cancel()
	
	// 停止UIAutomator服务
	s.stopUIAutomatorService()
	
	// 终止进程
	if s.cmd != nil && s.cmd.Process != nil {
		if err := s.cmd.Process.Kill(); err != nil {
			s.logger.Warn("终止UIAutomator进程失败", zap.Error(err))
		}
	}
	
	s.isRunning = false
	
	// 关闭通道
	close(s.uiTreeStream)
	close(s.actionStream)
	
	s.logger.Info("UIAutomator服务已停止", zap.String("device", s.deviceSerial))
	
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
func (s *Service) GetStats() ServiceStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	stats := s.stats
	if s.isRunning {
		stats.Uptime = time.Since(s.startTime)
		stats.IsRunning = true
		stats.ActionCount = atomic.LoadInt64(&s.actionCount)
		stats.ParseCount = atomic.LoadInt64(&s.parseCount)
		stats.ErrorCount = atomic.LoadInt64(&s.errorCount)
		
		// 计算成功率
		totalActions := stats.ActionCount
		if totalActions > 0 {
			stats.SuccessRate = float64(totalActions-stats.ErrorCount) / float64(totalActions) * 100
		}
	}
	
	return stats
}

// installUIAutomator 安装UIAutomator APK
func (s *Service) installUIAutomator() error {
	// 检查是否已安装
	checkCmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "pm", "list", "packages", "com.github.uiautomator")
	output, err := checkCmd.Output()
	if err == nil && strings.Contains(string(output), "com.github.uiautomator") {
		s.logger.Debug("UIAutomator已安装", zap.String("device", s.deviceSerial))
		return nil
	}
	
	// 安装UIAutomator APK
	s.logger.Info("正在安装UIAutomator", zap.String("device", s.deviceSerial))
	
	installCmd := exec.Command("adb", "-s", s.deviceSerial, "install", "-r", "-t", "/path/to/uiautomator.apk")
	if err := installCmd.Run(); err != nil {
		return fmt.Errorf("安装UIAutomator APK失败: %w", err)
	}
	
	// 安装测试APK
	testInstallCmd := exec.Command("adb", "-s", s.deviceSerial, "install", "-r", "-t", "/path/to/uiautomator-test.apk")
	if err := testInstallCmd.Run(); err != nil {
		return fmt.Errorf("安装UIAutomator测试APK失败: %w", err)
	}
	
	s.logger.Info("UIAutomator安装完成", zap.String("device", s.deviceSerial))
	return nil
}

// startUIAutomatorService 启动UIAutomator服务
func (s *Service) startUIAutomatorService() error {
	// 端口转发
	forwardCmd := exec.Command("adb", "-s", s.deviceSerial, "forward", 
		fmt.Sprintf("tcp:%d", s.config.Port), fmt.Sprintf("tcp:%d", s.config.Port))
	if err := forwardCmd.Run(); err != nil {
		return fmt.Errorf("端口转发失败: %w", err)
	}
	
	// 启动UIAutomator服务
	args := []string{"-s", s.deviceSerial, "shell"}
	
	if s.config.UseRootAccess {
		args = append(args, "su", "-c")
		args = append(args, fmt.Sprintf("'am instrument -w -e debug false -e class com.github.uiautomator2.stub.Stub com.github.uiautomator.test/android.support.test.runner.AndroidJUnitRunner'"))
	} else {
		args = append(args, "am", "instrument", "-w", "-e", "debug", "false", 
			"-e", "class", "com.github.uiautomator2.stub.Stub",
			"com.github.uiautomator.test/android.support.test.runner.AndroidJUnitRunner")
	}
	
	s.cmd = exec.CommandContext(s.ctx, "adb", args...)
	
	// 获取输出流
	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("获取stdout失败: %w", err)
	}
	
	stderr, err := s.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("获取stderr失败: %w", err)
	}
	
	// 启动进程
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("启动UIAutomator进程失败: %w", err)
	}
	
	// 启动输出处理
	go s.handleOutput(stdout)
	go s.handleErrors(stderr)
	
	// 等待服务就绪
	if err := s.waitForService(); err != nil {
		return fmt.Errorf("等待UIAutomator服务就绪失败: %w", err)
	}
	
	return nil
}

// stopUIAutomatorService 停止UIAutomator服务
func (s *Service) stopUIAutomatorService() {
	// 停止服务
	stopCmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "am", "force-stop", "com.github.uiautomator")
	stopCmd.Run()
	
	// 移除端口转发
	forwardCmd := exec.Command("adb", "-s", s.deviceSerial, "forward", "--remove", fmt.Sprintf("tcp:%d", s.config.Port))
	forwardCmd.Run()
}

// waitForService 等待服务就绪
func (s *Service) waitForService() error {
	timeout := time.After(time.Duration(s.config.Timeout) * time.Second)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-timeout:
			return fmt.Errorf("等待UIAutomator服务超时")
		case <-ticker.C:
			if s.checkServiceHealth() {
				return nil
			}
		}
	}
}

// checkServiceHealth 检查服务健康状态
func (s *Service) checkServiceHealth() bool {
	// 尝试获取设备信息来检查服务是否正常
	_, err := s.getDeviceInfo()
	return err == nil
}

// handleOutput 处理标准输出
func (s *Service) handleOutput(stdout io.ReadCloser) {
	defer stdout.Close()
	
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		select {
		case <-s.ctx.Done():
			return
		default:
			line := scanner.Text()
			s.logger.Debug("UIAutomator输出", 
				zap.String("device", s.deviceSerial),
				zap.String("output", line),
			)
			
			// 尝试解析UI树数据
			if strings.Contains(line, "UI_TREE:") {
				s.parseUITreeOutput(line)
			}
			
			// 尝试解析操作结果
			if strings.Contains(line, "ACTION_RESULT:") {
				s.parseActionResult(line)
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		s.logger.Error("读取标准输出失败", zap.Error(err))
	}
}

// handleErrors 处理错误输出
func (s *Service) handleErrors(stderr io.ReadCloser) {
	defer stderr.Close()
	
	scanner := bufio.NewScanner(stderr)
	for scanner.Scan() {
		select {
		case <-s.ctx.Done():
			return
		default:
			line := scanner.Text()
			s.logger.Warn("UIAutomator错误输出", 
				zap.String("device", s.deviceSerial),
				zap.String("error", line),
			)
			
			atomic.AddInt64(&s.errorCount, 1)
			
			if s.onError != nil {
				s.onError(fmt.Errorf("uiautomator: %s", line))
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		s.logger.Error("读取错误输出失败", zap.Error(err))
	}
}

// monitorService 监控服务状态
func (s *Service) monitorService() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			if !s.checkServiceHealth() {
				s.logger.Warn("UIAutomator服务健康检查失败", 
					zap.String("device", s.deviceSerial),
				)
				
				// 尝试重启服务
				if err := s.restartService(); err != nil {
					s.logger.Error("重启UIAutomator服务失败", 
						zap.String("device", s.deviceSerial),
						zap.Error(err),
					)
				}
			}
		}
	}
}

// autoParseUI 自动解析UI
func (s *Service) autoParseUI() {
	if !s.config.AutoParseUI {
		return
	}
	
	ticker := time.NewTicker(time.Duration(s.config.ParseInterval) * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			if err := s.GetUITree(); err != nil {
				s.logger.Debug("自动解析UI失败", 
					zap.String("device", s.deviceSerial),
					zap.Error(err),
				)
			}
		}
	}
}

// restartService 重启服务
func (s *Service) restartService() error {
	s.logger.Info("正在重启UIAutomator服务", zap.String("device", s.deviceSerial))
	
	// 停止当前服务
	s.stopUIAutomatorService()
	
	// 等待一段时间
	time.Sleep(2 * time.Second)
	
	// 重新启动服务
	return s.startUIAutomatorService()
}

// getDeviceInfo 获取设备信息
func (s *Service) getDeviceInfo() (DeviceInfo, error) {
	deviceInfo := DeviceInfo{
		Serial: s.deviceSerial,
	}
	
	// 获取设备品牌
	if brand, err := s.executeShellCommand("getprop ro.product.brand"); err == nil {
		deviceInfo.Brand = strings.TrimSpace(brand)
	}
	
	// 获取设备型号
	if model, err := s.executeShellCommand("getprop ro.product.model"); err == nil {
		deviceInfo.Model = strings.TrimSpace(model)
	}
	
	// 获取API级别
	if apiLevel, err := s.executeShellCommand("getprop ro.build.version.sdk"); err == nil {
		if level, parseErr := fmt.Sscanf(strings.TrimSpace(apiLevel), "%d", &deviceInfo.APILevel); parseErr == nil && level == 1 {
			// API级别解析成功
		}
	}
	
	// 获取屏幕分辨率
	if resolution, err := s.executeShellCommand("wm size"); err == nil {
		deviceInfo.Resolution = strings.TrimSpace(resolution)
	}
	
	return deviceInfo, nil
}

// executeShellCommand 执行Shell命令
func (s *Service) executeShellCommand(command string) (string, error) {
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", command)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

// parseUITreeOutput 解析UI树输出
func (s *Service) parseUITreeOutput(line string) {
	// 移除前缀
	jsonStr := strings.TrimPrefix(line, "UI_TREE:")
	
	var uiTreeData UITreeData
	if err := json.Unmarshal([]byte(jsonStr), &uiTreeData); err != nil {
		s.logger.Error("解析UI树数据失败", zap.Error(err))
		return
	}
	
	uiTreeData.Timestamp = time.Now()
	atomic.AddInt64(&s.parseCount, 1)
	
	// 发送到流
	select {
	case s.uiTreeStream <- uiTreeData:
	default:
		// 如果通道满了，丢弃旧数据
	}
	
	// 调用回调
	if s.onUITreeUpdated != nil {
		s.onUITreeUpdated(uiTreeData)
	}
}

// parseActionResult 解析操作结果
func (s *Service) parseActionResult(line string) {
	// 移除前缀
	jsonStr := strings.TrimPrefix(line, "ACTION_RESULT:")
	
	var actionResult ActionResult
	if err := json.Unmarshal([]byte(jsonStr), &actionResult); err != nil {
		s.logger.Error("解析操作结果失败", zap.Error(err))
		return
	}
	
	actionResult.Timestamp = time.Now()
	atomic.AddInt64(&s.actionCount, 1)
	
	// 发送到流
	select {
	case s.actionStream <- actionResult:
	default:
		// 如果通道满了，丢弃旧数据
	}
	
	// 调用回调
	if s.onActionResult != nil {
		s.onActionResult(actionResult)
	}
}

// UI操作方法

// Click 点击操作
func (s *Service) Click(x, y int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "click",
		"x":         x,
		"y":         y,
	}
	
	return s.executeAction(action)
}

// LongClick 长按操作
func (s *Service) LongClick(x, y int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "long_click",
		"x":         x,
		"y":         y,
	}
	
	return s.executeAction(action)
}

// Swipe 滑动操作
func (s *Service) Swipe(startX, startY, endX, endY int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "swipe",
		"start_x":   startX,
		"start_y":   startY,
		"end_x":     endX,
		"end_y":     endY,
		"duration":  s.config.SwipeDuration,
	}
	
	return s.executeAction(action)
}

// Input 输入文本
func (s *Service) Input(text string) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "input",
		"text":      text,
	}
	
	return s.executeAction(action)
}

// KeyPress 按键操作
func (s *Service) KeyPress(keyCode int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "key_press",
		"key_code":  keyCode,
	}
	
	return s.executeAction(action)
}

// Scroll 滚动操作
func (s *Service) Scroll(direction string, steps int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "scroll",
		"direction": direction,
		"steps":     steps,
	}
	
	return s.executeAction(action)
}

// Drag 拖拽操作
func (s *Service) Drag(startX, startY, endX, endY int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "drag",
		"start_x":   startX,
		"start_y":   startY,
		"end_x":     endX,
		"end_y":     endY,
		"duration":  s.config.SwipeDuration,
	}
	
	return s.executeAction(action)
}

// Wait 等待操作
func (s *Service) Wait(duration int) error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "wait",
		"duration":  duration,
	}
	
	return s.executeAction(action)
}

// Screenshot 截图操作
func (s *Service) Screenshot() ([]byte, error) {
	if !s.config.EnableScreenshot {
		return nil, fmt.Errorf("截图功能未启用")
	}
	
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "screenshot",
	}
	
	if err := s.executeAction(action); err != nil {
		return nil, err
	}
	
	// 这里应该等待结果并返回截图数据
	// 简化实现，直接调用adb命令
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", "screencap", "-p")
	return cmd.Output()
}

// GetUITree 获取UI树
func (s *Service) GetUITree() error {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "get_ui_tree",
	}
	
	return s.executeAction(action)
}

// FindElement 查找元素
func (s *Service) FindElement(selector map[string]interface{}) ([]UINode, error) {
	actionID := s.generateActionID()
	
	action := map[string]interface{}{
		"action_id": actionID,
		"action":    "find_element",
		"selector":  selector,
	}
	
	if err := s.executeAction(action); err != nil {
		return nil, err
	}
	
	// 这里应该等待结果并返回找到的元素
	// 简化实现，返回空结果
	return []UINode{}, nil
}

// executeAction 执行操作
func (s *Service) executeAction(action map[string]interface{}) error {
	if !s.isRunning {
		return fmt.Errorf("UIAutomator服务未运行")
	}
	
	// 将操作转换为JSON
	actionJSON, err := json.Marshal(action)
	if err != nil {
		return fmt.Errorf("序列化操作失败: %w", err)
	}
	
	// 发送操作命令到UIAutomator服务
	cmd := exec.Command("adb", "-s", s.deviceSerial, "shell", 
		fmt.Sprintf("echo '%s' | nc localhost %d", string(actionJSON), s.config.Port))
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("发送操作命令失败: %w", err)
	}
	
	return nil
}

// generateActionID 生成操作ID
func (s *Service) generateActionID() string {
	return fmt.Sprintf("action_%d_%d", time.Now().UnixNano(), atomic.AddInt64(&s.actionCount, 1))
}

// 设置回调函数

// SetUITreeUpdatedCallback 设置UI树更新回调
func (s *Service) SetUITreeUpdatedCallback(callback func(UITreeData)) {
	s.onUITreeUpdated = callback
}

// SetActionResultCallback 设置操作结果回调
func (s *Service) SetActionResultCallback(callback func(ActionResult)) {
	s.onActionResult = callback
}

// SetErrorCallback 设置错误回调
func (s *Service) SetErrorCallback(callback func(error)) {
	s.onError = callback
}

// SetStoppedCallback 设置停止回调
func (s *Service) SetStoppedCallback(callback func()) {
	s.onStopped = callback
}

// 获取流通道

// GetUITreeStream 获取UI树数据流
func (s *Service) GetUITreeStream() <-chan UITreeData {
	return s.uiTreeStream
}

// GetActionStream 获取操作结果流
func (s *Service) GetActionStream() <-chan ActionResult {
	return s.actionStream
}