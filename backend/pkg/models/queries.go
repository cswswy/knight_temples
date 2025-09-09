package models

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移所有模型
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// 设备相关模型
		&AndroidDevice{},
		&DeviceConnection{},
		&DeviceSession{},
		&DeviceEvent{},
		
		// UI相关模型
		&UITree{},
		&UINode{},
		&UIAction{},
		&UITestCase{},
		&UITestExecution{},
	)
}

// DropTables 删除所有表（谨慎使用）
func DropTables(db *gorm.DB) error {
	// 按照外键依赖关系的相反顺序删除
	tables := []interface{}{
		&UITestExecution{},
		&UIAction{},
		&UINode{},
		&UITree{},
		&UITestCase{},
		&DeviceEvent{},
		&DeviceSession{},
		&DeviceConnection{},
		&AndroidDevice{},
	}
	
	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			return err
		}
	}
	
	return nil
}

// CreateIndexes 创建额外索引
func CreateIndexes(db *gorm.DB) error {
	// AndroidDevice 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_android_devices_status ON android_devices(status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_android_devices_last_heartbeat ON android_devices(last_heartbeat)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_android_devices_root_status ON android_devices(root_status)").Error; err != nil {
		return err
	}
	
	// DeviceConnection 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_connections_device_status ON device_connections(device_id, status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_connections_start_time ON device_connections(start_time)").Error; err != nil {
		return err
	}
	
	// DeviceSession 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_sessions_device_status ON device_sessions(device_id, status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_sessions_type_status ON device_sessions(type, status)").Error; err != nil {
		return err
	}
	
	// DeviceEvent 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_events_device_timestamp ON device_events(device_id, timestamp)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_device_events_type_level ON device_events(event_type, level)").Error; err != nil {
		return err
	}
	
	// UITree 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_trees_device_session ON ui_trees(device_id, session_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_trees_current_app ON ui_trees(current_app)").Error; err != nil {
		return err
	}
	
	// UINode 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_nodes_tree_parent ON ui_nodes(ui_tree_id, parent_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_nodes_clickable ON ui_nodes(is_clickable, is_enabled, is_visible)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_nodes_resource_id ON ui_nodes(resource_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_nodes_class_name ON ui_nodes(class_name)").Error; err != nil {
		return err
	}
	
	// UIAction 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_actions_device_session ON ui_actions(device_id, session_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_actions_type_status ON ui_actions(action_type, status)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_actions_executed_at ON ui_actions(executed_at)").Error; err != nil {
		return err
	}
	
	// UITestExecution 索引
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_test_executions_testcase_device ON ui_test_executions(test_case_id, device_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ui_test_executions_status_start_time ON ui_test_executions(status, start_time)").Error; err != nil {
		return err
	}
	
	return nil
}

// 查询构建器

// DeviceQueryBuilder 设备查询构建器
type DeviceQueryBuilder struct {
	db *gorm.DB
}

// NewDeviceQueryBuilder 创建设备查询构建器
func NewDeviceQueryBuilder(db *gorm.DB) *DeviceQueryBuilder {
	return &DeviceQueryBuilder{db: db}
}

// ByStatus 按状态筛选
func (q *DeviceQueryBuilder) ByStatus(status DeviceStatus) *DeviceQueryBuilder {
	q.db = q.db.Where("status = ?", status)
	return q
}

// ByRootStatus 按Root状态筛选
func (q *DeviceQueryBuilder) ByRootStatus(hasRoot bool) *DeviceQueryBuilder {
	q.db = q.db.Where("root_status = ?", hasRoot)
	return q
}

// ByConnectionType 按连接类型筛选
func (q *DeviceQueryBuilder) ByConnectionType(connType string) *DeviceQueryBuilder {
	q.db = q.db.Where("connection_type = ?", connType)
	return q
}

// WithActiveConnections 包含活跃连接
func (q *DeviceQueryBuilder) WithActiveConnections() *DeviceQueryBuilder {
	q.db = q.db.Preload("Connections", "status = ?", ConnectionStatusConnected)
	return q
}

