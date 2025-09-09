package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Config 应用配置结构
type Config struct {
	// 应用基础配置
	App AppConfig `mapstructure:"app"`
	
	// 数据库配置
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	
	// 服务端口配置
	Services ServicesConfig `mapstructure:"services"`
	
	// WebSocket和WebRTC配置
	WebSocket WebSocketConfig `mapstructure:"websocket"`
	WebRTC    WebRTCConfig    `mapstructure:"webrtc"`
	
	// Android设备配置
	Android AndroidConfig `mapstructure:"android"`
	
	// Scrcpy配置
	Scrcpy ScrcpyConfig `mapstructure:"scrcpy"`
	
	// UiAutomator2配置
	UiAutomator2 UiAutomator2Config `mapstructure:"uiautomator2"`
	
	// 日志配置
	Log LogConfig `mapstructure:"log"`
	
	// 安全配置
	Security SecurityConfig `mapstructure:"security"`
	
	// 性能配置
	Performance PerformanceConfig `mapstructure:"performance"`
	
	// 存储配置
	Storage StorageConfig `mapstructure:"storage"`
	
	// 监控配置
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
}

// AppConfig 应用基础配置
type AppConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Env     string `mapstructure:"env"`
	Debug   bool   `mapstructure:"debug"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	URL             string        `mapstructure:"url"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	LogLevel        string        `mapstructure:"log_level"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	URL      string `mapstructure:"url"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// ServicesConfig 微服务端口配置
type ServicesConfig struct {
	UnifiedConnectionManager int `mapstructure:"unified_connection_manager_port"`
	APIGateway               int `mapstructure:"api_gateway_port"`
	AndroidDeviceManager     int `mapstructure:"android_device_manager_port"`
	ScrcpyVideoStream        int `mapstructure:"scrcpy_video_stream_port"`
	UiAutomator2UIParser     int `mapstructure:"uiautomator2_ui_parser_port"`
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	Port              int           `mapstructure:"port"`
	HeartbeatInterval time.Duration `mapstructure:"heartbeat_interval"`
	ReadTimeout       time.Duration `mapstructure:"read_timeout"`
	WriteTimeout      time.Duration `mapstructure:"write_timeout"`
	BufferSize        int           `mapstructure:"buffer_size"`
}

// WebRTCConfig WebRTC配置
type WebRTCConfig struct {
	STUNServers []string      `mapstructure:"stun_servers"`
	ICETimeout  time.Duration `mapstructure:"ice_timeout"`
	VideoCodec  string        `mapstructure:"video_codec"`
	AudioCodec  string        `mapstructure:"audio_codec"`
}

// AndroidConfig Android设备配置
type AndroidConfig struct {
	ADBServerHost         string        `mapstructure:"adb_server_host"`
	ADBServerPort         int           `mapstructure:"adb_server_port"`
	DiscoveryEnabled      bool          `mapstructure:"discovery_enabled"`
	RootDetectionEnabled  bool          `mapstructure:"root_detection_enabled"`
	DeviceConnectionTimeout time.Duration `mapstructure:"device_connection_timeout"`
	MaxConcurrentDevices  int           `mapstructure:"max_concurrent_devices"`
}

// ScrcpyConfig Scrcpy视频流配置
type ScrcpyConfig struct {
	VideoCodec     string `mapstructure:"video_codec"`
	VideoBitrate   int    `mapstructure:"video_bitrate"`
	VideoFPS       int    `mapstructure:"video_fps"`
	VideoResolution string `mapstructure:"video_resolution"`
	ServerPath     string `mapstructure:"server_path"`
	EnableControl  bool   `mapstructure:"enable_control"`
}

