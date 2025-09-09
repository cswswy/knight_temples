package websocket

import (
	"container/list"
	"context"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// MessageQueue 消息队列
type MessageQueue struct {
	queue       *list.List
	maxSize     int
	currentSize int64
	mutex       sync.RWMutex
	condition   *sync.Cond
	closed      int32
	logger      *zap.Logger
	metrics     *QueueMetrics
}

// QueuedMessage 队列中的消息
type QueuedMessage struct {
	Connection *Connection `json:"-"`
	Message    *Message    `json:"message"`
	EnqueuedAt time.Time   `json:"enqueued_at"`
	Priority   Priority    `json:"priority"`
	Retries    int         `json:"retries"`
	MaxRetries int         `json:"max_retries"`
	ExpiresAt  time.Time   `json:"expires_at"`
	Metadata   JSON        `json:"metadata,omitempty"`
}

// Priority 消息优先级
type Priority int

const (
	PriorityLow      Priority = 1
	PriorityNormal   Priority = 5
	PriorityHigh     Priority = 8
	PriorityCritical Priority = 10
)

// QueueMetrics 队列统计信息
type QueueMetrics struct {
	TotalEnqueued   int64     `json:"total_enqueued"`
	TotalDequeued   int64     `json:"total_dequeued"`
	TotalDropped    int64     `json:"total_dropped"`
	TotalExpired    int64     `json:"total_expired"`
	CurrentSize     int64     `json:"current_size"`
	MaxSize         int       `json:"max_size"`
	AverageWaitTime int64     `json:"average_wait_time_ms"`
	LastActivity    time.Time `json:"last_activity"`
	CreatedAt       time.Time `json:"created_at"`
}

// NewMessageQueue 创建消息队列
func NewMessageQueue(maxSize int) *MessageQueue {
	queue := &MessageQueue{
		queue:   list.New(),
		maxSize: maxSize,
		metrics: &QueueMetrics{
			MaxSize:   maxSize,
			CreatedAt: time.Now(),
		},
	}
	queue.condition = sync.NewCond(&queue.mutex)
	return queue
}

// SetLogger 设置日志记录器
func (q *MessageQueue) SetLogger(logger *zap.Logger) {
	q.logger = logger
}

// Enqueue 入队消息
func (q *MessageQueue) Enqueue(queuedMsg *QueuedMessage) bool {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if atomic.LoadInt32(&q.closed) == 1 {
		q.logDebug("队列已关闭，无法入队消息")
		return false
	}

	// 检查队列是否已满
	if q.queue.Len() >= q.maxSize {
		// 尝试清理过期消息
		q.cleanupExpiredMessages()
		
		// 如果还是满的，根据优先级决定是否丢弃
		if q.queue.Len() >= q.maxSize {
			if !q.handleQueueFull(queuedMsg) {
				atomic.AddInt64(&q.metrics.TotalDropped, 1)
				q.logWarn("队列已满，消息被丢弃", 
					zap.String("message_type", string(queuedMsg.Message.Type)),
					zap.String("action", queuedMsg.Message.Action),
				)
				return false
			}
		}
	}

	// 设置默认值
	if queuedMsg.EnqueuedAt.IsZero() {
		queuedMsg.EnqueuedAt = time.Now()
	}
	if queuedMsg.Priority == 0 {
		queuedMsg.Priority = PriorityNormal
	}
	if queuedMsg.ExpiresAt.IsZero() {
		queuedMsg.ExpiresAt = time.Now().Add(5 * time.Minute) // 默认5分钟过期
	}
	if queuedMsg.MaxRetries == 0 {
		queuedMsg.MaxRetries = 3 // 默认重试3次
	}

	// 按优先级插入
	q.insertByPriority(queuedMsg)

	atomic.AddInt64(&q.currentSize, 1)
	atomic.AddInt64(&q.metrics.TotalEnqueued, 1)
	q.metrics.LastActivity = time.Now()

	// 通知等待的消费者
	q.condition.Signal()

	q.logDebug("消息已入队", 
		zap.String("message_id", queuedMsg.Message.ID),
		zap.String("type", string(queuedMsg.Message.Type)),
		zap.Int("priority", int(queuedMsg.Priority)),
		zap.Int("queue_size", q.queue.Len()),
	)

	return true
}

// Dequeue 出队消息（阻塞）
func (q *MessageQueue) Dequeue() *QueuedMessage {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for {
		if atomic.LoadInt32(&q.closed) == 1 {
			return nil
		}

		// 清理过期消息
		q.cleanupExpiredMessages()

		if q.queue.Len() > 0 {
			element := q.queue.Front()
			queuedMsg := q.queue.Remove(element).(*QueuedMessage)
			
			atomic.AddInt64(&q.currentSize, -1)
			atomic.AddInt64(&q.metrics.TotalDequeued, 1)
			q.metrics.LastActivity = time.Now()

			// 计算等待时间
			waitTime := time.Since(queuedMsg.EnqueuedAt).Milliseconds()
			q.updateAverageWaitTime(waitTime)

			q.logDebug("消息已出队", 
				zap.String("message_id", queuedMsg.Message.ID),
				zap.String("type", string(queuedMsg.Message.Type)),
				zap.Int64("wait_time_ms", waitTime),
				zap.Int("queue_size", q.queue.Len()),
			)

			return queuedMsg
		}

		// 等待新消息
		q.condition.Wait()
	}
}

// DequeueNonBlocking 出队消息（非阻塞）
func (q *MessageQueue) DequeueNonBlocking() *QueuedMessage {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if atomic.LoadInt32(&q.closed) == 1 || q.queue.Len() == 0 {
		return nil
	}

	// 清理过期消息
	q.cleanupExpiredMessages()

	if q.queue.Len() == 0 {
		return nil
	}

	element := q.queue.Front()
	queuedMsg := q.queue.Remove(element).(*QueuedMessage)
	
	atomic.AddInt64(&q.currentSize, -1)
	atomic.AddInt64(&q.metrics.TotalDequeued, 1)
	q.metrics.LastActivity = time.Now()

	// 计算等待时间
	waitTime := time.Since(queuedMsg.EnqueuedAt).Milliseconds()
	q.updateAverageWaitTime(waitTime)

	return queuedMsg
}

// DequeueWithTimeout 带超时的出队
func (q *MessageQueue) DequeueWithTimeout(timeout time.Duration) *QueuedMessage {
	done := make(chan *QueuedMessage, 1)
	
	go func() {
		done <- q.Dequeue()
	}()

	select {
	case msg := <-done:
		return msg
	case <-time.After(timeout):
		return nil
	}
}

// DequeueWithContext 带上下文的出队
func (q *MessageQueue) DequeueWithContext(ctx context.Context) *QueuedMessage {
	done := make(chan *QueuedMessage, 1)
	
	go func() {
		done <- q.Dequeue()
	}()

	select {
	case msg := <-done:
		return msg
	case <-ctx.Done():
		return nil
	}
}

// Size 获取队列大小
func (q *MessageQueue) Size() int {
	return int(atomic.LoadInt64(&q.currentSize))
}

// IsEmpty 判断队列是否为空
func (q *MessageQueue) IsEmpty() bool {
	return q.Size() == 0
}

// IsFull 判断队列是否已满
func (q *MessageQueue) IsFull() bool {
	return q.Size() >= q.maxSize
}

// Clear 清空队列
func (q *MessageQueue) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.queue.Init()
	atomic.StoreInt64(&q.currentSize, 0)
	q.logInfo("队列已清空")
}

