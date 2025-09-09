package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Client Redis客户端封装
type Client struct {
	rdb    *redis.Client
	logger *zap.Logger
}

// Config Redis配置
type Config struct {
	URL      string `json:"url"`
	Password string `json:"password"`
	DB       int    `json:"db"`
	PoolSize int    `json:"pool_size"`
}

// NewClient 创建Redis客户端
func NewClient(config Config, logger *zap.Logger) (*Client, error) {
	// 解析Redis URL
	opt, err := redis.ParseURL(config.URL)
	if err != nil {
		return nil, fmt.Errorf("解析Redis URL失败: %w", err)
	}
	
	// 设置额外配置
	if config.Password != "" {
		opt.Password = config.Password
	}
	if config.DB > 0 {
		opt.DB = config.DB
	}
	if config.PoolSize > 0 {
		opt.PoolSize = config.PoolSize
	} else {
		opt.PoolSize = 20 // 默认连接池大小
	}
	
	// 设置超时
	opt.DialTimeout = 5 * time.Second
	opt.ReadTimeout = 3 * time.Second
	opt.WriteTimeout = 3 * time.Second
	opt.PoolTimeout = 4 * time.Second
	
	// 创建客户端
	rdb := redis.NewClient(opt)
	
	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("Redis连接测试失败: %w", err)
	}
	
	client := &Client{
		rdb:    rdb,
		logger: logger,
	}
	
	logger.Info("Redis连接成功", 
		zap.String("url", maskPassword(config.URL)),
		zap.Int("db", config.DB),
		zap.Int("pool_size", config.PoolSize),
	)
	
	return client, nil
}

// Close 关闭Redis连接
func (c *Client) Close() error {
	return c.rdb.Close()
}

// GetClient 获取原生Redis客户端
func (c *Client) GetClient() *redis.Client {
	return c.rdb
}

// Ping 测试连接
func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

// 基础操作

// Set 设置键值
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.rdb.Set(ctx, key, value, expiration).Err()
}

// Get 获取值
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// GetBytes 获取字节值
func (c *Client) GetBytes(ctx context.Context, key string) ([]byte, error) {
	return c.rdb.Get(ctx, key).Bytes()
}

// Del 删除键
func (c *Client) Del(ctx context.Context, keys ...string) error {
	return c.rdb.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.rdb.Exists(ctx, keys...).Result()
}

// Expire 设置过期时间
func (c *Client) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return c.rdb.Expire(ctx, key, expiration).Err()
}

// TTL 获取剩余生存时间
func (c *Client) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.rdb.TTL(ctx, key).Result()
}

// JSON操作

// SetJSON 设置JSON值
func (c *Client) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("JSON序列化失败: %w", err)
	}
	return c.Set(ctx, key, jsonData, expiration)
}

// GetJSON 获取JSON值
func (c *Client) GetJSON(ctx context.Context, key string, dest interface{}) error {
	jsonData, err := c.GetBytes(ctx, key)
	if err != nil {
		return err
	}
	
	if err := json.Unmarshal(jsonData, dest); err != nil {
		return fmt.Errorf("JSON反序列化失败: %w", err)
	}
	
	return nil
}

// Hash操作

// HSet 设置哈希字段
func (c *Client) HSet(ctx context.Context, key string, values ...interface{}) error {
	return c.rdb.HSet(ctx, key, values...).Err()
}

// HGet 获取哈希字段值
func (c *Client) HGet(ctx context.Context, key, field string) (string, error) {
	return c.rdb.HGet(ctx, key, field).Result()
}

// HGetAll 获取所有哈希字段
func (c *Client) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.rdb.HGetAll(ctx, key).Result()
}

// HDel 删除哈希字段
func (c *Client) HDel(ctx context.Context, key string, fields ...string) error {
	return c.rdb.HDel(ctx, key, fields...).Err()
}

// HExists 检查哈希字段是否存在
func (c *Client) HExists(ctx context.Context, key, field string) (bool, error) {
	return c.rdb.HExists(ctx, key, field).Result()
}

// List操作

// LPush 从左侧推入列表
func (c *Client) LPush(ctx context.Context, key string, values ...interface{}) error {
	return c.rdb.LPush(ctx, key, values...).Err()
}

// RPush 从右侧推入列表
func (c *Client) RPush(ctx context.Context, key string, values ...interface{}) error {
	return c.rdb.RPush(ctx, key, values...).Err()
}