// UiAutomator2Config UiAutomator2配置
type UiAutomator2Config struct {
	APKPath         string        `mapstructure:"apk_path"`
	ServerPortRange string        `mapstructure:"server_port_range"`
	UITreeCacheTTL  time.Duration `mapstructure:"ui_tree_cache_ttl"`
	MaxDepth        int           `mapstructure:"max_depth"`
	IncludeSystemUI bool          `mapstructure:"include_system_ui"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	JWTSecret    string   `mapstructure:"jwt_secret"`
	JWTExpiresIn string   `mapstructure:"jwt_expires_in"`
	CORSOrigins  []string `mapstructure:"cors_origins"`
}

// PerformanceConfig 性能配置
type PerformanceConfig struct {
	ConnectionPoolSize int           `mapstructure:"connection_pool_size"`
	WorkerPoolSize     int           `mapstructure:"worker_pool_size"`
	RequestTimeout     time.Duration `mapstructure:"request_timeout"`
	RateLimitEnabled   bool          `mapstructure:"rate_limit_enabled"`
	RateLimitRPS       int           `mapstructure:"rate_limit_rps"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	FileStoragePath       string `mapstructure:"file_storage_path"`
	ScreenshotStoragePath string `mapstructure:"screenshot_storage_path"`
	LogStoragePath        string `mapstructure:"log_storage_path"`
	BackupStoragePath     string `mapstructure:"backup_storage_path"`
}

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	Enabled               bool          `mapstructure:"enabled"`
	PrometheusMetricsPort int           `mapstructure:"prometheus_metrics_port"`
	HealthCheckInterval   time.Duration `mapstructure:"health_check_interval"`
	EnableProfiling       bool          `mapstructure:"enable_profiling"`
}

var globalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig() (*Config, error) {
	if globalConfig != nil {
		return globalConfig, nil
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// 环境变量前缀
	viper.SetEnvPrefix("ANDROID_ROOT_PLATFORM")
	viper.AutomaticEnv()

	// 替换环境变量中的点号为下划线
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 设置默认值
	setDefaults()

	// 从环境变量加载配置
	loadFromEnv()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
		// 配置文件不存在时使用默认值和环境变量
		fmt.Println("配置文件未找到，使用默认配置和环境变量")
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	globalConfig = &config
	return globalConfig, nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	if globalConfig == nil {
		panic("配置未初始化，请先调用 LoadConfig()")
	}
	return globalConfig
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 应用配置
	viper.SetDefault("app.name", "Android Root UI Analysis Platform")
	viper.SetDefault("app.version", "1.0.0")
	viper.SetDefault("app.env", "development")
	viper.SetDefault("app.debug", true)

	// 数据库配置
	viper.SetDefault("database.url", "postgres://postgres:password@localhost:5432/android_root_platform?sslmode=disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime", "1h")
	viper.SetDefault("database.log_level", "info")

	// Redis配置
	viper.SetDefault("redis.url", "redis://localhost:6379/0")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 20)

	// 服务端口配置
	viper.SetDefault("services.unified_connection_manager_port", 8080)
	viper.SetDefault("services.api_gateway_port", 8000)
	viper.SetDefault("services.android_device_manager_port", 8082)
	viper.SetDefault("services.scrcpy_video_stream_port", 8083)
	viper.SetDefault("services.uiautomator2_ui_parser_port", 8084)

	// WebSocket配置
	viper.SetDefault("websocket.port", 8080)
	viper.SetDefault("websocket.heartbeat_interval", "30s")
	viper.SetDefault("websocket.read_timeout", "60s")
	viper.SetDefault("websocket.write_timeout", "10s")
	viper.SetDefault("websocket.buffer_size", 1024)

	// WebRTC配置
	viper.SetDefault("webrtc.stun_servers", []string{
		"stun:stun.l.google.com:19302",
		"stun:stun1.l.google.com:19302",
	})
	viper.SetDefault("webrtc.ice_timeout", "10s")
	viper.SetDefault("webrtc.video_codec", "H264")
	viper.SetDefault("webrtc.audio_codec", "OPUS")

	// Android设备配置
	viper.SetDefault("android.adb_server_host", "localhost")
	viper.SetDefault("android.adb_server_port", 5037)
	viper.SetDefault("android.discovery_enabled", true)
	viper.SetDefault("android.root_detection_enabled", true)
	viper.SetDefault("android.device_connection_timeout", "30s")
	viper.SetDefault("android.max_concurrent_devices", 10)

	// Scrcpy配置
	viper.SetDefault("scrcpy.video_codec", "H264")
	viper.SetDefault("scrcpy.video_bitrate", 8000000)
	viper.SetDefault("scrcpy.video_fps", 30)
	viper.SetDefault("scrcpy.video_resolution", "1920x1080")
	viper.SetDefault("scrcpy.server_path", "./backend/assets/scrcpy-server/scrcpy-server.jar")
	viper.SetDefault("scrcpy.enable_control", true)

	// UiAutomator2配置
	viper.SetDefault("uiautomator2.apk_path", "./backend/assets/uiautomator2-apks")
	viper.SetDefault("uiautomator2.server_port_range", "9008-9200")
	viper.SetDefault("uiautomator2.ui_tree_cache_ttl", "30s")
	viper.SetDefault("uiautomator2.max_depth", 50)
	viper.SetDefault("uiautomator2.include_system_ui", false)

	// 日志配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")

	// 安全配置
	viper.SetDefault("security.jwt_secret", "android-root-platform-jwt-secret-change-in-production")
	viper.SetDefault("security.jwt_expires_in", "24h")
	viper.SetDefault("security.cors_origins", []string{"http://localhost:3000", "https://localhost:3000"})

	// 性能配置
	viper.SetDefault("performance.connection_pool_size", 100)
	viper.SetDefault("performance.worker_pool_size", 10)
	viper.SetDefault("performance.request_timeout", "30s")
	viper.SetDefault("performance.rate_limit_enabled", true)
	viper.SetDefault("performance.rate_limit_rps", 1000)

	// 存储配置
	viper.SetDefault("storage.file_storage_path", "./data/storage")
	viper.SetDefault("storage.screenshot_storage_path", "./data/screenshots")
	viper.SetDefault("storage.log_storage_path", "./data/logs")
	viper.SetDefault("storage.backup_storage_path", "./data/backups")

	// 监控配置
	viper.SetDefault("monitoring.enabled", true)
	viper.SetDefault("monitoring.prometheus_metrics_port", 8090)
	viper.SetDefault("monitoring.health_check_interval", "10s")
	viper.SetDefault("monitoring.enable_profiling", false)
}

