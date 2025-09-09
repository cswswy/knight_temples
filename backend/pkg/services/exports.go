// Package services 提供Android设备服务管理功能
// 包含Scrcpy视频流、UIAutomator UI自动化、设备控制等核心服务
package services

import (
	"github.com/knight_temples/backend/pkg/services/devicecontrol"
	"github.com/knight_temples/backend/pkg/services/scrcpy"
	"github.com/knight_temples/backend/pkg/services/uiautomator"
)

// 导出子包的主要类型和函数，方便统一调用

// Scrcpy服务类型
type (
	ScrcpyService        = scrcpy.Service
	ScrcpyManager        = scrcpy.Manager
	ScrcpyConfig         = scrcpy.Config
	ScrcpyStreamStats    = scrcpy.StreamStats
)

// UIAutomator服务类型
type (
	UIAutomatorService      = uiautomator.Service
	UIAutomatorManager      = uiautomator.Manager
	UIAutomatorConfig       = uiautomator.Config
	UIAutomatorServiceStats = uiautomator.ServiceStats
	UINode                  = uiautomator.UINode
	UITreeData              = uiautomator.UITreeData
	ActionResult            = uiautomator.ActionResult
	ActionType              = uiautomator.ActionType
)

// DeviceControl服务类型
type (
	DeviceControlService  = devicecontrol.Service
	DeviceControlManager  = devicecontrol.Manager
	DeviceControlConfig   = devicecontrol.Config
	DeviceControlStats    = devicecontrol.ControlStats
	Command               = devicecontrol.Command
	CommandType           = devicecontrol.CommandType
	CommandResponse       = devicecontrol.CommandResponse
)

// 默认配置创建函数
var (
	DefaultScrcpyConfig        = scrcpy.DefaultConfig
	DefaultUIAutomatorConfig   = uiautomator.DefaultConfig
	DefaultDeviceControlConfig = devicecontrol.DefaultConfig
)

// 服务创建函数
var (
	NewScrcpyService        = scrcpy.NewService
	NewScrcpyManager        = scrcpy.NewManager
	NewUIAutomatorService   = uiautomator.NewService
	NewUIAutomatorManager   = uiautomator.NewManager
	NewDeviceControlService = devicecontrol.NewService
	NewDeviceControlManager = devicecontrol.NewManager
)

// 常量导出
const (
	// Scrcpy相关常量（如果有的话）
	
	// UIAutomator操作类型
	UIActionClick      = uiautomator.ActionClick
	UIActionLongClick  = uiautomator.ActionLongClick
	UIActionSwipe      = uiautomator.ActionSwipe
	UIActionInput      = uiautomator.ActionInput
	UIActionKeyPress   = uiautomator.ActionKeyPress
	UIActionScroll     = uiautomator.ActionScroll
	UIActionScreenshot = uiautomator.ActionScreenshot
	UIActionGetUITree  = uiautomator.ActionGetUITree
	UIActionFindElement = uiautomator.ActionFindElement
	
	// DeviceControl命令类型
	DeviceCommandShell         = devicecontrol.CommandShell
	DeviceCommandReboot        = devicecontrol.CommandReboot
	DeviceCommandShutdown      = devicecontrol.CommandShutdown
	DeviceCommandScreenOn      = devicecontrol.CommandScreenOn
	DeviceCommandScreenOff     = devicecontrol.CommandScreenOff
	DeviceCommandVolumeUp      = devicecontrol.CommandVolumeUp
	DeviceCommandVolumeDown    = devicecontrol.CommandVolumeDown
	DeviceCommandVolumeSet     = devicecontrol.CommandVolumeSet
	DeviceCommandWifiOn        = devicecontrol.CommandWifiOn
	DeviceCommandWifiOff       = devicecontrol.CommandWifiOff
	DeviceCommandAppStart      = devicecontrol.CommandAppStart
	DeviceCommandAppStop       = devicecontrol.CommandAppStop
	DeviceCommandAppInstall    = devicecontrol.CommandAppInstall
	DeviceCommandDeviceInfo    = devicecontrol.CommandDeviceInfo
	DeviceCommandBatteryInfo   = devicecontrol.CommandBatteryInfo
	DeviceCommandStorageInfo   = devicecontrol.CommandStorageInfo
	DeviceCommandMemoryInfo    = devicecontrol.CommandMemoryInfo
	DeviceCommandCPUInfo       = devicecontrol.CommandCPUInfo
)