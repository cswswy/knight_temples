package scrcpy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// Service Scrcpy视频流服务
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
	
	// 流管理
	videoStream chan []byte
	statsStream chan StreamStats
	
	// 事件回调
	onFrame    func([]byte)
	onStats    func(StreamStats)
	onError    func(error)
	onStopped  func()
	
	// 统计信息
	stats      StreamStats
	startTime  time.Time
	frameCount int64
	byteCount  int64
}

// Config Scrcpy配置
type Config struct {
	// 视频配置
	VideoResolution string `json:"video_resolution"` // 如 "1280x720"
	VideoBitrate    int    `json:"video_bitrate"`    // kbps
	VideoCodec      string `json:"video_codec"`      // h264, h265
	VideoFPS        int    `json:"video_fps"`        // 帧率
	
	// 音频配置（可选）
	EnableAudio     bool   `json:"enable_audio"`
	AudioBitrate    int    `json:"audio_bitrate"`
	AudioCodec      string `json:"audio_codec"`
	AudioSampleRate int    `json:"audio_sample_rate"`
	
	// 显示配置
	StayAwake       bool   `json:"stay_awake"`       // 保持屏幕常亮
	TurnScreenOff   bool   `json:"turn_screen_off"`  // 关闭设备屏幕
	ShowTouches     bool   `json:"show_touches"`     // 显示触摸点
	
	// 控制配置
	DisableScreensaver bool `json:"disable_screensaver"`
	PowerOffOnClose    bool `json:"power_off_on_close"`
	
	// 性能配置
	BufferSize      int `json:"buffer_size"`      // 缓冲区大小
	DisplayBuffer   int `json:"display_buffer"`   // 显示缓冲
	PushTarget      int `json:"push_target"`      // 推送目标延迟(ms)
	
	// 高级配置
	MaxSize         int    `json:"max_size"`         // 最大尺寸
	CropArea        string `json:"crop_area"`        // 裁剪区域 "width:height:x:y"
	RecordFormat    string `json:"record_format"`    // 录制格式
	ForwardAllClicks bool  `json:"forward_all_clicks"` // 转发所有点击
	
	// Root增强功能
	UseRootAccess   bool   `json:"use_root_access"`   // 使用Root权限
	DirectFramebuffer bool `json:"direct_framebuffer"` // 直接访问framebuffer
	HardwareAccel   bool   `json:"hardware_accel"`    // 硬件加速
}

// StreamStats 流统计信息
type StreamStats struct {
	IsRunning      bool          `json:"is_running"`
	Uptime         time.Duration `json:"uptime"`
	FrameCount     int64         `json:"frame_count"`
	ByteCount      int64         `json:"byte_count"`
	CurrentFPS     float64       `json:"current_fps"`
	AverageFPS     float64       `json:"average_fps"`
	Bitrate        float64       `json:"bitrate"`        // bps
	Resolution     string        `json:"resolution"`
	LastFrameTime  time.Time     `json:"last_frame_time"`
	DropFrames     int64         `json:"drop_frames"`
	ErrorCount     int64         `json:"error_count"`
	LatencyMS      int64         `json:"latency_ms"`
}

// DefaultConfig 默认配置
func DefaultConfig() Config {
	return Config{
		VideoResolution:    "1280x720",
		VideoBitrate:       8000, // 8Mbps
		VideoCodec:         "h264",
		VideoFPS:           30,
		EnableAudio:        false,
		AudioBitrate:       128,
		AudioCodec:         "aac",
		AudioSampleRate:    44100,
		StayAwake:          true,
		TurnScreenOff:      false,
		ShowTouches:        false,
		DisableScreensaver: true,
		PowerOffOnClose:    false,
		BufferSize:         64 * 1024, // 64KB
		DisplayBuffer:      50,
		PushTarget:         100,
		MaxSize:            1920,
		ForwardAllClicks:   true,
		UseRootAccess:      true,
		DirectFramebuffer:  true,
		HardwareAccel:      true,
	}
}

