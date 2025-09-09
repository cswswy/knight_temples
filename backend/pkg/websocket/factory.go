package websocket

import (
	"time"

	"go.uber.org/zap"
)

// WebSocketFactory WebSocket组件工厂
type WebSocketFactory struct {
	logger *zap.Logger
	config ServerConfig
}

// NewWebSocketFactory 创建WebSocket工厂
func NewWebSocketFactory(logger *zap.Logger, config ServerConfig) *WebSocketFactory {
	return &WebSocketFactory{
		logger: logger,
		config: config,
	}
}

// CreateServer 创建WebSocket服务器
func (f *WebSocketFactory) CreateServer() *Server {
	return NewServer(f.config, f.logger)
}

// CreateManager 创建连接管理器
func (f *WebSocketFactory) CreateManager() *Manager {
	return NewManager(f.logger)
}

// CreateRouter 创建路由器
func (f *WebSocketFactory) CreateRouter() *Router {
	return NewRouter(f.logger)
}

// CreateHandlers 创建处理器
func (f *WebSocketFactory) CreateHandlers() *Handlers {
	return NewHandlers(f.logger)
}

// CreateMessageQueue 创建消息队列
func (f *WebSocketFactory) CreateMessageQueue(maxSize int) *MessageQueue {
	queue := NewMessageQueue(maxSize)
	queue.SetLogger(f.logger)
	return queue
}

// CreatePriorityQueue 创建优先级队列
func (f *WebSocketFactory) CreatePriorityQueue(maxSizePerPriority int) *PriorityQueue {
	queue := NewPriorityQueue(maxSizePerPriority)
	queue.SetLogger(f.logger)
	return queue
}

// CreateConnectionPool 创建连接池
func (f *WebSocketFactory) CreateConnectionPool(maxConnections int) *ConnectionPool {
	return NewConnectionPool(maxConnections)
}

// BuildCompleteServer 构建完整的WebSocket服务器
func (f *WebSocketFactory) BuildCompleteServer() *Server {
	// 创建服务器
	server := f.CreateServer()
	
	// 添加默认中间件
	server.AddMiddleware(CORSMiddleware())
	server.AddMiddleware(RequestIDMiddleware())
	server.AddMiddleware(SecurityHeadersMiddleware())
	
	return server
}

// 中间件工厂方法

// CORSMiddleware CORS中间件
func CORSMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			w.Header().Set("Access-Control-Max-Age", "86400")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = generateRequestID()
			}
			
			w.Header().Set("X-Request-ID", requestID)
			r.Header.Set("X-Request-ID", requestID)
			
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeadersMiddleware 安全头中间件
func SecurityHeadersMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			
			next.ServeHTTP(w, r)
		})
	}
}

// 辅助函数

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// generateRequestID 生成请求ID
func generateRequestID() string {
	bytes := make([]byte, 16)
	if _, err := cryptoRand.Read(bytes); err != nil {
		// 如果加密随机数失败，使用时间戳+随机数
		return fmt.Sprintf("req_%d_%d", time.Now().UnixNano(), rand.Int63())
	}
	return "req_" + hex.EncodeToString(bytes)
}

// validateOrigin 验证来源
func validateOrigin(allowedOrigins []string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		
		// 如果没有配置允许的来源，默认允许所有
		if len(allowedOrigins) == 0 {
			return true
		}
		
		// 检查是否在允许列表中
		for _, allowed := range allowedOrigins {
			if allowed == "*" || allowed == origin {
				return true
			}
		}
		
		return false
	}
}

// calculateBackoffDelay 计算退避延迟
func calculateBackoffDelay(attempt int, baseDelay time.Duration) time.Duration {
	if attempt <= 0 {
		return baseDelay
	}
	
	// 指数退避，最大延迟30秒
	delay := baseDelay * time.Duration(1<<uint(attempt-1))
	maxDelay := 30 * time.Second
	
	if delay > maxDelay {
		return maxDelay
	}
	
	// 添加随机抖动（±25%）
	jitter := time.Duration(rand.Int63n(int64(delay) / 2))
	if rand.Intn(2) == 0 {
		delay += jitter
	} else {
		delay -= jitter
	}
	
	return delay
}

// formatDuration 格式化持续时间
func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.2fµs", float64(d.Nanoseconds())/1000)
	} else if d < time.Second {
		return fmt.Sprintf("%.2fms", float64(d.Nanoseconds())/1000000)
	} else if d < time.Minute {
		return fmt.Sprintf("%.2fs", d.Seconds())
	} else if d < time.Hour {
		return fmt.Sprintf("%.1fm", d.Minutes())
	} else {
		return fmt.Sprintf("%.1fh", d.Hours())
	}
}

// parseSize 解析大小字符串（如"1MB", "512KB"）
func parseSize(sizeStr string) (int64, error) {
	if sizeStr == "" {
		return 0, fmt.Errorf("大小字符串不能为空")
	}
	
	units := map[string]int64{
		"B":  1,
		"KB": 1024,
		"MB": 1024 * 1024,
		"GB": 1024 * 1024 * 1024,
	}
	
	var size float64
	var unit string
	
	n, err := fmt.Sscanf(sizeStr, "%f%s", &size, &unit)
	if err != nil || n != 2 {
		return 0, fmt.Errorf("无效的大小格式: %s", sizeStr)
	}
	
	multiplier, exists := units[unit]
	if !exists {
		return 0, fmt.Errorf("不支持的大小单位: %s", unit)
	}
	
	return int64(size * float64(multiplier)), nil
}

// formatSize 格式化字节大小
func formatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%dB", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.1fKB", float64(bytes)/1024)
	} else if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.1fMB", float64(bytes)/(1024*1024))
	} else {
		return fmt.Sprintf("%.1fGB", float64(bytes)/(1024*1024*1024))
	}
}