// Close 关闭队列
func (q *MessageQueue) Close() {
	atomic.StoreInt32(&q.closed, 1)
	q.condition.Broadcast()
	q.logInfo("队列已关闭")
}

// IsClosed 判断队列是否已关闭
func (q *MessageQueue) IsClosed() bool {
	return atomic.LoadInt32(&q.closed) == 1
}

// GetMetrics 获取队列统计信息
func (q *MessageQueue) GetMetrics() *QueueMetrics {
	q.mutex.RLock()
	defer q.mutex.RUnlock()

	metrics := *q.metrics
	metrics.CurrentSize = atomic.LoadInt64(&q.currentSize)
	return &metrics
}

// insertByPriority 按优先级插入消息
func (q *MessageQueue) insertByPriority(queuedMsg *QueuedMessage) {
	if q.queue.Len() == 0 {
		q.queue.PushBack(queuedMsg)
		return
	}

	// 从后往前查找插入位置（高优先级在前）
	for e := q.queue.Back(); e != nil; e = e.Prev() {
		existing := e.Value.(*QueuedMessage)
		if queuedMsg.Priority <= existing.Priority {
			q.queue.InsertAfter(queuedMsg, e)
			return
		}
	}

	// 优先级最高，插入到队首
	q.queue.PushFront(queuedMsg)
}

