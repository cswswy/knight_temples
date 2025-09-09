package websocket

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Handler 消息处理器函数类型
type Handler func(ctx *Context) error

// Middleware 中间件函数类型
type Middleware func(Handler) Handler

// Router WebSocket消息路由器
type Router struct {
	routes          map[string]map[string]Handler // [MessageType][Action] -> Handler
	middlewares     []Middleware
	errorHandler    ErrorHandler
	notFoundHandler Handler
	logger          *zap.Logger
	mutex           sync.RWMutex
}

// Context 消息处理上下文
type Context struct {
	Connection *Connection           `json:"-"`
	Message    *Message              `json:"message"`
	Data       map[string]interface{} `json:"data"`
	Logger     *zap.Logger           `json:"-"`
	startTime  time.Time
	ctx        context.Context
	cancelFunc context.CancelFunc
}

// ErrorHandler 错误处理器
type ErrorHandler func(ctx *Context, err error)

// RouteInfo 路由信息
type RouteInfo struct {
	MessageType string `json:"message_type"`
	Action      string `json:"action"`
	Handler     string `json:"handler"`
}

// NewRouter 创建新的路由器
func NewRouter(logger *zap.Logger) *Router {
	return &Router{
		routes:          make(map[string]map[string]Handler),
		middlewares:     make([]Middleware, 0),
		logger:          logger,
		notFoundHandler: defaultNotFoundHandler,
		errorHandler:    defaultErrorHandler,
	}
}

// Handle 注册消息处理器
func (r *Router) Handle(messageType MessageType, action string, handler Handler, middlewares ...Middleware) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	msgTypeStr := string(messageType)
	if r.routes[msgTypeStr] == nil {
		r.routes[msgTypeStr] = make(map[string]Handler)
	}

	// 应用中间件
	finalHandler := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		finalHandler = middlewares[i](finalHandler)
	}
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		finalHandler = r.middlewares[i](finalHandler)
	}

	r.routes[msgTypeStr][action] = finalHandler

	r.logger.Debug("注册消息处理器",
		zap.String("message_type", msgTypeStr),
		zap.String("action", action),
	)
}

// HandleFunc 注册函数形式的处理器
func (r *Router) HandleFunc(messageType MessageType, action string, handlerFunc func(*Context) error, middlewares ...Middleware) {
	r.Handle(messageType, action, Handler(handlerFunc), middlewares...)
}

// Group 创建路由组
func (r *Router) Group(messageType MessageType, middlewares ...Middleware) *RouteGroup {
	return &RouteGroup{
		router:      r,
		messageType: messageType,
		middlewares: middlewares,
	}
}

// Use 添加全局中间件
func (r *Router) Use(middleware Middleware) {
	r.middlewares = append(r.middlewares, middleware)
}

// SetErrorHandler 设置错误处理器
func (r *Router) SetErrorHandler(handler ErrorHandler) {
	r.errorHandler = handler
}

// SetNotFoundHandler 设置404处理器
func (r *Router) SetNotFoundHandler(handler Handler) {
	r.notFoundHandler = handler
}

// Route 路由消息到对应处理器
func (r *Router) Route(conn *Connection, msg *Message) {
	ctx := r.createContext(conn, msg)
	defer ctx.Close()

	// 查找处理器
	handler := r.findHandler(msg)
	if handler == nil {
		handler = r.notFoundHandler
	}

	// 执行处理器
	if err := handler(ctx); err != nil {
		r.errorHandler(ctx, err)
	}

	// 记录处理时间
	duration := time.Since(ctx.startTime)
	ctx.Logger.Debug("消息处理完成",
		zap.String("message_id", msg.ID),
		zap.String("type", string(msg.Type)),
		zap.String("action", msg.Action),
		zap.Duration("duration", duration),
	)
}

// findHandler 查找消息处理器
func (r *Router) findHandler(msg *Message) Handler {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	msgTypeStr := string(msg.Type)
	if actionHandlers, exists := r.routes[msgTypeStr]; exists {
		if handler, exists := actionHandlers[msg.Action]; exists {
			return handler
		}

		// 尝试通配符匹配
		if handler, exists := actionHandlers["*"]; exists {
			return handler
		}
	}

	// 尝试全局通配符
	if globalHandlers, exists := r.routes["*"]; exists {
		if handler, exists := globalHandlers[msg.Action]; exists {
			return handler
		}
		if handler, exists := globalHandlers["*"]; exists {
			return handler
		}
	}

	return nil
}

// createContext 创建处理上下文
func (r *Router) createContext(conn *Connection, msg *Message) *Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	
	return &Context{
		Connection: conn,
		Message:    msg,
		Data:       make(map[string]interface{}),
		Logger:     r.logger.With(zap.String("connection_id", conn.ID)),
		startTime:  time.Now(),
		ctx:        ctx,
		cancelFunc: cancel,
	}
}

