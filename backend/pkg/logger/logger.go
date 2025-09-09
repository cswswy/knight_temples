package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var globalLogger *zap.Logger

// LogConfig 日志配置
type LogConfig struct {
	Level      string `json:"level"`      // 日志级别
	Format     string `json:"format"`     // 日志格式 (json/console)
	Output     string `json:"output"`     // 输出目标 (stdout/file/both)
	Filename   string `json:"filename"`   // 日志文件名
	MaxSize    int    `json:"maxSize"`    // 单个日志文件最大大小 (MB)
	MaxAge     int    `json:"maxAge"`     // 日志文件保留天数
	MaxBackups int    `json:"maxBackups"` // 最多保留的日志文件数
	Compress   bool   `json:"compress"`   // 是否压缩日志文件
}

// InitLogger 初始化日志系统
func InitLogger(config LogConfig) error {
	if config.Level == "" {
		config.Level = "info"
	}
	if config.Format == "" {
		config.Format = "json"
	}
	if config.Output == "" {
		config.Output = "stdout"
	}

	// 解析日志级别
	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		return fmt.Errorf("无效的日志级别: %s", config.Level)
	}

	// 创建编码器配置
	var encoderConfig zapcore.EncoderConfig
	if config.Format == "json" {
		encoderConfig = zapcore.EncoderConfig{
			TimeKey:        "timestamp",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			FunctionKey:    "function",
			MessageKey:     "message",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		}
	} else {
		encoderConfig = zapcore.EncoderConfig{
			TimeKey:        "T",
			LevelKey:       "L",
			NameKey:        "N",
			CallerKey:      "C",
			FunctionKey:    zapcore.OmitKey,
			MessageKey:     "M",
			StacktraceKey:  "S",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.CapitalColorLevelEncoder,
			EncodeTime:     zapcore.RFC3339TimeEncoder,
			EncodeDuration: zapcore.StringDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		}
	}

	// 创建编码器
	var encoder zapcore.Encoder
	if config.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// 创建输出同步器
	var writeSyncer zapcore.WriteSyncer
	switch config.Output {
	case "stdout":
		writeSyncer = zapcore.AddSync(os.Stdout)
	case "file":
		if config.Filename == "" {
			config.Filename = fmt.Sprintf("logs/android-root-platform-%s.log", time.Now().Format("2006-01-02"))
		}
		
		// 确保日志目录存在
		if err := os.MkdirAll(filepath.Dir(config.Filename), 0755); err != nil {
			return fmt.Errorf("创建日志目录失败: %w", err)
		}

		fileWriter := &lumberjack.Logger{
			Filename:   config.Filename,
			MaxSize:    getOrDefault(config.MaxSize, 100),    // 100MB
			MaxAge:     getOrDefault(config.MaxAge, 30),      // 30天
			MaxBackups: getOrDefault(config.MaxBackups, 10),  // 10个备份
			Compress:   config.Compress,
		}
		writeSyncer = zapcore.AddSync(fileWriter)
	case "both":
		if config.Filename == "" {
			config.Filename = fmt.Sprintf("logs/android-root-platform-%s.log", time.Now().Format("2006-01-02"))
		}
		
		// 确保日志目录存在
		if err := os.MkdirAll(filepath.Dir(config.Filename), 0755); err != nil {
			return fmt.Errorf("创建日志目录失败: %w", err)
		}

		fileWriter := &lumberjack.Logger{
			Filename:   config.Filename,
			MaxSize:    getOrDefault(config.MaxSize, 100),
			MaxAge:     getOrDefault(config.MaxAge, 30),
			MaxBackups: getOrDefault(config.MaxBackups, 10),
			Compress:   config.Compress,
		}
		writeSyncer = zapcore.NewMultiWriteSyncer(
			zapcore.AddSync(os.Stdout),
			zapcore.AddSync(fileWriter),
		)
	default:
		writeSyncer = zapcore.AddSync(os.Stdout)
	}

	// 创建core
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// 创建logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	// 设置全局logger
	globalLogger = logger
	zap.ReplaceGlobals(logger)

	return nil
}

// GetLogger 获取全局logger
func GetLogger() *zap.Logger {
	if globalLogger == nil {
		// 如果没有初始化，使用默认配置
		if err := InitLogger(LogConfig{
			Level:  "info",
			Format: "console",
			Output: "stdout",
		}); err != nil {
			panic(fmt.Sprintf("初始化默认logger失败: %v", err))
		}
	}
	return globalLogger
}