// NewService 创建Scrcpy服务
func NewService(deviceSerial string, config Config, logger *zap.Logger) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Service{
		deviceSerial: deviceSerial,
		config:       config,
		logger:       logger,
		ctx:          ctx,
		cancel:       cancel,
		videoStream:  make(chan []byte, 100),
		statsStream:  make(chan StreamStats, 10),
		stats: StreamStats{
			Resolution: config.VideoResolution,
		},
	}
}

// Start 启动Scrcpy服务
func (s *Service) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if s.isRunning {
		return fmt.Errorf("Scrcpy服务已在运行中")
	}
	
	// 构建scrcpy命令
	args, err := s.buildScrcpyArgs()
	if err != nil {
		return fmt.Errorf("构建scrcpy命令失败: %w", err)
	}
	
	// 创建命令
	s.cmd = exec.CommandContext(s.ctx, "scrcpy", args...)
	
	// 设置环境变量
	s.cmd.Env = append(s.cmd.Env, fmt.Sprintf("ANDROID_SERIAL=%s", s.deviceSerial))
	
	// 获取stdout用于视频流
	stdout, err := s.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("获取stdout失败: %w", err)
	}
	
	// 获取stderr用于错误信息
	stderr, err := s.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("获取stderr失败: %w", err)
	}
	
	// 启动进程
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("启动scrcpy进程失败: %w", err)
	}
	
	s.isRunning = true
	s.startTime = time.Now()
	s.frameCount = 0
	s.byteCount = 0
	
	s.logger.Info("Scrcpy服务启动成功",
		zap.String("device", s.deviceSerial),
		zap.String("resolution", s.config.VideoResolution),
		zap.Int("bitrate", s.config.VideoBitrate),
	)
	
	// 启动数据处理goroutine
	go s.handleVideoStream(stdout)
	go s.handleErrorStream(stderr)
	go s.monitorProcess()
	go s.updateStats()
	
	return nil
}

// Stop 停止Scrcpy服务
func (s *Service) Stop() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if !s.isRunning {
		return fmt.Errorf("Scrcpy服务未运行")
	}
	
	s.logger.Info("正在停止Scrcpy服务", zap.String("device", s.deviceSerial))
	
	// 取消上下文
	s.cancel()
	
	// 终止进程
	if s.cmd != nil && s.cmd.Process != nil {
		if err := s.cmd.Process.Kill(); err != nil {
			s.logger.Warn("终止scrcpy进程失败", zap.Error(err))
		}
	}
	
	// 等待进程结束
	if s.cmd != nil {
		s.cmd.Wait()
	}
	
	s.isRunning = false
	
	// 关闭通道
	close(s.videoStream)
	close(s.statsStream)
	
	s.logger.Info("Scrcpy服务已停止", zap.String("device", s.deviceSerial))
	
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
func (s *Service) GetStats() StreamStats {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	stats := s.stats
	if s.isRunning {
		stats.Uptime = time.Since(s.startTime)
		stats.IsRunning = true
		
		// 计算平均FPS
		if stats.Uptime.Seconds() > 0 {
			stats.AverageFPS = float64(s.frameCount) / stats.Uptime.Seconds()
		}
		
		// 计算比特率
		if stats.Uptime.Seconds() > 0 {
			stats.Bitrate = float64(s.byteCount*8) / stats.Uptime.Seconds()
		}
	}
	
	return stats
}

// SetFrameCallback 设置视频帧回调
func (s *Service) SetFrameCallback(callback func([]byte)) {
	s.onFrame = callback
}

// SetStatsCallback 设置统计信息回调
func (s *Service) SetStatsCallback(callback func(StreamStats)) {
	s.onStats = callback
}

// SetErrorCallback 设置错误回调
func (s *Service) SetErrorCallback(callback func(error)) {
	s.onError = callback
}

// SetStoppedCallback 设置停止回调
func (s *Service) SetStoppedCallback(callback func()) {
	s.onStopped = callback
}

// UpdateConfig 更新配置
func (s *Service) UpdateConfig(config Config) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	if s.isRunning {
		return fmt.Errorf("无法在运行时更新配置，请先停止服务")
	}
	
	s.config = config
	s.stats.Resolution = config.VideoResolution
	
	s.logger.Info("Scrcpy配置已更新",
		zap.String("device", s.deviceSerial),
		zap.Any("config", config),
	)
	
	return nil
}