// GetRoutes 获取所有路由信息
func (r *Router) GetRoutes() []RouteInfo {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	routes := make([]RouteInfo, 0)
	for messageType, actions := range r.routes {
		for action := range actions {
			routes = append(routes, RouteInfo{
				MessageType: messageType,
				Action:      action,
				Handler:     "registered",
			})
		}
	}

	return routes
}

// RouteGroup 路由组
type RouteGroup struct {
	router      *Router
	messageType MessageType
	middlewares []Middleware
}

// Handle 注册处理器
func (g *RouteGroup) Handle(action string, handler Handler, middlewares ...Middleware) {
	allMiddlewares := append(g.middlewares, middlewares...)
	g.router.Handle(g.messageType, action, handler, allMiddlewares...)
}

// HandleFunc 注册函数处理器
func (g *RouteGroup) HandleFunc(action string, handlerFunc func(*Context) error, middlewares ...Middleware) {
	g.Handle(action, Handler(handlerFunc), middlewares...)
}

// Use 添加组中间件
func (g *RouteGroup) Use(middleware Middleware) *RouteGroup {
	return &RouteGroup{
		router:      g.router,
		messageType: g.messageType,
		middlewares: append(g.middlewares, middleware),
	}
}

// Context 方法

// Get 获取数据
func (c *Context) Get(key string) (interface{}, bool) {
	value, exists := c.Data[key]
	return value, exists
}

// Set 设置数据
func (c *Context) Set(key string, value interface{}) {
	c.Data[key] = value
}

// GetString 获取字符串数据
func (c *Context) GetString(key string) string {
	if value, exists := c.Data[key]; exists {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

// GetInt 获取整数数据
func (c *Context) GetInt(key string) int {
	if value, exists := c.Data[key]; exists {
		if i, ok := value.(int); ok {
			return i
		}
	}
	return 0
}

// GetBool 获取布尔数据
func (c *Context) GetBool(key string) bool {
	if value, exists := c.Data[key]; exists {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return false
}

// Param 获取消息参数
func (c *Context) Param(key string) interface{} {
	if c.Message.Data != nil {
		if dataMap, ok := c.Message.Data.(map[string]interface{}); ok {
			return dataMap[key]
		}
	}
	return nil
}

// ParamString 获取字符串参数
func (c *Context) ParamString(key string) string {
	if value := c.Param(key); value != nil {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

// ParamInt 获取整数参数
func (c *Context) ParamInt(key string) int {
	if value := c.Param(key); value != nil {
		if i, ok := value.(int); ok {
			return i
		}
		if f, ok := value.(float64); ok {
			return int(f)
		}
	}
	return 0
}

// ParamBool 获取布尔参数
func (c *Context) ParamBool(key string) bool {
	if value := c.Param(key); value != nil {
		if b, ok := value.(bool); ok {
			return b
		}
	}
	return false
}

// Send 发送消息
func (c *Context) Send(message *Message) error {
	c.Connection.Send(message)
	return nil
}

// SendResponse 发送响应消息
func (c *Context) SendResponse(success bool, data interface{}, err string) error {
	response := NewResponseMessage(c.Message.RequestID, success, data, err)
	return c.Send(response)
}

// SendSuccess 发送成功响应
func (c *Context) SendSuccess(data interface{}) error {
	return c.SendResponse(true, data, "")
}

// SendError 发送错误响应
func (c *Context) SendError(err string) error {
	return c.SendResponse(false, nil, err)
}

// SendEvent 发送事件消息
func (c *Context) SendEvent(eventType EventType, data interface{}) error {
	event := NewEventMessage(eventType, data)
	return c.Send(event)
}

// Context 获取上下文
func (c *Context) Context() context.Context {
	return c.ctx
}

// Deadline 获取截止时间
func (c *Context) Deadline() (time.Time, bool) {
	return c.ctx.Deadline()
}

// Done 获取完成通道
func (c *Context) Done() <-chan struct{} {
	return c.ctx.Done()
}

// Err 获取错误
func (c *Context) Err() error {
	return c.ctx.Err()
}

// Close 关闭上下文
func (c *Context) Close() {
	if c.cancelFunc != nil {
		c.cancelFunc()
	}
}

// 默认处理器

// defaultNotFoundHandler 默认404处理器
func defaultNotFoundHandler(ctx *Context) error {
	ctx.Logger.Warn("未找到消息处理器",
		zap.String("message_type", string(ctx.Message.Type)),
		zap.String("action", ctx.Message.Action),
	)
	
	return ctx.SendError(fmt.Sprintf("未找到处理器: %s.%s", ctx.Message.Type, ctx.Message.Action))
}

// defaultErrorHandler 默认错误处理器
func defaultErrorHandler(ctx *Context, err error) {
	ctx.Logger.Error("消息处理错误",
		zap.String("message_id", ctx.Message.ID),
		zap.String("message_type", string(ctx.Message.Type)),
		zap.String("action", ctx.Message.Action),
		zap.Error(err),
	)
	
	ctx.SendError(fmt.Sprintf("处理错误: %v", err))
}

// 常用中间件

// LoggingMiddleware 日志中间件
func LoggingMiddleware(logger *zap.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			start := time.Now()
			
			logger.Info("开始处理消息",
				zap.String("message_id", ctx.Message.ID),
				zap.String("type", string(ctx.Message.Type)),
				zap.String("action", ctx.Message.Action),
				zap.String("connection_id", ctx.Connection.ID),
			)
			
			err := next(ctx)
			
			duration := time.Since(start)
			if err != nil {
				logger.Error("消息处理失败",
					zap.String("message_id", ctx.Message.ID),
					zap.Duration("duration", duration),
					zap.Error(err),
				)
			} else {
				logger.Info("消息处理成功",
					zap.String("message_id", ctx.Message.ID),
					zap.Duration("duration", duration),
				)
			}
			
			return err
		}
	}
}

// RecoveryMiddleware 恢复中间件
func RecoveryMiddleware(logger *zap.Logger) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) (err error) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("处理器发生panic",
						zap.String("message_id", ctx.Message.ID),
						zap.Any("panic", r),
					)
					err = fmt.Errorf("内部错误: %v", r)
					ctx.SendError(err.Error())
				}
			}()
			
			return next(ctx)
		}
	}
}