// handleQueueFull 处理队列满的情况
func (q *MessageQueue) handleQueueFull(newMsg *QueuedMessage) bool {
	// 如果新消息是关键优先级，尝试移除低优先级消息
	if newMsg.Priority >= PriorityCritical {
		for e := q.queue.Back(); e != nil; e = e.Prev() {
			existing := e.Value.(*QueuedMessage)
			if existing.Priority <= PriorityLow {
				q.queue.Remove(e)
				atomic.AddInt64(&q.metrics.TotalDropped, 1)
				q.logWarn("移除低优先级消息为关键消息腾出空间", 
					zap.String("removed_message_id", existing.Message.ID),
					zap.String("new_message_id", newMsg.Message.ID),
				)
				return true
			}
		}
	}

	// 如果新消息优先级高，尝试移除优先级较低的消息
	if newMsg.Priority >= PriorityHigh {
		for e := q.queue.Back(); e != nil; e = e.Prev() {
			existing := e.Value.(*QueuedMessage)
			if existing.Priority < newMsg.Priority {
				q.queue.Remove(e)
				atomic.AddInt64(&q.metrics.TotalDropped, 1)
				return true
			}
		}
	}

	return false
}

// cleanupExpiredMessages 清理过期消息
func (q *MessageQueue) cleanupExpiredMessages() {
	now := time.Now()
	for e := q.queue.Front(); e != nil; {
		next := e.Next()
		queuedMsg := e.Value.(*QueuedMessage)
		
		if now.After(queuedMsg.ExpiresAt) {
			q.queue.Remove(e)
			atomic.AddInt64(&q.currentSize, -1)
			atomic.AddInt64(&q.metrics.TotalExpired, 1)
			q.logWarn("移除过期消息", 
				zap.String("message_id", queuedMsg.Message.ID),
				zap.Duration("expired_duration", now.Sub(queuedMsg.ExpiresAt)),
			)
		}
		
		e = next
	}
}

// updateAverageWaitTime 更新平均等待时间
func (q *MessageQueue) updateAverageWaitTime(waitTime int64) {
	// 使用指数移动平均计算
	if q.metrics.AverageWaitTime == 0 {
		q.metrics.AverageWaitTime = waitTime
	} else {
		// EMA with alpha = 0.1
		q.metrics.AverageWaitTime = int64(float64(q.metrics.AverageWaitTime)*0.9 + float64(waitTime)*0.1)
	}
}

// 日志辅助方法

func (q *MessageQueue) logDebug(msg string, fields ...zap.Field) {
	if q.logger != nil {
		q.logger.Debug(msg, fields...)
	}
}

func (q *MessageQueue) logInfo(msg string, fields ...zap.Field) {
	if q.logger != nil {
		q.logger.Info(msg, fields...)
	}
}

func (q *MessageQueue) logWarn(msg string, fields ...zap.Field) {
	if q.logger != nil {
		q.logger.Warn(msg, fields...)
	}
}

func (q *MessageQueue) logError(msg string, fields ...zap.Field) {
	if q.logger != nil {
		q.logger.Error(msg, fields...)
	}
}

// PriorityQueue 优先级队列实现（用于特殊场景）
type PriorityQueue struct {
	queues  map[Priority]*MessageQueue
	mutex   sync.RWMutex
	maxSize int
	logger  *zap.Logger
}

