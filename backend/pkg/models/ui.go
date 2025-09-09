package models

import (
	"time"

	"gorm.io/gorm"
)

// UITree UI树结构模型
type UITree struct {
	BaseModel
	DeviceID      uint            `json:"device_id" gorm:"not null;comment:设备ID"`
	SessionID     string          `json:"session_id" gorm:"not null;comment:会话ID"`
	TreeHash      string          `json:"tree_hash" gorm:"uniqueIndex;not null;comment:UI树哈希值"`
	RootNodeID    string          `json:"root_node_id" gorm:"not null;comment:根节点ID"`
	ScreenWidth   int             `json:"screen_width" gorm:"comment:屏幕宽度"`
	ScreenHeight  int             `json:"screen_height" gorm:"comment:屏幕高度"`
	Density       float32         `json:"density" gorm:"comment:屏幕密度"`
	Orientation   DeviceOrientation `json:"orientation" gorm:"comment:设备方向"`
	CurrentApp    string          `json:"current_app" gorm:"comment:当前应用包名"`
	CurrentActivity string        `json:"current_activity" gorm:"comment:当前Activity"`
	WindowInfo    JSON            `json:"window_info" gorm:"type:json;comment:窗口信息"`
	SystemInfo    JSON            `json:"system_info" gorm:"type:json;comment:系统信息"`
	ParseDuration int64           `json:"parse_duration" gorm:"comment:解析耗时(毫秒)"`
	NodeCount     int             `json:"node_count" gorm:"comment:节点总数"`
	MaxDepth      int             `json:"max_depth" gorm:"comment:最大深度"`
	CacheKey      string          `json:"cache_key" gorm:"comment:缓存键"`
	ExpiresAt     *time.Time      `json:"expires_at,omitempty" gorm:"comment:过期时间"`
	Metadata      JSON            `json:"metadata" gorm:"type:json;comment:元数据"`
	
	// 关联数据
	Device AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Nodes  []UINode      `json:"nodes,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// UINode UI节点模型
type UINode struct {
	BaseModel
	UITreeID     uint      `json:"ui_tree_id" gorm:"not null;comment:UI树ID"`
	NodeID       string    `json:"node_id" gorm:"not null;comment:节点ID"`
	ParentID     *string   `json:"parent_id,omitempty" gorm:"comment:父节点ID"`
	ClassName    string    `json:"class_name" gorm:"not null;comment:类名"`
	Text         *string   `json:"text,omitempty" gorm:"comment:文本内容"`
	ResourceID   *string   `json:"resource_id,omitempty" gorm:"comment:资源ID"`
	ContentDesc  *string   `json:"content_desc,omitempty" gorm:"comment:内容描述"`
	PackageName  string    `json:"package_name" gorm:"comment:包名"`
	Bounds       UIBounds  `json:"bounds" gorm:"embedded;comment:边界坐标"`
	Center       UIPoint   `json:"center" gorm:"embedded;comment:中心点"`
	Attributes   JSON      `json:"attributes" gorm:"type:json;comment:节点属性"`
	Depth        int       `json:"depth" gorm:"comment:深度"`
	Index        int       `json:"index" gorm:"comment:在父节点中的索引"`
	XPath        string    `json:"xpath" gorm:"comment:XPath路径"`
	CSSSelector  string    `json:"css_selector" gorm:"comment:CSS选择器"`
	UISelector   string    `json:"ui_selector" gorm:"comment:UIAutomator选择器"`
	IsLeaf       bool      `json:"is_leaf" gorm:"default:false;comment:是否为叶子节点"`
	IsVisible    bool      `json:"is_visible" gorm:"default:true;comment:是否可见"`
	IsClickable  bool      `json:"is_clickable" gorm:"default:false;comment:是否可点击"`
	IsEnabled    bool      `json:"is_enabled" gorm:"default:true;comment:是否启用"`
	IsFocusable  bool      `json:"is_focusable" gorm:"default:false;comment:是否可获得焦点"`
	IsSelected   bool      `json:"is_selected" gorm:"default:false;comment:是否已选择"`
	IsScrollable bool      `json:"is_scrollable" gorm:"default:false;comment:是否可滚动"`
	IsEditable   bool      `json:"is_editable" gorm:"default:false;comment:是否可编辑"`
	IsPassword   bool      `json:"is_password" gorm:"default:false;comment:是否为密码字段"`
	Screenshot   *string   `json:"screenshot,omitempty" gorm:"comment:节点截图路径"`
	Metadata     JSON      `json:"metadata" gorm:"type:json;comment:节点元数据"`
	
	// 外键关联
	UITree   UITree     `json:"ui_tree,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Children []UINode   `json:"children,omitempty" gorm:"foreignKey:ParentID;references:NodeID"`
	Parent   *UINode    `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Actions  []UIAction `json:"actions,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// UIBounds UI边界坐标
type UIBounds struct {
	Left   int `json:"left" gorm:"comment:左边界"`
	Top    int `json:"top" gorm:"comment:上边界"`
	Right  int `json:"right" gorm:"comment:右边界"`
	Bottom int `json:"bottom" gorm:"comment:下边界"`
	Width  int `json:"width" gorm:"comment:宽度"`
	Height int `json:"height" gorm:"comment:高度"`
}

// UIPoint UI坐标点
type UIPoint struct {
	X int `json:"x" gorm:"comment:X坐标"`
	Y int `json:"y" gorm:"comment:Y坐标"`
}

// UIAction UI操作记录
type UIAction struct {
	BaseModel
	DeviceID     uint           `json:"device_id" gorm:"not null;comment:设备ID"`
	SessionID    string         `json:"session_id" gorm:"not null;comment:会话ID"`
	UINodeID     *uint          `json:"ui_node_id,omitempty" gorm:"comment:UI节点ID"`
	ActionType   UIActionType   `json:"action_type" gorm:"not null;comment:操作类型"`
	ActionMethod string         `json:"action_method" gorm:"comment:操作方法"`
	Target       JSON           `json:"target" gorm:"type:json;comment:操作目标"`
	Parameters   JSON           `json:"parameters" gorm:"type:json;comment:操作参数"`
	Coordinates  *UIPoint       `json:"coordinates,omitempty" gorm:"embedded;comment:操作坐标"`
	Status       ActionStatus   `json:"status" gorm:"not null;comment:操作状态"`
	Result       JSON           `json:"result" gorm:"type:json;comment:操作结果"`
	Duration     int64          `json:"duration" gorm:"comment:操作耗时(毫秒)"`
	ErrorMessage *string        `json:"error_message,omitempty" gorm:"comment:错误消息"`
	Screenshot   *string        `json:"screenshot,omitempty" gorm:"comment:操作前截图"`
	ExecutedAt   time.Time      `json:"executed_at" gorm:"comment:执行时间"`
	UserID       string         `json:"user_id" gorm:"comment:执行用户ID"`
	Metadata     JSON           `json:"metadata" gorm:"type:json;comment:操作元数据"`
	
	// 外键关联
	Device AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	UINode *UINode       `json:"ui_node,omitempty" gorm:"constraint:OnDelete:SET NULL"`
}

// UIActionType UI操作类型枚举
type UIActionType string

const (
	ActionTypeClick         UIActionType = "click"          // 点击
	ActionTypeLongClick     UIActionType = "long_click"     // 长按
	ActionTypeDoubleClick   UIActionType = "double_click"   // 双击
	ActionTypeSwipe         UIActionType = "swipe"          // 滑动
	ActionTypeScroll        UIActionType = "scroll"         // 滚动
	ActionTypeInput         UIActionType = "input"          // 输入文本
	ActionTypeClear         UIActionType = "clear"          // 清除文本
	ActionTypeSelect        UIActionType = "select"         // 选择
	ActionTypeDrag          UIActionType = "drag"           // 拖拽
	ActionTypePinch         UIActionType = "pinch"          // 缩放
	ActionTypeKeypress      UIActionType = "keypress"       // 按键
	ActionTypeWait          UIActionType = "wait"           // 等待
	ActionTypeScreenshot    UIActionType = "screenshot"     // 截图
	ActionTypeAssert        UIActionType = "assert"         // 断言
	ActionTypeCustom        UIActionType = "custom"         // 自定义操作
)

// ActionStatus 操作状态枚举
type ActionStatus string

const (
	ActionStatusPending    ActionStatus = "pending"     // 待执行
	ActionStatusExecuting  ActionStatus = "executing"   // 执行中
	ActionStatusSuccess    ActionStatus = "success"     // 成功
	ActionStatusFailed     ActionStatus = "failed"      // 失败
	ActionStatusSkipped    ActionStatus = "skipped"     // 跳过
	ActionStatusTimeout    ActionStatus = "timeout"     // 超时
)

// UITestCase UI测试用例模型
type UITestCase struct {
	BaseModel
	Name         string          `json:"name" gorm:"not null;comment:测试用例名称"`
	Description  string          `json:"description" gorm:"comment:测试用例描述"`
	Category     string          `json:"category" gorm:"comment:测试分类"`
	Priority     TestPriority    `json:"priority" gorm:"default:'medium';comment:优先级"`
	Status       TestCaseStatus  `json:"status" gorm:"default:'draft';comment:测试用例状态"`
	Tags         JSON            `json:"tags" gorm:"type:json;comment:标签"`
	Preconditions JSON           `json:"preconditions" gorm:"type:json;comment:前置条件"`
	Steps        JSON            `json:"steps" gorm:"type:json;comment:测试步骤"`
	Expectations JSON            `json:"expectations" gorm:"type:json;comment:期望结果"`
	Config       JSON            `json:"config" gorm:"type:json;comment:测试配置"`
	CreatedBy    string          `json:"created_by" gorm:"comment:创建者"`
	UpdatedBy    string          `json:"updated_by" gorm:"comment:更新者"`
	Metadata     JSON            `json:"metadata" gorm:"type:json;comment:元数据"`
	
	// 关联数据
	Executions []UITestExecution `json:"executions,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// TestPriority 测试优先级枚举
type TestPriority string

const (
	TestPriorityLow      TestPriority = "low"      // 低优先级
	TestPriorityMedium   TestPriority = "medium"   // 中等优先级
	TestPriorityHigh     TestPriority = "high"     // 高优先级
	TestPriorityCritical TestPriority = "critical" // 关键优先级
)

// TestCaseStatus 测试用例状态枚举
type TestCaseStatus string

const (
	TestCaseStatusDraft     TestCaseStatus = "draft"     // 草稿
	TestCaseStatusActive    TestCaseStatus = "active"    // 激活
	TestCaseStatusInactive  TestCaseStatus = "inactive"  // 非激活
	TestCaseStatusArchived  TestCaseStatus = "archived"  // 归档
	TestCaseStatusDeprecated TestCaseStatus = "deprecated" // 废弃
)

// UITestExecution UI测试执行记录
type UITestExecution struct {
	BaseModel
	TestCaseID   uint               `json:"test_case_id" gorm:"not null;comment:测试用例ID"`
	DeviceID     uint               `json:"device_id" gorm:"not null;comment:设备ID"`
	ExecutionID  string             `json:"execution_id" gorm:"uniqueIndex;not null;comment:执行ID"`
	Status       TestExecutionStatus `json:"status" gorm:"not null;comment:执行状态"`
	StartTime    time.Time          `json:"start_time" gorm:"comment:开始时间"`
	EndTime      *time.Time         `json:"end_time,omitempty" gorm:"comment:结束时间"`
	Duration     int64              `json:"duration" gorm:"comment:执行时长(毫秒)"`
	TotalSteps   int                `json:"total_steps" gorm:"comment:总步骤数"`
	PassedSteps  int                `json:"passed_steps" gorm:"comment:通过步骤数"`
	FailedSteps  int                `json:"failed_steps" gorm:"comment:失败步骤数"`
	SkippedSteps int                `json:"skipped_steps" gorm:"comment:跳过步骤数"`
	Results      JSON               `json:"results" gorm:"type:json;comment:执行结果"`
	ErrorLogs    JSON               `json:"error_logs" gorm:"type:json;comment:错误日志"`
	Screenshots  JSON               `json:"screenshots" gorm:"type:json;comment:截图记录"`
	Environment  JSON               `json:"environment" gorm:"type:json;comment:执行环境"`
	ExecutedBy   string             `json:"executed_by" gorm:"comment:执行人"`
	Metadata     JSON               `json:"metadata" gorm:"type:json;comment:执行元数据"`
	
	// 外键关联
	TestCase UITestCase    `json:"test_case,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Device   AndroidDevice `json:"device,omitempty" gorm:"constraint:OnDelete:CASCADE"`
	Actions  []UIAction    `json:"actions,omitempty" gorm:"constraint:OnDelete:CASCADE"`
}

// TestExecutionStatus 测试执行状态枚举
type TestExecutionStatus string

const (
	TestExecutionStatusQueued     TestExecutionStatus = "queued"     // 排队中
	TestExecutionStatusRunning    TestExecutionStatus = "running"    // 执行中
	TestExecutionStatusPassed     TestExecutionStatus = "passed"     // 通过
	TestExecutionStatusFailed     TestExecutionStatus = "failed"     // 失败
	TestExecutionStatusCancelled  TestExecutionStatus = "cancelled"  // 已取消
	TestExecutionStatusTimeout    TestExecutionStatus = "timeout"    // 超时
	TestExecutionStatusError      TestExecutionStatus = "error"      // 错误
)

// TableName 指定表名
func (UITree) TableName() string {
	return "ui_trees"
}

func (UINode) TableName() string {
	return "ui_nodes"
}

func (UIAction) TableName() string {
	return "ui_actions"
}

func (UITestCase) TableName() string {
	return "ui_test_cases"
}

func (UITestExecution) TableName() string {
	return "ui_test_executions"
}

// BeforeCreate GORM钩子 - 创建前
func (t *UITree) BeforeCreate(tx *gorm.DB) error {
	if t.WindowInfo == nil {
		t.WindowInfo = make(JSON)
	}
	if t.SystemInfo == nil {
		t.SystemInfo = make(JSON)
	}
	if t.Metadata == nil {
		t.Metadata = make(JSON)
	}
	return nil
}

func (n *UINode) BeforeCreate(tx *gorm.DB) error {
	if n.Attributes == nil {
		n.Attributes = make(JSON)
	}
	if n.Metadata == nil {
		n.Metadata = make(JSON)
	}
	
	// 计算边界宽高
	n.Bounds.Width = n.Bounds.Right - n.Bounds.Left
	n.Bounds.Height = n.Bounds.Bottom - n.Bounds.Top
	
	// 计算中心点
	n.Center.X = (n.Bounds.Left + n.Bounds.Right) / 2
	n.Center.Y = (n.Bounds.Top + n.Bounds.Bottom) / 2
	
	return nil
}

func (a *UIAction) BeforeCreate(tx *gorm.DB) error {
	if a.Parameters == nil {
		a.Parameters = make(JSON)
	}
	if a.Result == nil {
		a.Result = make(JSON)
	}
	if a.Metadata == nil {
		a.Metadata = make(JSON)
	}
	if a.ExecutedAt.IsZero() {
		a.ExecutedAt = time.Now()
	}
	return nil
}

// IsClickableNode 判断节点是否可点击
func (n *UINode) IsClickableNode() bool {
	return n.IsClickable && n.IsEnabled && n.IsVisible
}

// GetBoundsArea 获取节点面积
func (n *UINode) GetBoundsArea() int {
	return n.Bounds.Width * n.Bounds.Height
}

// IsWithinBounds 判断坐标是否在节点范围内
func (n *UINode) IsWithinBounds(x, y int) bool {
	return x >= n.Bounds.Left && x <= n.Bounds.Right &&
		   y >= n.Bounds.Top && y <= n.Bounds.Bottom
}

// GetDepthLevel 获取节点深度级别描述
func (n *UINode) GetDepthLevel() string {
	switch {
	case n.Depth <= 3:
		return "shallow"
	case n.Depth <= 7:
		return "medium"
	default:
		return "deep"
	}
}

// MarkActionComplete 标记操作完成
func (a *UIAction) MarkActionComplete(duration time.Duration, result JSON) error {
	a.Status = ActionStatusSuccess
	a.Duration = duration.Milliseconds()
	a.Result = result
	return nil
}

// MarkActionFailed 标记操作失败
func (a *UIAction) MarkActionFailed(duration time.Duration, errMsg string) error {
	a.Status = ActionStatusFailed
	a.Duration = duration.Milliseconds()
	a.ErrorMessage = &errMsg
	return nil
}

// GetSuccessRate 获取测试用例成功率
func (tc *UITestCase) GetSuccessRate(tx *gorm.DB) (float64, error) {
	var total, passed int64
	
	// 获取总执行次数
	if err := tx.Model(&UITestExecution{}).
		Where("test_case_id = ?", tc.ID).
		Count(&total).Error; err != nil {
		return 0, err
	}
	
	if total == 0 {
		return 0, nil
	}
	
	// 获取成功执行次数
	if err := tx.Model(&UITestExecution{}).
		Where("test_case_id = ? AND status = ?", tc.ID, TestExecutionStatusPassed).
		Count(&passed).Error; err != nil {
		return 0, err
	}
	
	return float64(passed) / float64(total) * 100, nil
}

// GetAverageDuration 获取平均执行时长
func (tc *UITestCase) GetAverageDuration(tx *gorm.DB) (float64, error) {
	var avgDuration sql.NullFloat64
	
	err := tx.Model(&UITestExecution{}).
		Where("test_case_id = ? AND status = ?", tc.ID, TestExecutionStatusPassed).
		Select("AVG(duration)").
		Scan(&avgDuration).Error
	
	if err != nil {
		return 0, err
	}
	
	if avgDuration.Valid {
		return avgDuration.Float64, nil
	}
	
	return 0, nil
}