// NewLogger 创建带有特定字段的logger
func NewLogger(fields ...zap.Field) *zap.Logger {
	return GetLogger().With(fields...)
}

// WithService 创建带有服务名称的logger
func WithService(service string) *zap.Logger {
	return GetLogger().With(zap.String("service", service))
}

// WithDevice 创建带有设备信息的logger
func WithDevice(deviceSerial string) *zap.Logger {
	return GetLogger().With(zap.String("device", deviceSerial))
}

// WithComponent 创建带有组件信息的logger
func WithComponent(component string) *zap.Logger {
	return GetLogger().With(zap.String("component", component))
}

// WithRequest 创建带有请求ID的logger
func WithRequest(requestID string) *zap.Logger {
	return GetLogger().With(zap.String("request_id", requestID))
}

// LogAndroidEvent 记录Android设备事件
func LogAndroidEvent(deviceSerial, eventType, message string, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("event_type", eventType),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "android_device"))
	logger.Info(message, allFields...)
}

// LogWebSocketEvent 记录WebSocket事件
func LogWebSocketEvent(deviceSerial, connectionID, eventType, message string, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("connection_id", connectionID),
		zap.String("event_type", eventType),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "websocket"))
	logger.Info(message, allFields...)
}

// LogWebRTCEvent 记录WebRTC事件
func LogWebRTCEvent(deviceSerial, sessionID, eventType, message string, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("session_id", sessionID),
		zap.String("event_type", eventType),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "webrtc"))
	logger.Info(message, allFields...)
}

// LogScrcpyEvent 记录Scrcpy事件
func LogScrcpyEvent(deviceSerial, eventType, message string, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("event_type", eventType),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "scrcpy"))
	logger.Info(message, allFields...)
}

// LogUIAutomatorEvent 记录UIAutomator事件
func LogUIAutomatorEvent(deviceSerial, eventType, message string, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("event_type", eventType),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "uiautomator"))
	logger.Info(message, allFields...)
}

// LogPerformanceMetrics 记录性能指标
func LogPerformanceMetrics(component, operation string, duration time.Duration, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("component", component),
		zap.String("operation", operation),
		zap.Duration("duration", duration),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "performance"))
	logger.Info("性能指标", allFields...)
}

// LogError 记录错误信息
func LogError(err error, message string, fields ...zap.Field) {
	logger := GetLogger()
	allFields := append(fields, zap.Error(err), zap.Time("timestamp", time.Now()))
	logger.Error(message, allFields...)
}

// LogRootOperation 记录Root权限操作
func LogRootOperation(deviceSerial, operation, command string, success bool, fields ...zap.Field) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("operation", operation),
		zap.String("command", command),
		zap.Bool("success", success),
		zap.Time("timestamp", time.Now()),
	)
	
	allFields := append(fields, zap.String("event", "root_operation"))
	
	if success {
		logger.Info("Root权限操作成功", allFields...)
	} else {
		logger.Warn("Root权限操作失败", allFields...)
	}
}

// LogVideoStreamStats 记录视频流统计信息
func LogVideoStreamStats(deviceSerial string, stats VideoStreamStats) {
	logger := GetLogger().With(
		zap.String("device", deviceSerial),
		zap.String("event", "video_stream_stats"),
		zap.Time("timestamp", time.Now()),
	)
	
	logger.Info("视频流统计",
		zap.Int("fps", stats.FPS),
		zap.Int("bitrate", stats.Bitrate),
		zap.Int64("total_frames", stats.TotalFrames),
		zap.Int64("dropped_frames", stats.DroppedFrames),
		zap.Duration("avg_latency", stats.AvgLatency),
		zap.Int64("total_bytes", stats.TotalBytes),
	)
}

// VideoStreamStats 视频流统计信息
type VideoStreamStats struct {
	FPS           int           `json:"fps"`
	Bitrate       int           `json:"bitrate"`
	TotalFrames   int64         `json:"total_frames"`
	DroppedFrames int64         `json:"dropped_frames"`
	AvgLatency    time.Duration `json:"avg_latency"`
	TotalBytes    int64         `json:"total_bytes"`
}

// Sync 同步日志缓冲区
func Sync() error {
	if globalLogger != nil {
		return globalLogger.Sync()
	}
	return nil
}

// Close 关闭logger
func Close() error {
	return Sync()
}

// getOrDefault 获取值或返回默认值
func getOrDefault(value, defaultValue int) int {
	if value == 0 {
		return defaultValue
	}
	return value
}