// buildScrcpyArgs 构建scrcpy命令行参数
func (s *Service) buildScrcpyArgs() ([]string, error) {
	args := []string{}
	
	// 设备序列号
	args = append(args, "-s", s.deviceSerial)
	
	// 视频配置
	if s.config.VideoResolution != "" {
		args = append(args, "--max-size", s.config.VideoResolution)
	}
	
	if s.config.VideoBitrate > 0 {
		args = append(args, "--bit-rate", fmt.Sprintf("%dk", s.config.VideoBitrate))
	}
	
	if s.config.VideoFPS > 0 {
		args = append(args, "--max-fps", fmt.Sprintf("%d", s.config.VideoFPS))
	}
	
	if s.config.VideoCodec != "" {
		args = append(args, "--video-codec", s.config.VideoCodec)
	}
	
	// 音频配置
	if s.config.EnableAudio {
		args = append(args, "--audio-bit-rate", fmt.Sprintf("%dk", s.config.AudioBitrate))
		if s.config.AudioCodec != "" {
			args = append(args, "--audio-codec", s.config.AudioCodec)
		}
	} else {
		args = append(args, "--no-audio")
	}
	
	// 显示配置
	if s.config.StayAwake {
		args = append(args, "--stay-awake")
	}
	
	if s.config.TurnScreenOff {
		args = append(args, "--turn-screen-off")
	}
	
	if s.config.ShowTouches {
		args = append(args, "--show-touches")
	}
	
	if s.config.DisableScreensaver {
		args = append(args, "--disable-screensaver")
	}
	
	if s.config.PowerOffOnClose {
		args = append(args, "--power-off-on-close")
	}
	
	// 性能配置
	if s.config.BufferSize > 0 {
		args = append(args, "--display-buffer", fmt.Sprintf("%d", s.config.BufferSize))
	}
	
	if s.config.PushTarget > 0 {
		args = append(args, "--push-target", fmt.Sprintf("%d", s.config.PushTarget))
	}
	
	// 高级配置
	if s.config.MaxSize > 0 {
		args = append(args, "--max-size", fmt.Sprintf("%d", s.config.MaxSize))
	}
	
	if s.config.CropArea != "" {
		args = append(args, "--crop", s.config.CropArea)
	}
	
	if s.config.ForwardAllClicks {
		args = append(args, "--forward-all-clicks")
	}
	
	// Root增强功能
	if s.config.UseRootAccess {
		args = append(args, "--prefer-text")
	}
	
	if s.config.HardwareAccel {
		args = append(args, "--render-driver", "d3d11")
	}
	
	// 输出到stdout
	args = append(args, "--no-display", "--record", "-")
	
	return args, nil
}

// handleVideoStream 处理视频流数据
func (s *Service) handleVideoStream(stdout io.ReadCloser) {
	defer stdout.Close()
	
	buffer := make([]byte, s.config.BufferSize)
	frameBuffer := make([]byte, 0)
	
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			n, err := stdout.Read(buffer)
			if err != nil {
				if err != io.EOF {
					s.logger.Error("读取视频流失败", zap.Error(err))
					if s.onError != nil {
						s.onError(err)
					}
				}
				return
			}
			
			if n > 0 {
				// 累积字节数统计
				atomic.AddInt64(&s.byteCount, int64(n))
				
				// 将数据追加到帧缓冲区
				frameBuffer = append(frameBuffer, buffer[:n]...)
				
				// 检查是否有完整的帧
				frames := s.parseFrames(frameBuffer)
				for _, frame := range frames {
					// 更新帧计数
					atomic.AddInt64(&s.frameCount, 1)
					
					// 更新最后帧时间
					s.mutex.Lock()
					s.stats.LastFrameTime = time.Now()
					s.mutex.Unlock()
					
					// 发送帧数据
					select {
					case s.videoStream <- frame:
					default:
						// 如果通道满了，丢弃帧
						atomic.AddInt64(&s.stats.DropFrames, 1)
					}
					
					// 调用帧回调
					if s.onFrame != nil {
						s.onFrame(frame)
					}
				}
				
				// 清理已处理的数据
				if len(frames) > 0 {
					frameBuffer = frameBuffer[s.getProcessedBytes(frames):]
				}
			}
		}
	}
}