// loadFromEnv 从环境变量加载配置
func loadFromEnv() {
	// 数据库配置
	if url := os.Getenv("DATABASE_URL"); url != "" {
		viper.Set("database.url", url)
	}
	
	// Redis配置
	if url := os.Getenv("REDIS_URL"); url != "" {
		viper.Set("redis.url", url)
	}
	
	// 服务端口配置
	if port := os.Getenv("UNIFIED_CONNECTION_MANAGER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			viper.Set("services.unified_connection_manager_port", p)
		}
	}
	
	// WebSocket配置
	if interval := os.Getenv("WEBSOCKET_HEARTBEAT_INTERVAL"); interval != "" {
		viper.Set("websocket.heartbeat_interval", interval)
	}
	
	// Android设备配置
	if host := os.Getenv("ADB_SERVER_HOST"); host != "" {
		viper.Set("android.adb_server_host", host)
	}
	if port := os.Getenv("ADB_SERVER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			viper.Set("android.adb_server_port", p)
		}
	}
	
	// Scrcpy配置
	if codec := os.Getenv("SCRCPY_VIDEO_CODEC"); codec != "" {
		viper.Set("scrcpy.video_codec", codec)
	}
	if bitrate := os.Getenv("SCRCPY_VIDEO_BITRATE"); bitrate != "" {
		if b, err := strconv.Atoi(bitrate); err == nil {
			viper.Set("scrcpy.video_bitrate", b)
		}
	}
	
	// 日志配置
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		viper.Set("log.level", level)
	}
	
	// 安全配置
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		viper.Set("security.jwt_secret", secret)
	}
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	// 验证必需的配置项
	if config.Database.URL == "" {
		return fmt.Errorf("数据库URL不能为空")
	}
	
	if config.Security.JWTSecret == "android-root-platform-jwt-secret-change-in-production" {
		zap.L().Warn("使用默认JWT密钥，生产环境请更改")
	}
	
	if config.Android.MaxConcurrentDevices <= 0 {
		return fmt.Errorf("最大并发设备数必须大于0")
	}
	
	if config.Scrcpy.VideoBitrate <= 0 {
		return fmt.Errorf("视频码率必须大于0")
	}
	
	return nil
}

// IsDevelopment 判断是否为开发环境
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction 判断是否为生产环境
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

// GetLogLevel 获取日志级别
func (c *Config) GetLogLevel() zap.AtomicLevel {
	level := zap.NewAtomicLevel()
	switch strings.ToLower(c.Log.Level) {
	case "debug":
		level.SetLevel(zap.DebugLevel)
	case "info":
		level.SetLevel(zap.InfoLevel)
	case "warn":
		level.SetLevel(zap.WarnLevel)
	case "error":
		level.SetLevel(zap.ErrorLevel)
	default:
		level.SetLevel(zap.InfoLevel)
	}
	return level
}