// WithActiveSessions 包含活跃会话
func (q *DeviceQueryBuilder) WithActiveSessions() *DeviceQueryBuilder {
	q.db = q.db.Preload("Sessions", "status IN ?", []SessionStatus{SessionStatusStarting, SessionStatusActive})
	return q
}

// OrderByLastHeartbeat 按最后心跳时间排序
func (q *DeviceQueryBuilder) OrderByLastHeartbeat(desc bool) *DeviceQueryBuilder {
	if desc {
		q.db = q.db.Order("last_heartbeat DESC NULLS LAST")
	} else {
		q.db = q.db.Order("last_heartbeat ASC NULLS LAST")
	}
	return q
}

// FindAll 查找所有
func (q *DeviceQueryBuilder) FindAll() ([]AndroidDevice, error) {
	var devices []AndroidDevice
	err := q.db.Find(&devices).Error
	return devices, err
}

// FindOne 查找单个
func (q *DeviceQueryBuilder) FindOne() (*AndroidDevice, error) {
	var device AndroidDevice
	err := q.db.First(&device).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

// Count 统计数量
func (q *DeviceQueryBuilder) Count() (int64, error) {
	var count int64
	err := q.db.Model(&AndroidDevice{}).Count(&count).Error
	return count, err
}

// UITreeQueryBuilder UI树查询构建器
type UITreeQueryBuilder struct {
	db *gorm.DB
}

// NewUITreeQueryBuilder 创建UI树查询构建器
func NewUITreeQueryBuilder(db *gorm.DB) *UITreeQueryBuilder {
	return &UITreeQueryBuilder{db: db}
}

// ByDevice 按设备筛选
func (q *UITreeQueryBuilder) ByDevice(deviceID uint) *UITreeQueryBuilder {
	q.db = q.db.Where("device_id = ?", deviceID)
	return q
}

// BySession 按会话筛选
func (q *UITreeQueryBuilder) BySession(sessionID string) *UITreeQueryBuilder {
	q.db = q.db.Where("session_id = ?", sessionID)
	return q
}

// ByApp 按应用包名筛选
func (q *UITreeQueryBuilder) ByApp(packageName string) *UITreeQueryBuilder {
	q.db = q.db.Where("current_app = ?", packageName)
	return q
}

// WithNodes 包含节点数据
func (q *UITreeQueryBuilder) WithNodes() *UITreeQueryBuilder {
	q.db = q.db.Preload("Nodes")
	return q
}

// WithRootNodes 只包含根节点
func (q *UITreeQueryBuilder) WithRootNodes() *UITreeQueryBuilder {
	q.db = q.db.Preload("Nodes", "parent_id IS NULL")
	return q
}

// OrderByCreatedAt 按创建时间排序
func (q *UITreeQueryBuilder) OrderByCreatedAt(desc bool) *UITreeQueryBuilder {
	if desc {
		q.db = q.db.Order("created_at DESC")
	} else {
		q.db = q.db.Order("created_at ASC")
	}
	return q
}

// FindLatest 查找最新的UI树
func (q *UITreeQueryBuilder) FindLatest() (*UITree, error) {
	var tree UITree
	err := q.db.Order("created_at DESC").First(&tree).Error
	if err != nil {
		return nil, err
	}
	return &tree, nil
}

// 统计查询

// DeviceStats 设备统计信息
type DeviceStats struct {
	TotalDevices     int64 `json:"total_devices"`
	ConnectedDevices int64 `json:"connected_devices"`
	RootDevices      int64 `json:"root_devices"`
	OnlineDevices    int64 `json:"online_devices"`
}

// GetDeviceStats 获取设备统计信息
func GetDeviceStats(db *gorm.DB) (*DeviceStats, error) {
	var stats DeviceStats
	
	// 总设备数
	if err := db.Model(&AndroidDevice{}).Count(&stats.TotalDevices).Error; err != nil {
		return nil, err
	}
	
	// 已连接设备数
	if err := db.Model(&AndroidDevice{}).
		Where("status = ?", DeviceStatusConnected).
		Count(&stats.ConnectedDevices).Error; err != nil {
		return nil, err
	}
	
	// Root设备数
	if err := db.Model(&AndroidDevice{}).
		Where("root_status = ?", true).
		Count(&stats.RootDevices).Error; err != nil {
		return nil, err
	}
	
	// 在线设备数（5分钟内有心跳）
	fiveMinutesAgo := time.Now().Add(-5 * time.Minute)
	if err := db.Model(&AndroidDevice{}).
		Where("last_heartbeat > ? AND status = ?", fiveMinutesAgo, DeviceStatusConnected).
		Count(&stats.OnlineDevices).Error; err != nil {
		return nil, err
	}
	
	return &stats, nil
}

// UIStats UI统计信息
type UIStats struct {
	TotalTrees       int64 `json:"total_trees"`
	TotalNodes       int64 `json:"total_nodes"`
	TotalActions     int64 `json:"total_actions"`
	TotalTestCases   int64 `json:"total_test_cases"`
	TotalExecutions  int64 `json:"total_executions"`
	SuccessfulTests  int64 `json:"successful_tests"`
	FailedTests      int64 `json:"failed_tests"`
	SuccessRate      float64 `json:"success_rate"`
}

// GetUIStats 获取UI统计信息
func GetUIStats(db *gorm.DB) (*UIStats, error) {
	var stats UIStats
	
	// UI树总数
	if err := db.Model(&UITree{}).Count(&stats.TotalTrees).Error; err != nil {
		return nil, err
	}
	
	// UI节点总数
	if err := db.Model(&UINode{}).Count(&stats.TotalNodes).Error; err != nil {
		return nil, err
	}
	
	// UI操作总数
	if err := db.Model(&UIAction{}).Count(&stats.TotalActions).Error; err != nil {
		return nil, err
	}
	
	// 测试用例总数
	if err := db.Model(&UITestCase{}).Count(&stats.TotalTestCases).Error; err != nil {
		return nil, err
	}
	
	// 测试执行总数
	if err := db.Model(&UITestExecution{}).Count(&stats.TotalExecutions).Error; err != nil {
		return nil, err
	}
	
	// 成功测试数
	if err := db.Model(&UITestExecution{}).
		Where("status = ?", TestExecutionStatusPassed).
		Count(&stats.SuccessfulTests).Error; err != nil {
		return nil, err
	}
	
	// 失败测试数
	if err := db.Model(&UITestExecution{}).
		Where("status = ?", TestExecutionStatusFailed).
		Count(&stats.FailedTests).Error; err != nil {
		return nil, err
	}
	
	// 计算成功率
	if stats.TotalExecutions > 0 {
		stats.SuccessRate = float64(stats.SuccessfulTests) / float64(stats.TotalExecutions) * 100
	}
	
	return &stats, nil
}

// 时间范围统计

// TimeRangeStats 时间范围统计
type TimeRangeStats struct {
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	NewDevices   int64     `json:"new_devices"`
	NewSessions  int64     `json:"new_sessions"`
	TotalActions int64     `json:"total_actions"`
	TotalTests   int64     `json:"total_tests"`
}

// GetTimeRangeStats 获取时间范围统计
func GetTimeRangeStats(db *gorm.DB, startTime, endTime time.Time) (*TimeRangeStats, error) {
	stats := &TimeRangeStats{
		StartTime: startTime,
		EndTime:   endTime,
	}
	
	// 新增设备数
	if err := db.Model(&AndroidDevice{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&stats.NewDevices).Error; err != nil {
		return nil, err
	}
	
	// 新增会话数
	if err := db.Model(&DeviceSession{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&stats.NewSessions).Error; err != nil {
		return nil, err
	}
	
	// 操作总数
	if err := db.Model(&UIAction{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&stats.TotalActions).Error; err != nil {
		return nil, err
	}
	
	// 测试执行总数
	if err := db.Model(&UITestExecution{}).
		Where("created_at BETWEEN ? AND ?", startTime, endTime).
		Count(&stats.TotalTests).Error; err != nil {
		return nil, err
	}
	
	return stats, nil
}