// handleErrorStream 处理错误流
func (s *Service) handleErrorStream(stderr io.ReadCloser) {
	defer stderr.Close()
	
	scanner := bufio.NewScanner(stderr)
	for scanner.Scan() {
		select {
		case <-s.ctx.Done():
			return
		default:
			line := scanner.Text()
			s.logger.Debug("Scrcpy stderr", 
				zap.String("device", s.deviceSerial),
				zap.String("message", line),
			)
			
			// 检查是否为错误信息
			if strings.Contains(line, "ERROR") || strings.Contains(line, "WARN") {
				atomic.AddInt64(&s.stats.ErrorCount, 1)
				
				if s.onError != nil {
					s.onError(fmt.Errorf("scrcpy: %s", line))
				}
			}
		}
	}
	
	if err := scanner.Err(); err != nil {
		s.logger.Error("读取错误流失败", zap.Error(err))
	}
}

// monitorProcess 监控进程状态
func (s *Service) monitorProcess() {
	if s.cmd == nil {
		return
	}
	
	// 等待进程结束
	err := s.cmd.Wait()
	
	s.mutex.Lock()
	s.isRunning = false
	s.mutex.Unlock()
	
	if err != nil {
		s.logger.Error("Scrcpy进程异常退出",
			zap.String("device", s.deviceSerial),
			zap.Error(err),
		)
		
		if s.onError != nil {
			s.onError(fmt.Errorf("scrcpy进程异常退出: %w", err))
		}
	} else {
		s.logger.Info("Scrcpy进程正常退出", zap.String("device", s.deviceSerial))
	}
	
	// 调用停止回调
	if s.onStopped != nil {
		s.onStopped()
	}
}

// updateStats 更新统计信息
func (s *Service) updateStats() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	
	lastFrameCount := int64(0)
	lastTime := time.Now()
	
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			currentFrameCount := atomic.LoadInt64(&s.frameCount)
			currentTime := time.Now()
			
			// 计算当前FPS
			framesDiff := currentFrameCount - lastFrameCount
			timeDiff := currentTime.Sub(lastTime).Seconds()
			
			s.mutex.Lock()
			if timeDiff > 0 {
				s.stats.CurrentFPS = float64(framesDiff) / timeDiff
			}
			
			// 计算延迟
			if !s.stats.LastFrameTime.IsZero() {
				latency := time.Since(s.stats.LastFrameTime)
				s.stats.LatencyMS = latency.Milliseconds()
			}
			s.mutex.Unlock()
			
			// 发送统计信息
			stats := s.GetStats()
			select {
			case s.statsStream <- stats:
			default:
				// 如果通道满了，跳过这次统计
			}
			
			// 调用统计回调
			if s.onStats != nil {
				s.onStats(stats)
			}
			
			lastFrameCount = currentFrameCount
			lastTime = currentTime
		}
	}
}

// parseFrames 解析视频帧（简化实现，实际需要根据codec解析）
func (s *Service) parseFrames(data []byte) [][]byte {
	// 这是一个简化的实现，实际需要根据视频编码格式进行帧分离
	// 对于H.264，需要查找NAL单元边界
	// 这里假设每个读取的数据块都是一个完整的帧
	
	if len(data) == 0 {
		return nil
	}
	
	// 简单起见，将整个数据作为一帧返回
	// 实际实现需要更复杂的帧边界检测
	frames := make([][]byte, 1)
	frames[0] = make([]byte, len(data))
	copy(frames[0], data)
	
	return frames
}

// getProcessedBytes 获取已处理的字节数
func (s *Service) getProcessedBytes(frames [][]byte) int {
	total := 0
	for _, frame := range frames {
		total += len(frame)
	}
	return total
}

// GetVideoStream 获取视频流通道
func (s *Service) GetVideoStream() <-chan []byte {
	return s.videoStream
}

// GetStatsStream 获取统计信息流通道
func (s *Service) GetStatsStream() <-chan StreamStats {
	return s.statsStream
}