// LPop 从左侧弹出
func (c *Client) LPop(ctx context.Context, key string) (string, error) {
	return c.rdb.LPop(ctx, key).Result()
}

// RPop 从右侧弹出
func (c *Client) RPop(ctx context.Context, key string) (string, error) {
	return c.rdb.RPop(ctx, key).Result()
}

// LRange 获取列表范围
func (c *Client) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.rdb.LRange(ctx, key, start, stop).Result()
}

// LLen 获取列表长度
func (c *Client) LLen(ctx context.Context, key string) (int64, error) {
	return c.rdb.LLen(ctx, key).Result()
}

// Set集合操作

// SAdd 添加集合成员
func (c *Client) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return c.rdb.SAdd(ctx, key, members...).Err()
}

// SRem 删除集合成员
func (c *Client) SRem(ctx context.Context, key string, members ...interface{}) error {
	return c.rdb.SRem(ctx, key, members...).Err()
}

// SMembers 获取所有集合成员
func (c *Client) SMembers(ctx context.Context, key string) ([]string, error) {
	return c.rdb.SMembers(ctx, key).Result()
}

// SIsMember 检查是否为集合成员
func (c *Client) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return c.rdb.SIsMember(ctx, key, member).Result()
}

// SCard 获取集合成员数量
func (c *Client) SCard(ctx context.Context, key string) (int64, error) {
	return c.rdb.SCard(ctx, key).Result()
}

// ZSet有序集合操作

// ZAdd 添加有序集合成员
func (c *Client) ZAdd(ctx context.Context, key string, members ...redis.Z) error {
	return c.rdb.ZAdd(ctx, key, members...).Err()
}

// ZRem 删除有序集合成员
func (c *Client) ZRem(ctx context.Context, key string, members ...interface{}) error {
	return c.rdb.ZRem(ctx, key, members...).Err()
}

// ZRange 获取有序集合范围
func (c *Client) ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.rdb.ZRange(ctx, key, start, stop).Result()
}

// ZRangeWithScores 获取有序集合范围（包含分数）
func (c *Client) ZRangeWithScores(ctx context.Context, key string, start, stop int64) ([]redis.Z, error) {
	return c.rdb.ZRangeWithScores(ctx, key, start, stop).Result()
}

// ZCard 获取有序集合成员数量
func (c *Client) ZCard(ctx context.Context, key string) (int64, error) {
	return c.rdb.ZCard(ctx, key).Result()
}

// ZScore 获取成员分数
func (c *Client) ZScore(ctx context.Context, key, member string) (float64, error) {
	return c.rdb.ZScore(ctx, key, member).Result()
}

// 业务相关缓存操作

// CacheDeviceInfo 缓存设备信息
func (c *Client) CacheDeviceInfo(ctx context.Context, deviceSerial string, info interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("device:info:%s", deviceSerial)
	return c.SetJSON(ctx, key, info, ttl)
}

// GetCachedDeviceInfo 获取缓存的设备信息
func (c *Client) GetCachedDeviceInfo(ctx context.Context, deviceSerial string, dest interface{}) error {
	key := fmt.Sprintf("device:info:%s", deviceSerial)
	return c.GetJSON(ctx, key, dest)
}

// CacheUITree 缓存UI树
func (c *Client) CacheUITree(ctx context.Context, deviceSerial, treeHash string, uiTree interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("ui:tree:%s:%s", deviceSerial, treeHash)
	return c.SetJSON(ctx, key, uiTree, ttl)
}

// GetCachedUITree 获取缓存的UI树
func (c *Client) GetCachedUITree(ctx context.Context, deviceSerial, treeHash string, dest interface{}) error {
	key := fmt.Sprintf("ui:tree:%s:%s", deviceSerial, treeHash)
	return c.GetJSON(ctx, key, dest)
}

// AddDeviceToActiveSet 添加设备到活跃设备集合
func (c *Client) AddDeviceToActiveSet(ctx context.Context, deviceSerial string) error {
	key := "devices:active"
	return c.SAdd(ctx, key, deviceSerial)
}

// RemoveDeviceFromActiveSet 从活跃设备集合中删除设备
func (c *Client) RemoveDeviceFromActiveSet(ctx context.Context, deviceSerial string) error {
	key := "devices:active"
	return c.SRem(ctx, key, deviceSerial)
}