// NewPriorityQueue 创建优先级队列
func NewPriorityQueue(maxSizePerPriority int) *PriorityQueue {
	pq := &PriorityQueue{
		queues:  make(map[Priority]*MessageQueue),
		maxSize: maxSizePerPriority,
	}

	// 初始化各优先级队列
	priorities := []Priority{PriorityLow, PriorityNormal, PriorityHigh, PriorityCritical}
	for _, priority := range priorities {
		pq.queues[priority] = NewMessageQueue(maxSizePerPriority)
	}

	return pq
}

// SetLogger 设置日志记录器
func (pq *PriorityQueue) SetLogger(logger *zap.Logger) {
	pq.logger = logger
	for _, queue := range pq.queues {
		queue.SetLogger(logger)
	}
}

// Enqueue 入队消息
func (pq *PriorityQueue) Enqueue(queuedMsg *QueuedMessage) bool {
	pq.mutex.RLock()
	queue, exists := pq.queues[queuedMsg.Priority]
	pq.mutex.RUnlock()

	if !exists {
		queue = pq.queues[PriorityNormal] // 默认使用普通优先级
	}

	return queue.Enqueue(queuedMsg)
}

// Dequeue 按优先级出队消息
func (pq *PriorityQueue) Dequeue() *QueuedMessage {
	priorities := []Priority{PriorityCritical, PriorityHigh, PriorityNormal, PriorityLow}
	
	for _, priority := range priorities {
		pq.mutex.RLock()
		queue := pq.queues[priority]
		pq.mutex.RUnlock()
		
		if msg := queue.DequeueNonBlocking(); msg != nil {
			return msg
		}
	}
	
	return nil
}

// Size 获取所有队列的总大小
func (pq *PriorityQueue) Size() int {
	total := 0
	pq.mutex.RLock()
	for _, queue := range pq.queues {
		total += queue.Size()
	}
	pq.mutex.RUnlock()
	return total
}

// GetSizeByPriority 获取指定优先级队列的大小
func (pq *PriorityQueue) GetSizeByPriority(priority Priority) int {
	pq.mutex.RLock()
	defer pq.mutex.RUnlock()
	
	if queue, exists := pq.queues[priority]; exists {
		return queue.Size()
	}
	return 0
}

// Close 关闭所有队列
func (pq *PriorityQueue) Close() {
	pq.mutex.RLock()
	defer pq.mutex.RUnlock()
	
	for _, queue := range pq.queues {
		queue.Close()
	}
}

// GetMetrics 获取所有队列的统计信息
func (pq *PriorityQueue) GetMetrics() map[Priority]*QueueMetrics {
	metrics := make(map[Priority]*QueueMetrics)
	
	pq.mutex.RLock()
	defer pq.mutex.RUnlock()
	
	for priority, queue := range pq.queues {
		metrics[priority] = queue.GetMetrics()
	}
	
	return metrics
}

// 工厂函数

// NewQueuedMessage 创建队列消息
func NewQueuedMessage(conn *Connection, msg *Message, priority Priority) *QueuedMessage {
	return &QueuedMessage{
		Connection: conn,
		Message:    msg,
		EnqueuedAt: time.Now(),
		Priority:   priority,
		MaxRetries: 3,
		ExpiresAt:  time.Now().Add(5 * time.Minute),
		Metadata:   make(JSON),
	}
}

// NewQueuedCommandMessage 创建队列命令消息
func NewQueuedCommandMessage(conn *Connection, command CommandType, params map[string]interface{}, priority Priority) *QueuedMessage {
	msg := NewCommandMessage(command, params)
	return NewQueuedMessage(conn, msg, priority)
}

// 辅助函数

// GetPriorityByMessageType 根据消息类型获取默认优先级
func GetPriorityByMessageType(msgType MessageType) Priority {
	switch msgType {
	case MessageTypeError, MessageTypeSystem:
		return PriorityCritical
	case MessageTypeCommand, MessageTypeResponse:
		return PriorityHigh
	case MessageTypeEvent:
		return PriorityNormal
	case MessageTypeData, MessageTypeStream:
		return PriorityLow
	default:
		return PriorityNormal
	}
}