// TimeoutMiddleware 超时中间件
func TimeoutMiddleware(timeout time.Duration) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			done := make(chan error, 1)
			
			go func() {
				done <- next(ctx)
			}()
			
			select {
			case err := <-done:
				return err
			case <-time.After(timeout):
				ctx.Logger.Warn("消息处理超时",
					zap.String("message_id", ctx.Message.ID),
					zap.Duration("timeout", timeout),
				)
				ctx.SendError(fmt.Sprintf("处理超时: %v", timeout))
				return fmt.Errorf("处理超时")
			}
		}
	}
}

// AuthMiddleware 认证中间件
func AuthMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			// 检查连接是否已认证
			if ctx.Connection.Type == "" {
				ctx.Logger.Warn("未认证的连接尝试发送消息",
					zap.String("connection_id", ctx.Connection.ID),
					zap.String("message_type", string(ctx.Message.Type)),
				)
				return ctx.SendError("连接未认证")
			}
			
			return next(ctx)
		}
	}
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(maxRequests int, window time.Duration) Middleware {
	type rateLimiter struct {
		requests []time.Time
		mutex    sync.Mutex
	}
	
	limiters := make(map[string]*rateLimiter)
	var globalMutex sync.RWMutex
	
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			connID := ctx.Connection.ID
			
			globalMutex.RLock()
			limiter, exists := limiters[connID]
			globalMutex.RUnlock()
			
			if !exists {
				globalMutex.Lock()
				limiter = &rateLimiter{requests: make([]time.Time, 0)}
				limiters[connID] = limiter
				globalMutex.Unlock()
			}
			
			limiter.mutex.Lock()
			defer limiter.mutex.Unlock()
			
			now := time.Now()
			
			// 清理过期请求
			for i := 0; i < len(limiter.requests); i++ {
				if now.Sub(limiter.requests[i]) > window {
					limiter.requests = limiter.requests[i+1:]
					i--
				} else {
					break
				}
			}
			
			// 检查是否超过限制
			if len(limiter.requests) >= maxRequests {
				ctx.Logger.Warn("连接请求过于频繁",
					zap.String("connection_id", connID),
					zap.Int("requests", len(limiter.requests)),
					zap.Int("max_requests", maxRequests),
				)
				return ctx.SendError("请求过于频繁")
			}
			
			// 记录请求
			limiter.requests = append(limiter.requests, now)
			
			return next(ctx)
		}
	}
}

// ValidateMiddleware 验证中间件
func ValidateMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			// 验证消息格式
			if err := ctx.Message.Validate(); err != nil {
				ctx.Logger.Warn("消息格式验证失败",
					zap.String("message_id", ctx.Message.ID),
					zap.Error(err),
				)
				return ctx.SendError(fmt.Sprintf("消息格式错误: %v", err))
			}
			
			return next(ctx)
		}
	}
}

// MetricsMiddleware 指标中间件
func MetricsMiddleware() Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) error {
			start := time.Now()
			
			err := next(ctx)
			
			duration := time.Since(start)
			
			// 更新连接统计
			if err != nil {
				// 记录错误
				ctx.Set("error", true)
			} else {
				// 记录成功
				ctx.Set("success", true)
			}
			
			ctx.Set("duration", duration)
			
			return err
		}
	}
}