// GetActiveDevices 获取活跃设备列表
func (c *Client) GetActiveDevices(ctx context.Context) ([]string, error) {
	key := "devices:active"
	return c.SMembers(ctx, key)
}

// UpdateDeviceHeartbeat 更新设备心跳
func (c *Client) UpdateDeviceHeartbeat(ctx context.Context, deviceSerial string) error {
	key := "devices:heartbeat"
	now := time.Now().Unix()
	return c.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: deviceSerial})
}

// GetDevicesWithRecentHeartbeat 获取最近有心跳的设备
func (c *Client) GetDevicesWithRecentHeartbeat(ctx context.Context, since time.Time) ([]string, error) {
	key := "devices:heartbeat"
	minScore := float64(since.Unix())
	maxScore := "+inf"
	
	return c.rdb.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: fmt.Sprintf("%.0f", minScore),
		Max: maxScore,
	}).Result()
}

// 会话管理

// StoreSession 存储会话信息
func (c *Client) StoreSession(ctx context.Context, sessionID string, sessionData interface{}, ttl time.Duration) error {
	key := fmt.Sprintf("session:%s", sessionID)
	return c.SetJSON(ctx, key, sessionData, ttl)
}

// GetSession 获取会话信息
func (c *Client) GetSession(ctx context.Context, sessionID string, dest interface{}) error {
	key := fmt.Sprintf("session:%s", sessionID)
	return c.GetJSON(ctx, key, dest)
}

// DeleteSession 删除会话
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	key := fmt.Sprintf("session:%s", sessionID)
	return c.Del(ctx, key)
}

// 连接管理

// TrackConnection 跟踪连接
func (c *Client) TrackConnection(ctx context.Context, deviceSerial, connectionID string, ttl time.Duration) error {
	key := fmt.Sprintf("device:connections:%s", deviceSerial)
	return c.SAdd(ctx, key, connectionID)
}

// UntrackConnection 取消跟踪连接
func (c *Client) UntrackConnection(ctx context.Context, deviceSerial, connectionID string) error {
	key := fmt.Sprintf("device:connections:%s", deviceSerial)
	return c.SRem(ctx, key, connectionID)
}

// GetDeviceConnections 获取设备连接
func (c *Client) GetDeviceConnections(ctx context.Context, deviceSerial string) ([]string, error) {
	key := fmt.Sprintf("device:connections:%s", deviceSerial)
	return c.SMembers(ctx, key)
}

// 统计和监控

// IncrementCounter 递增计数器
func (c *Client) IncrementCounter(ctx context.Context, key string, increment int64) error {
	return c.rdb.IncrBy(ctx, key, increment).Err()
}

// GetCounter 获取计数器值
func (c *Client) GetCounter(ctx context.Context, key string) (int64, error) {
	result := c.rdb.Get(ctx, key)
	if result.Err() == redis.Nil {
		return 0, nil
	}
	if result.Err() != nil {
		return 0, result.Err()
	}
	return result.Int64()
}

// 锁机制

// AcquireLock 获取分布式锁
func (c *Client) AcquireLock(ctx context.Context, lockKey string, expiration time.Duration) (bool, error) {
	lockValue := fmt.Sprintf("%d", time.Now().UnixNano())
	
	result := c.rdb.SetNX(ctx, lockKey, lockValue, expiration)
	if result.Err() != nil {
		return false, result.Err()
	}
	
	return result.Val(), nil
}

// ReleaseLock 释放分布式锁
func (c *Client) ReleaseLock(ctx context.Context, lockKey string) error {
	return c.Del(ctx, lockKey)
}

// 健康检查

// HealthCheck Redis健康检查
func (c *Client) HealthCheck(ctx context.Context) error {
	return c.Ping(ctx)
}

// GetStats 获取Redis统计信息
func (c *Client) GetStats(ctx context.Context) (map[string]string, error) {
	info := c.rdb.Info(ctx, "stats", "memory", "replication")
	if info.Err() != nil {
		return nil, info.Err()
	}
	
	// 这里可以解析INFO命令的输出，提取有用的统计信息
	stats := map[string]string{
		"info": info.Val(),
	}
	
	return stats, nil
}

// maskPassword 隐藏密码
func maskPassword(url string) string {
	if len(url) > 20 {
		return url[:10] + "***" + url[len(url)-7:]
	}
	return "***"
}