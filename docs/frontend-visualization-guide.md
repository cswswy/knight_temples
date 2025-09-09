# Android Root设备前端可视化界面开发指南

本指南专注于Android Root设备的前端UI分析平台，通过WebSocket + WebRTC双协议通信实现高性能实时屏幕传输、精确UI控件解析和可视化交互操作。

## 项目配置和依赖

### 1. 项目初始化
```bash
# 创建 React + TypeScript 项目
npm create vite@latest android-ui-frontend -- --template react-ts
cd android-ui-frontend

# 安装核心依赖
npm install

# 安装额外依赖 - 针对Android Root设备优化
npm install @types/fabric
npm install fabric                    # Canvas 操作库
npm install socket.io-client          # WebSocket 客户端
npm install simple-peer               # WebRTC P2P连接
npm install @types/simple-peer        # WebRTC类型定义
npm install antd @ant-design/icons    # UI 组件库
npm install zustand                   # 状态管理
npm install react-hotkeys-hook        # 快捷键处理
npm install html2canvas               # 截图功能
npm install lodash @types/lodash      # 工具库
npm install uuid @types/uuid          # UUID 生成
npm install h264-mp4-encoder          # H.264解码支持

# 开发依赖
npm install -D @types/react @types/react-dom
npm install -D eslint @typescript-eslint/parser
npm install -D prettier
```

### 2. Vite 配置 - Android Root设备优化
```typescript
// vite.config.ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
      '@components': path.resolve(__dirname, './src/components'),
      '@hooks': path.resolve(__dirname, './src/hooks'),
      '@stores': path.resolve(__dirname, './src/stores'),
      '@types': path.resolve(__dirname, './src/types'),
      '@services': path.resolve(__dirname, './src/services'),
      '@utils': path.resolve(__dirname, './src/utils'),
      '@webrtc': path.resolve(__dirname, './src/webrtc'),
      '@h264': path.resolve(__dirname, './src/h264'),
    },
  },
  server: {
    port: 3000,
    https: true,  // WebRTC需要HTTPS环境
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
        changeOrigin: true,
      },
      '/webrtc': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          vendor: ['react', 'react-dom'],
          ui: ['antd', '@ant-design/icons'],
          canvas: ['fabric'],
          socket: ['socket.io-client'],
          webrtc: ['simple-peer'],          // WebRTC相关
          video: ['h264-mp4-encoder'],      // H.264解码
        },
      },
    },
  },
  define: {
    global: 'globalThis',  // WebRTC兼容性
  },
})
```

## 数据类型定义 - Android Root设备专用

### 1. Android Root设备和UI相关类型
```typescript
// src/types/android-device.ts
export interface AndroidRootDevice {
  id: string;
  serial: string;                      // ADB序列号
  model: string;
  androidVersion: string;
  status: 'connected' | 'disconnected' | 'error';
  lastSeen: string;
  
  // Root权限信息
  rootStatus: boolean;                 // Root权限状态
  suBinary: string;                    // su二进制路径
  busyboxAvailable: boolean;           // Busybox可用性
  selinuxStatus: string;               // SELinux状态
  
  // 服务端口
  scrcpyPort: number;                  // scrcpy服务端口
  uiautomatorPort: number;             // uiautomator2服务端口
  
  // 连接信息
  adbConnectionType: 'usb' | 'tcpip';  // ADB连接类型
}

export interface AndroidScreenInfo {
  width: number;
  height: number;
  density: number;
  scaledDensity: number;               // 缩放密度
  orientation: 'portrait' | 'landscape';
  rotation: 0 | 90 | 180 | 270;       // 屏幕旋转角度
}

// src/types/android-ui.ts
export interface AndroidUIBounds {
  left: number;
  top: number;
  right: number;
  bottom: number;
  width: number;                       // 计算宽度
  height: number;                      // 计算高度
}

export interface AndroidUIPoint {
  x: number;
  y: number;
}

export interface AndroidUIAttributes {
  enabled: boolean;
  focusable: boolean;
  focused: boolean;
  clickable: boolean;
  longClickable: boolean;
  scrollable: boolean;
  selected: boolean;
  checkable: boolean;
  checked: boolean;
  password: boolean;                   // 是否为密码输入框
  multiLine: boolean;                  // 是否为多行文本
  dismissable: boolean;                // 是否可关闭
  editable: boolean;                   // 是否可编辑
  contextClickable: boolean;           // 是否支持右键菜单
}

export interface AndroidRootEnhancedInfo {
  windowId: number;                    // Window ID (Root权限获取)
  layerType: string;                   // 图层类型
  viewIdResourceName: string;          // View资源名称
  isImportantForAccessibility: boolean; // 无障碍重要性
  isScreenReaderFocusable: boolean;    // 屏幕阅读器焦点
  isVisibleToUser: boolean;            // 用户可见性
  hasOnClickListeners: boolean;        // 是否有点击监听器
  isContextClickable: boolean;         // 是否支持上下文点击
  systemProcessPid: number;            // 系统进程PID (Root获取)
  windowToken: string;                 // Window Token
}

export interface AndroidUINode {
  id: string;
  className: string;
  text?: string;
  resourceId?: string;
  contentDescription?: string;
  packageName: string;                 // 所属应用包名
  bounds: AndroidUIBounds;
  center: AndroidUIPoint;
  attributes: AndroidUIAttributes;
  children: AndroidUINode[];
  parent?: string;
  depth: number;                       // 在UI树中的深度
  xpath: string;                       // 完整XPath路径
  cssSelector: string;                 // CSS选择器表达式
  uiautomatorSelector: string;         // UiAutomator2选择器
  rootEnhanced: AndroidRootEnhancedInfo; // Root特有信息
}

export interface AndroidUITree {
  deviceSerial: string;                // 设备序列号
  timestamp: number;
  screenSize: AndroidScreenInfo;
  orientation: 'portrait' | 'landscape';
  currentActivity: string;             // 当前Activity
  currentPackage: string;              // 当前应用包名
  rootNode: AndroidUINode;
  flatNodes: Map<string, AndroidUINode>;
  focusedNode?: string;                // 当前焦点节点
  windowInfo: {
    activeWindow: string;              // 活动窗口
    windowBounds: AndroidUIBounds;     // 窗口边界
    windowType: string;                // 窗口类型
    isKeyboardVisible: boolean;        // 键盘是否可见
  };
  systemInfo: {                        // 系统信息 (Root权限获取)
    availableMemory: number;           // 可用内存
    totalMemory: number;               // 总内存
    cpuUsage: number;                  // CPU使用率
    batteryLevel: number;              // 电池电量
  };
}

// src/types/android-screen.ts
export interface AndroidScreenFrame {
  timestamp: number;
  deviceSerial: string;                // Android设备序列号
  width: number;
  height: number;
  format: 'H264' | 'H265';             // scrcpy硬件编码格式
  data: ArrayBuffer;                   // 编码后的视频帧
  rotation: 0 | 90 | 180 | 270;
  bitrate: number;                     // 动态码率
  fps: number;                         // 实际帧率
  nalUnitType: number;                 // NAL单元类型
  isKeyFrame: boolean;                 // 是否为关键帧
}

export interface H264NALUnit {
  type: number;                        // NAL单元类型
  data: ArrayBuffer;                   // NAL单元数据
  isKeyFrame: boolean;                 // 是否为IDR帧
  timestamp: number;                   // 时间戳
}

export interface SelectionArea {
  startX: number;
  startY: number;
  endX: number;
  endY: number;
  width: number;
  height: number;
}

// src/types/android-communication.ts
export interface DualProtocolMessage {
  type: 'screen_frame' | 'ui_tree_update' | 'device_status' | 'control_command' | 'error';
  protocol: 'websocket' | 'webrtc';    // 通信协议选择
  deviceSerial: string;
  payload: AndroidScreenFrame | AndroidUITree | AndroidControlCommand | any;
  priority: 'high' | 'medium' | 'low'; // 消息优先级
  timestamp: number;
}

export interface AndroidControlCommand {
  type: 'click' | 'long_click' | 'swipe' | 'key_event' | 'text_input';
  deviceSerial: string;
  params: {
    x?: number;
    y?: number;
    fromX?: number;
    fromY?: number;
    toX?: number;
    toY?: number;
    text?: string;
    keyCode?: number;
    duration?: number;
  };
  timestamp: number;
}

export interface WebRTCConfig {
  iceServers: RTCIceServer[];
  videoCodec: 'H264' | 'VP8' | 'VP9';
  audioBitrate?: number;
  videoBitrate?: number;
  frameRate?: number;
}

export interface WebSocketConfig {
  url: string;
  reconnectInterval: number;
  maxReconnectAttempts: number;
  heartbeatInterval: number;
}
```

## 状态管理 - Android Root设备专用

### 1. Android设备状态管理
```typescript
// src/stores/androidDeviceStore.ts
import { create } from 'zustand';
import { AndroidRootDevice, AndroidUITree } from '@types/android-device';

interface AndroidDeviceState {
  // Android Root设备列表
  devices: AndroidRootDevice[];
  selectedDeviceSerial: string | null;
  
  // UI树状态
  uiTrees: Map<string, AndroidUITree>;
  selectedNodeId: string | null;
  
  // Root连接状态
  rootConnectionStatus: Map<string, boolean>;
  scrcpyConnectionStatus: Map<string, boolean>;
  uiautomatorConnectionStatus: Map<string, boolean>;
  
  // 双协议连接状态
  webSocketStatus: Map<string, boolean>;
  webRTCStatus: Map<string, boolean>;
  
  // Actions
  setDevices: (devices: AndroidRootDevice[]) => void;
  selectDevice: (deviceSerial: string) => void;
  updateDeviceRootStatus: (deviceSerial: string, rootStatus: boolean) => void;
  
  setUITree: (deviceSerial: string, uiTree: AndroidUITree) => void;
  selectNode: (nodeId: string | null) => void;
  
  setRootConnectionStatus: (deviceSerial: string, connected: boolean) => void;
  setScrcpyConnectionStatus: (deviceSerial: string, connected: boolean) => void;
  setUiautomatorConnectionStatus: (deviceSerial: string, connected: boolean) => void;
  
  setWebSocketStatus: (deviceSerial: string, connected: boolean) => void;
  setWebRTCStatus: (deviceSerial: string, connected: boolean) => void;
}

export const useAndroidDeviceStore = create<AndroidDeviceState>((set, get) => ({
  devices: [],
  selectedDeviceSerial: null,
  uiTrees: new Map(),
  selectedNodeId: null,
  rootConnectionStatus: new Map(),
  scrcpyConnectionStatus: new Map(),
  uiautomatorConnectionStatus: new Map(),
  webSocketStatus: new Map(),
  webRTCStatus: new Map(),
  
  setDevices: (devices) => set({ devices }),
  
  selectDevice: (deviceSerial) => set({ 
    selectedDeviceSerial: deviceSerial,
    selectedNodeId: null 
  }),
  
  updateDeviceRootStatus: (deviceSerial, rootStatus) => set((state) => ({
    devices: state.devices.map(device =>
      device.serial === deviceSerial ? { ...device, rootStatus } : device
    )
  })),
  
  setUITree: (deviceSerial, uiTree) => set((state) => {
    const newUITrees = new Map(state.uiTrees);
    newUITrees.set(deviceSerial, uiTree);
    return { uiTrees: newUITrees };
  }),
  
  selectNode: (nodeId) => set({ selectedNodeId: nodeId }),
  
  setRootConnectionStatus: (deviceSerial, connected) => set((state) => {
    const newStatus = new Map(state.rootConnectionStatus);
    newStatus.set(deviceSerial, connected);
    return { rootConnectionStatus: newStatus };
  }),
  
  setScrcpyConnectionStatus: (deviceSerial, connected) => set((state) => {
    const newStatus = new Map(state.scrcpyConnectionStatus);
    newStatus.set(deviceSerial, connected);
    return { scrcpyConnectionStatus: newStatus };
  }),
  
  setUiautomatorConnectionStatus: (deviceSerial, connected) => set((state) => {
    const newStatus = new Map(state.uiautomatorConnectionStatus);
    newStatus.set(deviceSerial, connected);
    return { uiautomatorConnectionStatus: newStatus };
  }),
  
  setWebSocketStatus: (deviceSerial, connected) => set((state) => {
    const newStatus = new Map(state.webSocketStatus);
    newStatus.set(deviceSerial, connected);
    return { webSocketStatus: newStatus };
  }),
  
  setWebRTCStatus: (deviceSerial, connected) => set((state) => {
    const newStatus = new Map(state.webRTCStatus);
    newStatus.set(deviceSerial, connected);
    return { webRTCStatus: newStatus };
  }),
}));
```

### 2. Android屏幕状态管理
```typescript
// src/stores/androidScreenStore.ts
import { create } from 'zustand';
import { AndroidScreenFrame, SelectionArea } from '@types/android-screen';

interface AndroidScreenState {
  // 屏幕帧数据
  currentFrame: AndroidScreenFrame | null;
  frameHistory: AndroidScreenFrame[];
  maxHistorySize: number;
  
  // H.264视频流状态
  h264DecoderReady: boolean;
  videoStats: {
    totalFrames: number;
    keyFrames: number;
    frameRate: number;
    bitrate: number;
    totalBytes: number;
  };
  
  // 选择区域
  isSelecting: boolean;
  selectionArea: SelectionArea | null;
  selectionMode: 'none' | 'area' | 'node';
  
  // 显示设置
  scale: number;
  showGrid: boolean;
  showNodeBounds: boolean;
  showRootInfo: boolean;           // 显示Root权限信息
  showPerformanceStats: boolean;   // 显示性能统计
  
  // 协议偏好设置
  preferredProtocol: 'websocket' | 'webrtc' | 'auto';
  protocolFallback: boolean;       // 协议自动降级
  
  // Actions
  updateFrame: (frame: AndroidScreenFrame) => void;
  updateVideoStats: (stats: Partial<typeof AndroidScreenState.prototype.videoStats>) => void;
  setH264DecoderReady: (ready: boolean) => void;
  
  setSelectionMode: (mode: 'none' | 'area' | 'node') => void;
  startSelection: (x: number, y: number) => void;
  updateSelection: (x: number, y: number) => void;
  finishSelection: () => SelectionArea | null;
  clearSelection: () => void;
  
  setScale: (scale: number) => void;
  toggleGrid: () => void;
  toggleNodeBounds: () => void;
  toggleRootInfo: () => void;
  togglePerformanceStats: () => void;
  
  setPreferredProtocol: (protocol: 'websocket' | 'webrtc' | 'auto') => void;
  setProtocolFallback: (enabled: boolean) => void;
}

export const useAndroidScreenStore = create<AndroidScreenState>((set, get) => ({
  currentFrame: null,
  frameHistory: [],
  maxHistorySize: 30,  // 增加历史帧数以支持H.264序列
  
  h264DecoderReady: false,
  videoStats: {
    totalFrames: 0,
    keyFrames: 0,
    frameRate: 0,
    bitrate: 0,
    totalBytes: 0,
  },
  
  isSelecting: false,
  selectionArea: null,
  selectionMode: 'none',
  
  scale: 1.0,
  showGrid: false,
  showNodeBounds: true,
  showRootInfo: true,
  showPerformanceStats: false,
  
  preferredProtocol: 'auto',
  protocolFallback: true,
  
  updateFrame: (frame) => set((state) => {
    const newHistory = [...state.frameHistory, frame];
    if (newHistory.length > state.maxHistorySize) {
      newHistory.shift();
    }
    
    // 更新视频统计
    const newStats = {
      ...state.videoStats,
      totalFrames: state.videoStats.totalFrames + 1,
      keyFrames: frame.isKeyFrame ? state.videoStats.keyFrames + 1 : state.videoStats.keyFrames,
      frameRate: frame.fps,
      bitrate: frame.bitrate,
      totalBytes: state.videoStats.totalBytes + frame.data.byteLength,
    };
    
    return {
      currentFrame: frame,
      frameHistory: newHistory,
      videoStats: newStats,
    };
  }),
  
  updateVideoStats: (stats) => set((state) => ({
    videoStats: { ...state.videoStats, ...stats }
  })),
  
  setH264DecoderReady: (ready) => set({ h264DecoderReady: ready }),
  
  setSelectionMode: (mode) => set({ 
    selectionMode: mode,
    selectionArea: null,
    isSelecting: false,
  }),
  
  startSelection: (x, y) => set({
    isSelecting: true,
    selectionArea: {
      startX: x,
      startY: y,
      endX: x,
      endY: y,
      width: 0,
      height: 0,
    }
  }),
  
  updateSelection: (x, y) => set((state) => {
    if (!state.selectionArea || !state.isSelecting) return state;
    
    const area = state.selectionArea;
    return {
      selectionArea: {
        ...area,
        endX: x,
        endY: y,
        width: Math.abs(x - area.startX),
        height: Math.abs(y - area.startY),
      }
    };
  }),
  
  finishSelection: () => {
    const { selectionArea, isSelecting } = get();
    if (!isSelecting || !selectionArea) return null;
    
    set({ isSelecting: false });
    return selectionArea;
  },
  
  clearSelection: () => set({
    selectionArea: null,
    isSelecting: false,
  }),
  
  setScale: (scale) => set({ scale: Math.max(0.1, Math.min(5.0, scale)) }), // 支持更大缩放
  
  toggleGrid: () => set((state) => ({ showGrid: !state.showGrid })),
  
  toggleNodeBounds: () => set((state) => ({ showNodeBounds: !state.showNodeBounds })),
  
  toggleRootInfo: () => set((state) => ({ showRootInfo: !state.showRootInfo })),
  
  togglePerformanceStats: () => set((state) => ({ showPerformanceStats: !state.showPerformanceStats })),
  
  setPreferredProtocol: (protocol) => set({ preferredProtocol: protocol }),
  
  setProtocolFallback: (enabled) => set({ protocolFallback: enabled }),
}));
```

## WebSocket + WebRTC 双协议通信

### 1. 双协议连接管理Hook
```typescript
// src/hooks/useDualProtocolConnection.ts
import { useEffect, useRef, useCallback, useState } from 'react';
import { io, Socket } from 'socket.io-client';
import Peer from 'simple-peer';
import { DualProtocolMessage, AndroidScreenFrame, AndroidControlCommand } from '@types/android-communication';

interface DualProtocolProps {
  deviceSerial: string;
  onScreenFrame?: (frame: AndroidScreenFrame) => void;
  onUITreeUpdate?: (tree: AndroidUITree) => void;
  onConnect?: () => void;
  onDisconnect?: () => void;
  autoReconnect?: boolean;
}

export const useDualProtocolConnection = ({
  deviceSerial,
  onScreenFrame,
  onUITreeUpdate,
  onConnect,
  onDisconnect,
  autoReconnect = true,
}: DualProtocolProps) => {
  const socketRef = useRef<Socket | null>(null);
  const peerRef = useRef<Peer.Instance | null>(null);
  const [isWebSocketConnected, setIsWebSocketConnected] = useState(false);
  const [isWebRTCConnected, setIsWebRTCConnected] = useState(false);
  const [connectionStats, setConnectionStats] = useState({
    wsLatency: 0,
    webrtcLatency: 0,
    videoFrameRate: 0,
    totalBytesReceived: 0,
  });
  
  // H.264解码器状态
  const h264DecoderRef = useRef<any>(null);
  const videoElementRef = useRef<HTMLVideoElement | null>(null);
  
  // WebSocket连接初始化
  const initializeWebSocket = useCallback(() => {
    if (socketRef.current?.connected) return;
    
    const socket = io(`/ws/android-device/${deviceSerial}`, {
      autoConnect: true,
      reconnection: autoReconnect,
      reconnectionAttempts: 10,
      reconnectionDelay: 1000,
      timeout: 10000,
      transports: ['websocket'],
    });
    
    socket.on('connect', () => {
      console.log('WebSocket connected to Android device:', deviceSerial);
      setIsWebSocketConnected(true);
      onConnect?.();
      
      // 请求WebRTC信令
      socket.emit('request_webrtc_signal', { deviceSerial });
    });
    
    socket.on('disconnect', () => {
      console.log('WebSocket disconnected from Android device:', deviceSerial);
      setIsWebSocketConnected(false);
      onDisconnect?.();
    });
    
    // 处理WebRTC信令
    socket.on('webrtc_offer', (data: { offer: RTCSessionDescriptionInit }) => {
      initializeWebRTC(data.offer);
    });
    
    // WebSocket消息处理
    socket.on('message', (message: DualProtocolMessage) => {
      const latency = Date.now() - message.timestamp;
      setConnectionStats(prev => ({ ...prev, wsLatency: latency }));
      
      switch (message.type) {
        case 'ui_tree_update':
          onUITreeUpdate?.(message.payload as AndroidUITree);
          break;
        case 'device_status':
          console.log('Android device status:', message.payload);
          break;
        default:
          break;
      }
    });
    
    socketRef.current = socket;
  }, [deviceSerial, autoReconnect, onConnect, onDisconnect, onUITreeUpdate]);
  
  // WebRTC连接初始化
  const initializeWebRTC = useCallback((offer: RTCSessionDescriptionInit) => {
    if (peerRef.current) return;
    
    const peer = new Peer({
      initiator: false,  // 作为接收方
      trickle: true,
      config: {
        iceServers: [
          { urls: 'stun:stun.l.google.com:19302' },
          { urls: 'stun:stun1.l.google.com:19302' },
        ],
      },
    });
    
    peer.on('signal', (data) => {
      // 发送WebRTC应答信号到后端
      if (socketRef.current) {
        socketRef.current.emit('webrtc_answer', {
          deviceSerial,
          answer: data,
        });
      }
    });
    
    peer.on('connect', () => {
      console.log('WebRTC connected to Android device:', deviceSerial);
      setIsWebRTCConnected(true);
    });
    
    peer.on('data', (data: ArrayBuffer) => {
      // 处理H.264视频流数据
      handleH264VideoData(data);
    });
    
    peer.on('stream', (stream: MediaStream) => {
      // 处理WebRTC媒体流
      if (videoElementRef.current) {
        videoElementRef.current.srcObject = stream;
        videoElementRef.current.play().catch(console.error);
      }
    });
    
    peer.on('error', (error) => {
      console.error('WebRTC connection error:', error);
      setIsWebRTCConnected(false);
    });
    
    peer.on('close', () => {
      console.log('WebRTC connection closed');
      setIsWebRTCConnected(false);
    });
    
    // 处理服务端offer
    peer.signal(offer);
    peerRef.current = peer;
  }, [deviceSerial]);
  
  // H.264视频数据处理
  const handleH264VideoData = useCallback((data: ArrayBuffer) => {
    try {
      // 解析H.264 NAL单元
      const nalUnits = parseH264NALUnits(data);
      
      nalUnits.forEach((nalUnit) => {
        const frame: AndroidScreenFrame = {
          timestamp: Date.now(),
          deviceSerial,
          width: 0,  // 从SPS中解析
          height: 0, // 从SPS中解析
          format: 'H264',
          data: nalUnit.data,
          rotation: 0,
          bitrate: 0,
          fps: 0,
          nalUnitType: nalUnit.type,
          isKeyFrame: nalUnit.isKeyFrame,
        };
        
        onScreenFrame?.(frame);
        
        // 更新帧率统计
        setConnectionStats(prev => ({
          ...prev,
          videoFrameRate: prev.videoFrameRate + 1,
          totalBytesReceived: prev.totalBytesReceived + data.byteLength,
        }));
      });
    } catch (error) {
      console.error('Failed to process H.264 data:', error);
    }
  }, [deviceSerial, onScreenFrame]);
  
  // H.264 NAL单元解析
  const parseH264NALUnits = (data: ArrayBuffer) => {
    const nalUnits: any[] = [];
    const uint8Array = new Uint8Array(data);
    const startCode = [0x00, 0x00, 0x00, 0x01];
    
    let startIndex = 0;
    
    while (startIndex < uint8Array.length - 4) {
      // 查找起始码
      const startPos = findStartCode(uint8Array, startIndex, startCode);
      if (startPos === -1) break;
      
      // 查找下一个起始码
      const nextStartPos = findStartCode(uint8Array, startPos + 4, startCode);
      const endPos = nextStartPos === -1 ? uint8Array.length : nextStartPos;
      
      // 提取NAL单元
      const nalData = uint8Array.slice(startPos + 4, endPos);
      if (nalData.length > 0) {
        const nalType = nalData[0] & 0x1F;
        nalUnits.push({
          type: nalType,
          data: nalData.buffer.slice(nalData.byteOffset, nalData.byteOffset + nalData.byteLength),
          isKeyFrame: nalType === 5, // IDR帧
          timestamp: Date.now(),
        });
      }
      
      startIndex = endPos;
    }
    
    return nalUnits;
  };
  
  // 查找起始码
  const findStartCode = (data: Uint8Array, startIndex: number, startCode: number[]) => {
    for (let i = startIndex; i <= data.length - startCode.length; i++) {
      let found = true;
      for (let j = 0; j < startCode.length; j++) {
        if (data[i + j] !== startCode[j]) {
          found = false;
          break;
        }
      }
      if (found) return i;
    }
    return -1;
  };
  
  // 发送控制命令 (通过WebSocket发送低延迟命令)
  const sendControlCommand = useCallback((command: AndroidControlCommand) => {
    if (socketRef.current?.connected) {
      const message: DualProtocolMessage = {
        type: 'control_command',
        protocol: 'websocket',  // 控制命令使用WebSocket
        deviceSerial,
        payload: command,
        priority: 'high',
        timestamp: Date.now(),
      };
      
      socketRef.current.emit('android_control', message);
    }
  }, [deviceSerial]);
  
  // 断开连接
  const disconnect = useCallback(() => {
    if (peerRef.current) {
      peerRef.current.destroy();
      peerRef.current = null;
      setIsWebRTCConnected(false);
    }
    
    if (socketRef.current) {
      socketRef.current.disconnect();
      socketRef.current = null;
      setIsWebSocketConnected(false);
    }
  }, []);
  
  // 初始化连接
  useEffect(() => {
    initializeWebSocket();
    
    return () => {
      disconnect();
    };
  }, [initializeWebSocket, disconnect]);
  
  // 连接状态统计更新
  useEffect(() => {
    const statsInterval = setInterval(() => {
      setConnectionStats(prev => ({ ...prev, videoFrameRate: 0 })); // 重置帧率计数
    }, 1000);
    
    return () => clearInterval(statsInterval);
  }, []);
  
  return {
    isWebSocketConnected,
    isWebRTCConnected,
    connectionStats,
    sendControlCommand,
    disconnect,
    videoElementRef,  // 用于WebRTC视频显示
  };
};
```

## 核心可视化组件

### 1. Android Root设备屏幕预览组件
```typescript
// src/components/AndroidDeviceScreen/AndroidDeviceScreen.tsx
import React, { useRef, useEffect, useCallback, useState } from 'react';
import { Spin, Tag } from 'antd';
import { useDualProtocolConnection } from '@hooks/useDualProtocolConnection';
import { useAndroidDeviceStore } from '@stores/androidDeviceStore';
import { useAndroidScreenStore } from '@stores/androidScreenStore';
import { AndroidScreenFrame, AndroidUINode, AndroidUITree, SelectionArea } from '@types/android-screen';
import { H264CanvasRenderer } from './H264CanvasRenderer';
import { AndroidNodeHighlight } from './AndroidNodeHighlight';
import { AndroidSelectionOverlay } from './AndroidSelectionOverlay';
import './AndroidDeviceScreen.css';

interface AndroidDeviceScreenProps {
  deviceSerial: string;
  className?: string;
  onNodeClick?: (node: AndroidUINode) => void;
  onAreaSelect?: (area: SelectionArea) => void;
}

export const AndroidDeviceScreen: React.FC<AndroidDeviceScreenProps> = ({
  deviceSerial,
  className,
  onNodeClick,
  onAreaSelect,
}) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [connectionStatus, setConnectionStatus] = useState<'connecting' | 'websocket' | 'webrtc' | 'error'>('connecting');
  
  // Android设备状态管理
  const { 
    selectedNodeId, 
    uiTrees, 
    selectNode,
    selectedDeviceSerial,
    rootConnectionStatus,
    scrcpyConnectionStatus,
    uiautomatorConnectionStatus 
  } = useAndroidDeviceStore();
  
  const {
    currentFrame,
    selectionMode,
    selectionArea,
    scale,
    showNodeBounds,
    showRootInfo,
    showPerformanceStats,
    h264DecoderReady,
    videoStats,
    updateFrame,
    startSelection,
    updateSelection,
    finishSelection,
    setH264DecoderReady,
  } = useAndroidScreenStore();
  
  // 双协议连接管理
  const { 
    isWebSocketConnected, 
    isWebRTCConnected,
    connectionStats,
    sendControlCommand,
    videoElementRef
  } = useDualProtocolConnection({
    deviceSerial,
    onScreenFrame: (frame: AndroidScreenFrame) => {
      updateFrame(frame);
      setIsLoading(false);
      if (!h264DecoderReady && frame.format === 'H264') {
        setH264DecoderReady(true);
      }
    },
    onUITreeUpdate: (tree: AndroidUITree) => {
      useAndroidDeviceStore.getState().setUITree(deviceSerial, tree);
    },
    onConnect: () => {
      setConnectionStatus(isWebRTCConnected ? 'webrtc' : 'websocket');
    },
    onDisconnect: () => {
      setConnectionStatus('error');
      setIsLoading(true);
    },
  });
  
  // H.264画布渲染器
  const h264Renderer = useRef(new H264CanvasRenderer()).current;
  
  useEffect(() => {
    if (canvasRef.current) {
      h264Renderer.initialize(canvasRef.current);
    }
  }, [h264Renderer]);
  
  // 渲染H.264屏幕帧
  useEffect(() => {
    if (currentFrame && canvasRef.current && h264DecoderReady) {
      h264Renderer.renderH264Frame(currentFrame);
    }
  }, [currentFrame, h264Renderer, h264DecoderReady]);
  
  // 处理画布点击
  const handleCanvasClick = useCallback((event: React.MouseEvent) => {
    if (!canvasRef.current || !currentFrame) return;
    
    const canvas = canvasRef.current;
    const rect = canvas.getBoundingClientRect();
    const canvasX = event.clientX - rect.left;
    const canvasY = event.clientY - rect.top;
    
    // 转换为Android设备坐标
    const deviceX = (canvasX / (canvas.width * scale)) * currentFrame.width;
    const deviceY = (canvasY / (canvas.height * scale)) * currentFrame.height;
    
    if (selectionMode === 'node') {
      // Android UI节点选择模式
      const uiTree = uiTrees.get(deviceSerial);
      if (uiTree) {
        const clickedNode = findAndroidNodeAtPoint(uiTree.rootNode, deviceX, deviceY);
        if (clickedNode) {
          selectNode(clickedNode.id);
          onNodeClick?.(clickedNode);
          
          // 发送Root权限点击命令
          sendControlCommand({
            type: 'click',
            deviceSerial,
            params: {
              x: Math.round(deviceX),
              y: Math.round(deviceY),
            },
            timestamp: Date.now(),
          });
        }
      }
    } else if (selectionMode === 'area') {
      // 区域选择模式
      if (!selectionArea) {
        startSelection(canvasX, canvasY);
      }
    }
  }, [currentFrame, scale, selectionMode, deviceSerial, uiTrees, selectNode, onNodeClick, selectionArea, startSelection, sendControlCommand]);
  
  // 处理鼠标移动（区域选择）
  const handleMouseMove = useCallback((event: React.MouseEvent) => {
    if (selectionMode === 'area' && selectionArea) {
      const canvas = canvasRef.current;
      if (!canvas) return;
      
      const rect = canvas.getBoundingClientRect();
      const canvasX = event.clientX - rect.left;
      const canvasY = event.clientY - rect.top;
      
      updateSelection(canvasX, canvasY);
    }
  }, [selectionMode, selectionArea, updateSelection]);
  
  // 完成区域选择
  const handleMouseUp = useCallback(() => {
    if (selectionMode === 'area' && selectionArea) {
      const finalArea = finishSelection();
      if (finalArea && finalArea.width > 10 && finalArea.height > 10) {
        onAreaSelect?.(finalArea);
      }
    }
  }, [selectionMode, selectionArea, finishSelection, onAreaSelect]);
  
  // 查找点击位置的Android UI节点
  const findAndroidNodeAtPoint = (node: AndroidUINode, x: number, y: number): AndroidUINode | null => {
    if (x >= node.bounds.left && x <= node.bounds.right &&
        y >= node.bounds.top && y <= node.bounds.bottom) {
      
      // 从子节点开始查找（最小的可点击节点）
      for (const child of [...node.children].reverse()) {
        const childNode = findAndroidNodeAtPoint(child, x, y);
        if (childNode) return childNode;
      }
      
      // 返回当前节点（如果可点击）
      return node.attributes.clickable ? node : null;
    }
    
    return null;
  };
  
  // 连接状态指示器
  const getConnectionStatusTag = () => {
    if (!isWebSocketConnected && !isWebRTCConnected) {
      return <Tag color="red">连接中断</Tag>;
    }
    if (isWebRTCConnected) {
      return <Tag color="green">WebRTC已连接</Tag>;
    }
    if (isWebSocketConnected) {
      return <Tag color="blue">WebSocket已连接</Tag>;
    }
    return <Tag color="orange">连接中...</Tag>;
  };
  
  if (!isWebSocketConnected && !isWebRTCConnected) {
    return (
      <div className="android-device-screen-loading">
        <Spin size="large" />
        <p>连接Android Root设备中...</p>
        {getConnectionStatusTag()}
      </div>
    );
  }
  
  return (
    <div 
      ref={containerRef}
      className={`android-device-screen ${className || ''}`}
    >
      {/* 连接状态和性能统计 */}
      <div className="device-status-bar">
        {getConnectionStatusTag()}
        {showRootInfo && rootConnectionStatus.get(deviceSerial) && (
          <Tag color="purple">Root权限已启用</Tag>
        )}
        {showPerformanceStats && (
          <div className="performance-stats">
            <span>帧率: {videoStats.frameRate}fps</span>
            <span>码率: {Math.round(videoStats.bitrate / 1000)}kbps</span>
            <span>延迟: {connectionStats.wsLatency}ms</span>
          </div>
        )}
      </div>
      
      {/* H.264视频画布 */}
      <canvas
        ref={canvasRef}
        className="android-screen-canvas"
        onClick={handleCanvasClick}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        style={{
          transform: `scale(${scale})`,
          cursor: selectionMode === 'area' ? 'crosshair' : 'pointer',
        }}
      />
      
      {/* WebRTC视频元素 (备用显示) */}
      <video
        ref={videoElementRef}
        className="android-webrtc-video"
        autoPlay
        muted
        playsInline
        style={{ display: isWebRTCConnected ? 'block' : 'none' }}
      />
      
      {/* Android UI节点高亮 */}
      {showNodeBounds && selectedNodeId && (
        <AndroidNodeHighlight
          nodeId={selectedNodeId}
          uiTree={uiTrees.get(deviceSerial)}
          scale={scale}
        />
      )}
      
      {/* 区域选择覆盖层 */}
      {selectionMode === 'area' && (
        <AndroidSelectionOverlay
          selectionArea={selectionArea}
          scale={scale}
        />
      )}
    </div>
  );
};
```

### 2. H.264 Canvas 渲染器
```typescript
// src/components/AndroidDeviceScreen/H264CanvasRenderer.ts
import { AndroidScreenFrame, H264NALUnit } from '@types/android-screen';

export class H264CanvasRenderer {
  private canvas: HTMLCanvasElement | null = null;
  private ctx: CanvasRenderingContext2D | null = null;
  private h264Decoder: any = null;
  private imageCache = new Map<string, HTMLImageElement>();
  private nalUnitBuffer: Uint8Array[] = [];
  
  async initialize(canvas: HTMLCanvasElement) {
    this.canvas = canvas;
    this.ctx = canvas.getContext('2d');
    
    if (!this.ctx) {
      throw new Error('Failed to get 2D context');
    }
    
    // 设置画布属性
    this.ctx.imageSmoothingEnabled = true;
    this.ctx.imageSmoothingQuality = 'high';
    
    // 初始化H.264解码器
    await this.initializeH264Decoder();
  }
  
  private async initializeH264Decoder() {
    try {
      // 使用Web Codecs API (如果可用)
      if ('VideoDecoder' in window) {
        this.h264Decoder = new VideoDecoder({
          output: (frame) => {
            this.renderVideoFrame(frame);
          },
          error: (error) => {
            console.error('H.264 decoder error:', error);
          }
        });
        
        await this.h264Decoder.configure({
          codec: 'avc1.42E01E', // H.264 Baseline Profile
          codedWidth: 1920,
          codedHeight: 1080,
        });
        
        console.log('H.264 decoder initialized successfully');
      } else {
        // 降级到软件解码
        console.warn('VideoDecoder not available, using software decoding');
        this.h264Decoder = null;
      }
    } catch (error) {
      console.error('Failed to initialize H.264 decoder:', error);
      this.h264Decoder = null;
    }
  }
  
  async renderH264Frame(frame: AndroidScreenFrame) {
    if (!this.canvas || !this.ctx) return;
    
    try {
      // 更新画布尺寸
      this.updateCanvasSize(frame.width, frame.height);
      
      // 清除画布
      this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
      
      if (this.h264Decoder && frame.format === 'H264') {
        // 使用硬件解码器
        await this.decodeH264Frame(frame);
      } else {
        // 降级到图像解码
        await this.renderImageFrame(frame);
      }
      
      // 应用设备旋转
      this.applyRotation(frame.rotation);
      
    } catch (error) {
      console.error('Failed to render H.264 frame:', error);
      // 降级处理
      await this.renderImageFrame(frame);
    }
  }
  
  private async decodeH264Frame(frame: AndroidScreenFrame) {
    if (!this.h264Decoder) return;
    
    try {
      // 解析NAL单元
      const nalUnits = this.parseH264NALUnits(new Uint8Array(frame.data));
      
      for (const nalUnit of nalUnits) {
        // 创建EncodedVideoChunk
        const chunk = new EncodedVideoChunk({
          type: nalUnit.isKeyFrame ? 'key' : 'delta',
          timestamp: frame.timestamp * 1000, // 转换为微秒
          data: nalUnit.data,
        });
        
        // 解码视频帧
        this.h264Decoder.decode(chunk);
      }
    } catch (error) {
      console.error('H.264 decoding error:', error);
      throw error;
    }
  }
  
  private parseH264NALUnits(data: Uint8Array): H264NALUnit[] {
    const nalUnits: H264NALUnit[] = [];
    const startCode = new Uint8Array([0x00, 0x00, 0x00, 0x01]);
    
    let currentIndex = 0;
    
    while (currentIndex < data.length - 4) {
      // 查找起始码
      const startIndex = this.findStartCode(data, currentIndex, startCode);
      if (startIndex === -1) break;
      
      // 查找下一个起始码
      const nextStartIndex = this.findStartCode(data, startIndex + 4, startCode);
      const endIndex = nextStartIndex === -1 ? data.length : nextStartIndex;
      
      // 提取NAL单元
      if (endIndex > startIndex + 4) {
        const nalData = data.slice(startIndex + 4, endIndex);
        const nalType = nalData[0] & 0x1F;
        
        nalUnits.push({
          type: nalType,
          data: nalData,
          isKeyFrame: nalType === 5, // IDR帧
          timestamp: Date.now(),
        });
      }
      
      currentIndex = endIndex;
    }
    
    return nalUnits;
  }
  
  private findStartCode(data: Uint8Array, startIndex: number, startCode: Uint8Array): number {
    for (let i = startIndex; i <= data.length - startCode.length; i++) {
      let found = true;
      for (let j = 0; j < startCode.length; j++) {
        if (data[i + j] !== startCode[j]) {
          found = false;
          break;
        }
      }
      if (found) return i;
    }
    return -1;
  }
  
  private renderVideoFrame(frame: VideoFrame) {
    if (!this.canvas || !this.ctx) return;
    
    try {
      // 创建临时画布
      const tempCanvas = document.createElement('canvas');
      tempCanvas.width = frame.displayWidth;
      tempCanvas.height = frame.displayHeight;
      const tempCtx = tempCanvas.getContext('2d');
      
      if (tempCtx) {
        // 绘制视频帧到临时画布
        tempCtx.drawImage(frame, 0, 0);
        
        // 将临时画布内容绘制到主画布
        this.ctx.drawImage(tempCanvas, 0, 0, this.canvas.width, this.canvas.height);
      }
      
      // 关闭视频帧
      frame.close();
    } catch (error) {
      console.error('Video frame rendering error:', error);
    }
  }
  
  private async renderImageFrame(frame: AndroidScreenFrame) {
    // 降级到常规图像渲染
    const img = await this.createImageFromFrame(frame);
    
    if (this.ctx && this.canvas) {
      this.ctx.drawImage(img, 0, 0, this.canvas.width, this.canvas.height);
    }
  }
  
  private updateCanvasSize(width: number, height: number) {
    if (!this.canvas) return;
    
    // 避免不必要的DOM操作
    if (this.canvas.width !== width || this.canvas.height !== height) {
      this.canvas.width = width;
      this.canvas.height = height;
    }
  }
  
  private async createImageFromFrame(frame: AndroidScreenFrame): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
      const img = new Image();
      
      img.onload = () => resolve(img);
      img.onerror = reject;
      
      // 创建 Blob URL
      const blob = new Blob([frame.data], { 
        type: frame.format === 'H264' ? 'video/mp4' : 'image/jpeg' 
      });
      img.src = URL.createObjectURL(blob);
    });
  }
  
  private applyRotation(rotation: number) {
    if (!this.canvas || !this.ctx || rotation === 0) return;
    
    const { width, height } = this.canvas;
    const centerX = width / 2;
    const centerY = height / 2;
    
    this.ctx.translate(centerX, centerY);
    this.ctx.rotate((rotation * Math.PI) / 180);
    this.ctx.translate(-centerX, -centerY);
  }
  
  drawGrid(gridSize: number = 20, color: string = '#e0e0e0') {
    if (!this.canvas || !this.ctx) return;
    
    const { width, height } = this.canvas;
    
    this.ctx.strokeStyle = color;
    this.ctx.lineWidth = 1;
    this.ctx.setLineDash([2, 2]);
    
    // 垂直线
    for (let x = 0; x <= width; x += gridSize) {
      this.ctx.beginPath();
      this.ctx.moveTo(x, 0);
      this.ctx.lineTo(x, height);
      this.ctx.stroke();
    }
    
    // 水平线
    for (let y = 0; y <= height; y += gridSize) {
      this.ctx.beginPath();
      this.ctx.moveTo(0, y);
      this.ctx.lineTo(width, y);
      this.ctx.stroke();
    }
    
    this.ctx.setLineDash([]);
  }
  
  drawAndroidNodeBounds(bounds: AndroidUIBounds, color: string = '#ff4d4f', lineWidth: number = 2) {
    if (!this.ctx) return;
    
    this.ctx.strokeStyle = color;
    this.ctx.lineWidth = lineWidth;
    this.ctx.setLineDash([5, 5]);
    
    this.ctx.strokeRect(
      bounds.left,
      bounds.top,
      bounds.width,
      bounds.height
    );
    
    this.ctx.setLineDash([]);
  }
  
  drawSelectionArea(area: SelectionArea, 
                   strokeColor: string = '#1890ff', 
                   fillColor: string = 'rgba(24, 144, 255, 0.1)') {
    if (!this.ctx) return;
    
    const x = Math.min(area.startX, area.endX);
    const y = Math.min(area.startY, area.endY);
    const width = Math.abs(area.endX - area.startX);
    const height = Math.abs(area.endY - area.startY);
    
    // 填充
    this.ctx.fillStyle = fillColor;
    this.ctx.fillRect(x, y, width, height);
    
    // 边框
    this.ctx.strokeStyle = strokeColor;
    this.ctx.lineWidth = 2;
    this.ctx.setLineDash([5, 5]);
    this.ctx.strokeRect(x, y, width, height);
    
    this.ctx.setLineDash([]);
  }
  
  cleanup() {
    // 清理H.264解码器
    if (this.h264Decoder) {
      this.h264Decoder.close();
      this.h264Decoder = null;
    }
    
    // 清理图像缓存
    this.imageCache.forEach(img => {
      if (img.src.startsWith('blob:')) {
        URL.revokeObjectURL(img.src);
      }
    });
    this.imageCache.clear();
    
    // 清理NAL单元缓冲区
    this.nalUnitBuffer = [];
  }
}
```

### 3. Android Root UI节点信息面板
```typescript
// src/components/AndroidNodeInfoPanel/AndroidNodeInfoPanel.tsx
import React from 'react';
import { Card, Descriptions, Tag, Button, Space, Tooltip, Divider } from 'antd';
import { CopyOutlined, ClickOutlined, EditOutlined, CameraOutlined, RootOutlined } from '@ant-design/icons';
import { AndroidUINode } from '@types/android-ui';
import './AndroidNodeInfoPanel.css';

interface AndroidNodeInfoPanelProps {
  selectedNode: AndroidUINode | null;
  onNodeAction?: (action: string, node: AndroidUINode) => void;
}

export const AndroidNodeInfoPanel: React.FC<AndroidNodeInfoPanelProps> = ({
  selectedNode,
  onNodeAction,
}) => {
  if (!selectedNode) {
    return (
      <Card className="android-node-info-panel empty">
        <div className="empty-state">
          <p>请点击屏幕上的Android UI元素</p>
          <small>选择一个元素来查看其详细信息和Root权限增强信息</small>
        </div>
      </Card>
    );
  }

  const handleAction = (action: string) => {
    onNodeAction?.(action, selectedNode);
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text).then(() => {
      // 可以添加成功提示
    });
  };

  const getAttributeTags = () => {
    const { attributes } = selectedNode;
    const activeTags: string[] = [];
    
    Object.entries(attributes).forEach(([key, value]) => {
      if (value === true) {
        activeTags.push(key);
      }
    });
    
    return activeTags;
  };

  const getRootEnhancedTags = () => {
    const { rootEnhanced } = selectedNode;
    const enhancedInfo: Array<{ key: string; value: boolean | string | number }> = [
      { key: 'hasOnClickListeners', value: rootEnhanced.hasOnClickListeners },
      { key: 'isVisibleToUser', value: rootEnhanced.isVisibleToUser },
      { key: 'isScreenReaderFocusable', value: rootEnhanced.isScreenReaderFocusable },
      { key: 'isImportantForAccessibility', value: rootEnhanced.isImportantForAccessibility },
    ];
    
    return enhancedInfo.filter(item => item.value === true);
  };

  return (
    <Card 
      className="android-node-info-panel"
      title={
        <div className="panel-header">
          <span>Android UI元素信息</span>
          <div className="header-tags">
            <Tag color="blue">{selectedNode.className.replace(/^.*\./, '')}</Tag>
            <Tag color="purple" icon={<RootOutlined />}>Root增强</Tag>
          </div>
        </div>
      }
    >
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="完整类名">
          <div className="info-row">
            <span className="info-text">{selectedNode.className}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.className)}
            />
          </div>
        </Descriptions.Item>
        
        {selectedNode.text && (
          <Descriptions.Item label="显示文本">
            <div className="info-row">
              <span className="info-text">{selectedNode.text}</span>
              <Button 
                size="small" 
                type="text"
                icon={<CopyOutlined />}
                onClick={() => copyToClipboard(selectedNode.text)}
              />
            </div>
          </Descriptions.Item>
        )}
        
        {selectedNode.resourceId && (
          <Descriptions.Item label="资源ID">
            <div className="info-row">
              <span className="info-text">{selectedNode.resourceId}</span>
              <Button 
                size="small" 
                type="text"
                icon={<CopyOutlined />}
                onClick={() => copyToClipboard(selectedNode.resourceId)}
              />
            </div>
          </Descriptions.Item>
        )}
        
        {selectedNode.contentDescription && (
          <Descriptions.Item label="内容描述">
            <div className="info-row">
              <span className="info-text">{selectedNode.contentDescription}</span>
              <Button 
                size="small" 
                type="text"
                icon={<CopyOutlined />}
                onClick={() => copyToClipboard(selectedNode.contentDescription)}
              />
            </div>
          </Descriptions.Item>
        )}
        
        <Descriptions.Item label="应用包名">
          <div className="info-row">
            <span className="info-text">{selectedNode.packageName}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.packageName)}
            />
          </div>
        </Descriptions.Item>
        
        <Descriptions.Item label="位置坐标">
          <div className="bounds-info">
            <div className="coordinate-row">
              <span>Left: {selectedNode.bounds.left}</span>
              <span>Right: {selectedNode.bounds.right}</span>
              <span>Width: {selectedNode.bounds.width}</span>
            </div>
            <div className="coordinate-row">
              <span>Top: {selectedNode.bounds.top}</span>
              <span>Bottom: {selectedNode.bounds.bottom}</span>
              <span>Height: {selectedNode.bounds.height}</span>
            </div>
            <div className="coordinate-row">
              <strong>中心点: ({selectedNode.center.x}, {selectedNode.center.y})</strong>
            </div>
          </div>
        </Descriptions.Item>
        
        <Descriptions.Item label="基础属性">
          <div className="attributes-tags">
            {getAttributeTags().map(tag => (
              <Tag key={tag} color="green">{tag}</Tag>
            ))}
            {getAttributeTags().length === 0 && <span>无激活属性</span>}
          </div>
        </Descriptions.Item>
        
        <Descriptions.Item label="UI树深度">
          <span>第 {selectedNode.depth} 层</span>
        </Descriptions.Item>
      </Descriptions>

      <Divider orientation="left">
        <RootOutlined style={{ color: '#722ed1' }} /> Root权限增强信息
      </Divider>
      
      <Descriptions column={1} size="small" bordered>
        <Descriptions.Item label="Window ID">
          <span className="root-info">{selectedNode.rootEnhanced.windowId}</span>
        </Descriptions.Item>
        
        <Descriptions.Item label="图层类型">
          <span className="root-info">{selectedNode.rootEnhanced.layerType}</span>
        </Descriptions.Item>
        
        <Descriptions.Item label="系统进程PID">
          <span className="root-info">{selectedNode.rootEnhanced.systemProcessPid}</span>
        </Descriptions.Item>
        
        <Descriptions.Item label="Window Token">
          <div className="info-row">
            <span className="info-text token-text">{selectedNode.rootEnhanced.windowToken}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.rootEnhanced.windowToken)}
            />
          </div>
        </Descriptions.Item>
        
        <Descriptions.Item label="Root增强属性">
          <div className="attributes-tags">
            {getRootEnhancedTags().map(item => (
              <Tag key={item.key} color="purple">{item.key}</Tag>
            ))}
            {getRootEnhancedTags().length === 0 && <span>无特殊增强属性</span>}
          </div>
        </Descriptions.Item>
      </Descriptions>

      <Divider orientation="left">选择器表达式</Divider>
      
      <div className="selectors-section">
        <div className="selector-group">
          <label>XPath路径</label>
          <div className="info-row">
            <span className="xpath-text">{selectedNode.xpath}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.xpath)}
            />
          </div>
        </div>
        
        <div className="selector-group">
          <label>CSS选择器</label>
          <div className="info-row">
            <span className="selector-text">{selectedNode.cssSelector}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.cssSelector)}
            />
          </div>
        </div>
        
        <div className="selector-group">
          <label>UiAutomator2选择器</label>
          <div className="info-row">
            <span className="selector-text">{selectedNode.uiautomatorSelector}</span>
            <Button 
              size="small" 
              type="text"
              icon={<CopyOutlined />}
              onClick={() => copyToClipboard(selectedNode.uiautomatorSelector)}
            />
          </div>
        </div>
      </div>
      
      <Divider orientation="left">Root权限操作</Divider>
      
      <div className="action-section">
        <Space wrap>
          {selectedNode.attributes.clickable && (
            <Tooltip title="Root权限点击此元素">
              <Button 
                type="primary" 
                icon={<ClickOutlined />}
                onClick={() => handleAction('click')}
              >
                Root点击
              </Button>
            </Tooltip>
          )}
          
          {selectedNode.attributes.longClickable && (
            <Tooltip title="Root权限长按此元素">
              <Button 
                icon={<ClickOutlined />}
                onClick={() => handleAction('long_click')}
              >
                Root长按
              </Button>
            </Tooltip>
          )}
          
          {(selectedNode.className.includes('EditText') || 
            selectedNode.className.includes('TextField') ||
            selectedNode.attributes.editable) && (
            <Tooltip title="Root权限输入文本">
              <Button 
                icon={<EditOutlined />}
                onClick={() => handleAction('input')}
              >
                Root输入
              </Button>
            </Tooltip>
          )}
          
          <Tooltip title="Root权限截图此元素">
            <Button 
              icon={<CameraOutlined />}
              onClick={() => handleAction('screenshot')}
            >
              Root截图
            </Button>
          </Tooltip>
          
          {selectedNode.attributes.scrollable && (
            <Tooltip title="Root权限滚动此元素">
              <Button 
                onClick={() => handleAction('scroll')}
              >
                Root滚动
              </Button>
            </Tooltip>
          )}
          
          <Tooltip title="通过Root权限强制获取焦点">
            <Button 
              onClick={() => handleAction('force_focus')}
            >
              强制焦点
            </Button>
          </Tooltip>
        </Space>
      </div>
    </Card>
  );
};
```

### 4. Android区域截取组件
```typescript
// src/components/AndroidAreaCapture/AndroidAreaCapture.tsx
import React, { useState } from 'react';
import { Modal, Button, Input, Select, Slider, message, Tag } from 'antd';
import { CameraOutlined, DownloadOutlined, RootOutlined } from '@ant-design/icons';
import { SelectionArea } from '@types/android-screen';
import { useAndroidScreenCapture } from '@hooks/useAndroidScreenCapture';

interface AndroidAreaCaptureProps {
  visible: boolean;
  selectionArea: SelectionArea | null;
  deviceSerial: string;
  onClose: () => void;
}

export const AndroidAreaCapture: React.FC<AndroidAreaCaptureProps> = ({
  visible,
  selectionArea,
  deviceSerial,
  onClose,
}) => {
  const [filename, setFilename] = useState('android_screenshot');
  const [format, setFormat] = useState<'PNG' | 'JPEG'>('PNG');
  const [quality, setQuality] = useState(90);
  const [isCapturing, setIsCapturing] = useState(false);
  const [useRootCapture, setUseRootCapture] = useState(true); // Root权限截图
  
  const { captureArea, captureFullScreen, captureNodeScreenshot } = useAndroidScreenCapture();
  
  const handleCapture = async () => {
    if (!selectionArea) return;
    
    setIsCapturing(true);
    try {
      const imageUrl = await captureArea({
        deviceSerial,
        area: selectionArea,
        filename: `${filename}.${format.toLowerCase()}`,
        format,
        quality: format === 'JPEG' ? quality : undefined,
        useRootCapture, // 使用Root权限截图
      });
      
      message.success('Android设备截图已保存');
      
      // 自动下载
      const link = document.createElement('a');
      link.href = imageUrl;
      link.download = `${filename}.${format.toLowerCase()}`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      
      onClose();
    } catch (error) {
      message.error('Android设备截图失败: ' + error.message);
    } finally {
      setIsCapturing(false);
    }
  };
  
  const handleFullScreenCapture = async () => {
    setIsCapturing(true);
    try {
      const imageUrl = await captureFullScreen(deviceSerial, useRootCapture);
      message.success('Android设备全屏截图已保存');
      
      // 自动下载
      const link = document.createElement('a');
      link.href = imageUrl;
      link.download = `${filename}_fullscreen.png`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      
      onClose();
    } catch (error) {
      message.error('Android设备全屏截图失败: ' + error.message);
    } finally {
      setIsCapturing(false);
    }
  };
  
  if (!selectionArea) return null;
  
  return (
    <Modal
      title="截图设置"
      open={visible}
      onCancel={onClose}
      width={400}
      footer={[
        <Button key="cancel" onClick={onClose}>
          取消
        </Button>,
        <Button 
          key="fullscreen" 
          icon={<CameraOutlined />}
          onClick={handleFullScreenCapture}
          loading={isCapturing}
        >
          全屏截图
        </Button>,
        <Button 
          key="capture" 
          type="primary" 
          icon={<DownloadOutlined />}
          onClick={handleCapture}
          loading={isCapturing}
        >
          截取区域
        </Button>,
      ]}
    >
      <div className="capture-settings">
        <div className="setting-item">
          <label>文件名:</label>
          <Input
            value={filename}
            onChange={(e) => setFilename(e.target.value)}
            placeholder="输入文件名"
          />
        </div>
        
        <div className="setting-item">
          <label>格式:</label>
          <Select
            value={format}
            onChange={(value) => setFormat(value)}
            style={{ width: '100%' }}
          >
            <Select.Option value="PNG">PNG (无损)</Select.Option>
            <Select.Option value="JPEG">JPEG (有损)</Select.Option>
          </Select>
        </div>
        
        {format === 'JPEG' && (
          <div className="setting-item">
            <label>质量: {quality}%</label>
            <Slider
              min={10}
              max={100}
              value={quality}
              onChange={(value) => setQuality(value)}
            />
          </div>
        )}
        
        <div className="area-info">
          <h4>选择区域信息:</h4>
          <p>宽度: {selectionArea.width}px</p>
          <p>高度: {selectionArea.height}px</p>
          <p>位置: ({selectionArea.startX}, {selectionArea.startY})</p>
        </div>
      </div>
    </Modal>
  );
};
```

### 5. Android Root截图功能Hook
```typescript
// src/hooks/useAndroidScreenCapture.ts
import { useState } from 'react';
import { SelectionArea } from '@types/android-screen';

interface AndroidCropImageRequest {
  deviceSerial: string;
  area: SelectionArea;
  filename?: string;
  format?: 'PNG' | 'JPEG';
  quality?: number;
  useRootCapture?: boolean;     // 是否使用Root权限截图
  captureMethod?: 'scrcpy' | 'framebuffer' | 'surfaceflinger'; // 截图方法选择
}

interface AndroidScreenshotOptions {
  useRootCapture?: boolean;
  captureMethod?: 'scrcpy' | 'framebuffer' | 'surfaceflinger';
  includeSystemUI?: boolean;    // 是否包含系统UI
  compression?: number;         // 压缩级别 (1-100)
}

export const useAndroidScreenCapture = () => {
  const [isProcessing, setIsProcessing] = useState(false);

  const captureArea = async (request: AndroidCropImageRequest): Promise<string> => {
    setIsProcessing(true);
    
    try {
      const response = await fetch('/api/android/screenshot/crop', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          deviceSerial: request.deviceSerial,
          area: {
            x: Math.min(request.area.startX, request.area.endX),
            y: Math.min(request.area.startY, request.area.endY),
            width: request.area.width,
            height: request.area.height,
          },
          filename: request.filename || 'android_screenshot',
          format: request.format || 'PNG',
          quality: request.quality || 90,
          useRootCapture: request.useRootCapture || true,
          captureMethod: request.captureMethod || 'scrcpy',
        }),
      });
      
      if (!response.ok) {
        throw new Error('Android设备截图请求失败');
      }
      
      const result = await response.json();
      return result.imageUrl;
      
    } catch (error) {
      console.error('Android截图错误:', error);
      throw error;
    } finally {
      setIsProcessing(false);
    }
  };

  const captureFullScreen = async (
    deviceSerial: string, 
    useRootCapture: boolean = true,
    options: AndroidScreenshotOptions = {}
  ): Promise<string> => {
    setIsProcessing(true);
    
    try {
      const response = await fetch(`/api/android/screenshot/full/${deviceSerial}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          useRootCapture,
          captureMethod: options.captureMethod || 'scrcpy',
          includeSystemUI: options.includeSystemUI || false,
          compression: options.compression || 90,
        }),
      });
      
      if (!response.ok) {
        throw new Error('Android设备全屏截图失败');
      }
      
      const result = await response.json();
      return result.imageUrl;
      
    } catch (error) {
      console.error('Android全屏截图错误:', error);
      throw error;
    } finally {
      setIsProcessing(false);
    }
  };
  
  const captureNodeScreenshot = async (
    deviceSerial: string, 
    nodeId: string,
    useRootCapture: boolean = true
  ): Promise<string> => {
    setIsProcessing(true);
    
    try {
      const response = await fetch('/api/android/screenshot/node', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          deviceSerial,
          nodeId,
          useRootCapture,
          captureMethod: 'uiautomator2', // 使用uiautomator2获取节点区域
        }),
      });
      
      if (!response.ok) {
        throw new Error('Android节点截图失败');
      }
      
      const result = await response.json();
      return result.imageUrl;
      
    } catch (error) {
      console.error('Android节点截图错误:', error);
      throw error;
    } finally {
      setIsProcessing(false);
    }
  };

  const captureWithRootPrivileges = async (
    deviceSerial: string,
    captureMethod: 'framebuffer' | 'surfaceflinger' | 'screencap' = 'framebuffer'
  ): Promise<string> => {
    setIsProcessing(true);
    
    try {
      const response = await fetch('/api/android/screenshot/root', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          deviceSerial,
          captureMethod,
          useDirectAccess: true, // 直接访问framebuffer或SurfaceFlinger
        }),
      });
      
      if (!response.ok) {
        throw new Error('Root权限截图失败');
      }
      
      const result = await response.json();
      return result.imageUrl;
      
    } catch (error) {
      console.error('Root权限截图错误:', error);
      throw error;
    } finally {
      setIsProcessing(false);
    }
  };

  const batchCaptureNodes = async (
    deviceSerial: string,
    nodeIds: string[],
    useRootCapture: boolean = true
  ): Promise<Record<string, string>> => {
    setIsProcessing(true);
    
    try {
      const response = await fetch('/api/android/screenshot/batch', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          deviceSerial,
          nodeIds,
          useRootCapture,
          captureMethod: 'uiautomator2',
        }),
      });
      
      if (!response.ok) {
        throw new Error('批量节点截图失败');
      }
      
      const result = await response.json();
      return result.screenshots; // { nodeId: imageUrl }
      
    } catch (error) {
      console.error('批量节点截图错误:', error);
      throw error;
    } finally {
      setIsProcessing(false);
    }
  };

  return {
    isProcessing,
    captureArea,
    captureFullScreen,
    captureNodeScreenshot,
    captureWithRootPrivileges,
    batchCaptureNodes,
  };
};
```

## Android Root设备应用布局

### 1. Android主应用组件
```typescript
// src/App.tsx
import React, { useEffect, useState } from 'react';
import { Layout, message, Tag, Space, Button, Modal, Select } from 'antd';
import { AndroidOutlined, RootOutlined, WifiOutlined, UsbOutlined } from '@ant-design/icons';
import { AndroidDeviceList } from '@components/AndroidDeviceList/AndroidDeviceList';
import { AndroidDeviceScreen } from '@components/AndroidDeviceScreen/AndroidDeviceScreen';
import { AndroidNodeInfoPanel } from '@components/AndroidNodeInfoPanel/AndroidNodeInfoPanel';
import { AndroidToolBar } from '@components/AndroidToolBar/AndroidToolBar';
import { AndroidAreaCapture } from '@components/AndroidAreaCapture/AndroidAreaCapture';
import { useDualProtocolConnection } from '@hooks/useDualProtocolConnection';
import { useAndroidDeviceStore } from '@stores/androidDeviceStore';
import { useAndroidScreenStore } from '@stores/androidScreenStore';
import { useAndroidScreenCapture } from '@hooks/useAndroidScreenCapture';
import { AndroidRootDevice, AndroidUINode, SelectionArea } from '@types/android-device';
import './App.css';

const { Header, Sider, Content } = Layout;

export const AndroidApp: React.FC = () => {
  const { 
    devices, 
    selectedDeviceSerial, 
    selectedNodeId,
    uiTrees,
    rootConnectionStatus,
    scrcpyConnectionStatus,
    uiautomatorConnectionStatus,
    webSocketStatus,
    webRTCStatus,
    setDevices,
    selectDevice,
  } = useAndroidDeviceStore();
  
  const {
    selectionArea,
    selectionMode,
    clearSelection,
    preferredProtocol,
    setPreferredProtocol,
  } = useAndroidScreenStore();
  
  const [captureModalVisible, setCaptureModalVisible] = useState(false);
  const [connectionSettingsVisible, setConnectionSettingsVisible] = useState(false);
  const { captureArea } = useAndroidScreenCapture();
  
  // 获取Android Root设备列表
  useEffect(() => {
    fetchAndroidDevices();
    // 定期刷新设备列表
    const interval = setInterval(fetchAndroidDevices, 10000); // 10秒刷新一次
    return () => clearInterval(interval);
  }, []);
  
  const fetchAndroidDevices = async () => {
    try {
      const response = await fetch('/api/android/devices');
      if (!response.ok) {
        throw new Error('获取Android设备列表失败');
      }
      const androidDevices: AndroidRootDevice[] = await response.json();
      setDevices(androidDevices);
    } catch (error) {
      console.error('获取Android Root设备失败:', error);
      message.error('获取Android Root设备列表失败');
    }
  };
  
  const handleAndroidNodeClick = (node: AndroidUINode) => {
    console.log('Android UI节点点击:', {
      className: node.className,
      text: node.text,
      resourceId: node.resourceId,
      bounds: node.bounds,
      rootEnhanced: node.rootEnhanced,
    });
    
    // 可以在这里添加节点点击的额外逻辑
    // 例如：高亮显示、属性分析等
  };
  
  const handleAndroidAreaSelect = (area: SelectionArea) => {
    setCaptureModalVisible(true);
  };
  
  const handleAndroidNodeAction = async (action: string, node: AndroidUINode) => {
    if (!selectedDeviceSerial) return;
    
    try {
      let response;
      
      switch (action) {
        case 'click':
          response = await fetch('/api/android/control/click', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              deviceSerial: selectedDeviceSerial,
              x: node.center.x,
              y: node.center.y,
              useRootPrivileges: true,
            }),
          });
          break;
          
        case 'long_click':
          response = await fetch('/api/android/control/longclick', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              deviceSerial: selectedDeviceSerial,
              x: node.center.x,
              y: node.center.y,
              useRootPrivileges: true,
              duration: 1000,
            }),
          });
          break;
          
        case 'input':
          const inputText = prompt('请输入文本:');
          if (inputText) {
            response = await fetch('/api/android/control/input', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({
                deviceSerial: selectedDeviceSerial,
                nodeId: node.id,
                text: inputText,
                useRootPrivileges: true,
              }),
            });
          }
          break;
          
        case 'screenshot':
          const screenshotUrl = await captureArea({
            deviceSerial: selectedDeviceSerial,
            area: {
              startX: node.bounds.left,
              startY: node.bounds.top,
              endX: node.bounds.right,
              endY: node.bounds.bottom,
              width: node.bounds.width,
              height: node.bounds.height,
            },
            useRootCapture: true,
            captureMethod: 'uiautomator2',
          });
          
          // 下载截图
          const link = document.createElement('a');
          link.href = screenshotUrl;
          link.download = `android_node_${node.className.replace(/[^a-zA-Z0-9]/g, '_')}.png`;
          document.body.appendChild(link);
          link.click();
          document.body.removeChild(link);
          message.success('Android UI节点截图已保存');
          return;
          
        default:
          message.warning(`Android操作 "${action}" 暂未实现`);
          return;
      }
      
      if (response && !response.ok) {
        throw new Error(`Android操作失败: ${response.statusText}`);
      }
      
      message.success(`Android UI操作 "${action}" 执行成功`);
    } catch (error) {
      console.error('Android UI操作错误:', error);
      message.error(`Android UI操作失败: ${error.message}`);
    }
  };
  
  const selectedAndroidDevice = devices.find(device => device.serial === selectedDeviceSerial);
  const selectedAndroidNode = selectedNodeId && selectedDeviceSerial
    ? uiTrees.get(selectedDeviceSerial)?.flatNodes.get(selectedNodeId) || null
    : null;
  
  // 获取连接状态指示器
  const getConnectionStatusIndicators = () => {
    if (!selectedDeviceSerial) return null;
    
    const rootStatus = rootConnectionStatus.get(selectedDeviceSerial);
    const scrcpyStatus = scrcpyConnectionStatus.get(selectedDeviceSerial);
    const uiautomatorStatus = uiautomatorConnectionStatus.get(selectedDeviceSerial);
    const wsStatus = webSocketStatus.get(selectedDeviceSerial);
    const webrtcStatus = webRTCStatus.get(selectedDeviceSerial);
    
    return (
      <Space>
        <Tag color={rootStatus ? 'purple' : 'red'} icon={<RootOutlined />}>
          Root: {rootStatus ? '已连接' : '未连接'}
        </Tag>
        <Tag color={scrcpyStatus ? 'green' : 'red'}>
          Scrcpy: {scrcpyStatus ? '运行中' : '已停止'}
        </Tag>
        <Tag color={uiautomatorStatus ? 'blue' : 'red'}>
          UiAutomator2: {uiautomatorStatus ? '运行中' : '已停止'}
        </Tag>
        <Tag color={wsStatus ? 'cyan' : 'red'} icon={<WifiOutlined />}>
          WebSocket: {wsStatus ? '已连接' : '断开'}
        </Tag>
        <Tag color={webrtcStatus ? 'gold' : 'red'} icon={<UsbOutlined />}>
          WebRTC: {webrtcStatus ? '已连接' : '断开'}
        </Tag>
      </Space>
    );
  };
  
  return (
    <Layout className="android-app-layout">
      <Header className="android-app-header">
        <div className="header-content">
          <div className="header-title">
            <AndroidOutlined style={{ fontSize: '24px', marginRight: '8px', color: '#1890ff' }} />
            <h1>Android Root设备UI分析平台</h1>
          </div>
          
          <div className="header-tools">
            <Space>
              {getConnectionStatusIndicators()}
              
              <Select
                value={preferredProtocol}
                onChange={setPreferredProtocol}
                style={{ width: 120 }}
                size="small"
              >
                <Select.Option value="websocket">WebSocket</Select.Option>
                <Select.Option value="webrtc">WebRTC</Select.Option>
                <Select.Option value="auto">自动选择</Select.Option>
              </Select>
              
              <Button size="small" onClick={() => setConnectionSettingsVisible(true)}>
                连接设置
              </Button>
              
              <AndroidToolBar selectedDeviceSerial={selectedDeviceSerial} />
            </Space>
          </div>
        </div>
      </Header>
      
      <Layout>
        <Sider width={320} className="android-device-sider">
          <AndroidDeviceList
            devices={devices}
            selectedDeviceSerial={selectedDeviceSerial}
            onDeviceSelect={selectDevice}
            onDeviceRefresh={fetchAndroidDevices}
          />
        </Sider>
        
        <Content className="android-app-content">
          <div className="android-screen-container">
            {selectedDeviceSerial && selectedAndroidDevice ? (
              <AndroidDeviceScreen
                deviceSerial={selectedDeviceSerial}
                onNodeClick={handleAndroidNodeClick}
                onAreaSelect={handleAndroidAreaSelect}
              />
            ) : (
              <div className="no-android-device-selected">
                <AndroidOutlined style={{ fontSize: '48px', color: '#d9d9d9' }} />
                <p>请选择一个Android Root设备</p>
                <p>
                  <small>设备需要开启USB调试并获得Root权限</small>
                </p>
              </div>
            )}
          </div>
        </Content>
        
        <Sider width={380} className="android-info-sider">
          <AndroidNodeInfoPanel
            selectedNode={selectedAndroidNode}
            onNodeAction={handleAndroidNodeAction}
          />
        </Sider>
      </Layout>
      
      {/* Android区域截取弹窗 */}
      <AndroidAreaCapture
        visible={captureModalVisible}
        selectionArea={selectionArea}
        deviceSerial={selectedDeviceSerial || ''}
        onClose={() => {
          setCaptureModalVisible(false);
          clearSelection();
        }}
      />
      
      {/* 连接设置弹窗 */}
      <Modal
        title="Android设备连接设置"
        open={connectionSettingsVisible}
        onCancel={() => setConnectionSettingsVisible(false)}
        footer={null}
        width={600}
      >
        <div className="connection-settings">
          <h4>协议偏好设置</h4>
          <p>WebSocket: 低延迟控制信令，适合UI操作</p>
          <p>WebRTC: 高质量视频传输，适合屏幕共享</p>
          <p>自动选择: 根据网络状况自动切换协议</p>
          
          <h4>Root权限要求</h4>
          <p>• 设备必须已获得Root权限</p>
          <p>• 需要安装Busybox (可选但推荐)</p>
          <p>• SELinux状态: 推荐Permissive模式</p>
          <p>• ADB调试: 必须开启</p>
          
          <h4>服务要求</h4>
          <p>• scrcpy服务: 用于屏幕传输和控制</p>
          <p>• uiautomator2服务: 用于UI节点解析</p>
          <p>• 支持H.264硬件编码 (推荐)</p>
        </div>
      </Modal>
    </Layout>
  );
};

export default AndroidApp;
```

### 2. AndroidDeviceList 组件
```typescript
// src/components/AndroidDeviceList/AndroidDeviceList.tsx
import React from 'react';
import { List, Button, Tag, Space, Tooltip, Divider, Typography } from 'antd';
import { AndroidOutlined, RootOutlined, UsbOutlined, WifiOutlined, ReloadOutlined } from '@ant-design/icons';
import { AndroidRootDevice } from '@types/android-device';
import './AndroidDeviceList.css';

const { Text } = Typography;

interface AndroidDeviceListProps {
  devices: AndroidRootDevice[];
  selectedDeviceSerial: string | null;
  onDeviceSelect: (deviceSerial: string) => void;
  onDeviceRefresh: () => void;
}

export const AndroidDeviceList: React.FC<AndroidDeviceListProps> = ({
  devices,
  selectedDeviceSerial,
  onDeviceSelect,
  onDeviceRefresh,
}) => {
  const rootDevices = devices.filter(device => device.rootStatus);
  const nonRootDevices = devices.filter(device => !device.rootStatus);

  return (
    <div className="android-device-list">
      <div className="device-list-header">
        <h3>
          <AndroidOutlined style={{ marginRight: '8px' }} />
          Android Root设备
        </h3>
        <Button 
          size="small" 
          icon={<ReloadOutlined />} 
          onClick={onDeviceRefresh}
        >
          刷新
        </Button>
      </div>

      <div className="device-list-content">
        {rootDevices.length > 0 && (
          <>
            <Text strong>Root设备 ({rootDevices.length})</Text>
            <List
              dataSource={rootDevices}
              renderItem={(device) => (
                <List.Item
                  className={`android-device-item ${selectedDeviceSerial === device.serial ? 'selected' : ''}`}
                  onClick={() => onDeviceSelect(device.serial)}
                >
                  <div className="device-info">
                    <div className="device-header">
                      <Space>
                        <AndroidOutlined style={{ color: '#1890ff' }} />
                        <Text strong>{device.model}</Text>
                        <Tag color="purple" size="small" icon={<RootOutlined />}>
                          Root
                        </Tag>
                        <Tag 
                          color={device.status === 'connected' ? 'green' : 'red'} 
                          size="small"
                        >
                          {device.status === 'connected' ? '已连接' : '断开'}
                        </Tag>
                      </Space>
                    </div>
                    
                    <div className="device-details">
                      <Text type="secondary" className="device-detail">
                        序列号: {device.serial}
                      </Text>
                      <Text type="secondary" className="device-detail">
                        Android: {device.androidVersion}
                      </Text>
                      <Text type="secondary" className="device-detail">
                        连接: {device.adbConnectionType === 'usb' ? 'USB' : 'TCP/IP'}
                      </Text>
                    </div>

                    <div className="device-services">
                      <Space size="small">
                        <Tooltip title={`Scrcpy端口: ${device.scrcpyPort}`}>
                          <Tag size="small" color="green">Scrcpy</Tag>
                        </Tooltip>
                        <Tooltip title={`UiAutomator2端口: ${device.uiautomatorPort}`}>
                          <Tag size="small" color="blue">UI</Tag>
                        </Tooltip>
                        {device.busyboxAvailable && (
                          <Tooltip title="Busybox可用">
                            <Tag size="small" color="cyan">BB</Tag>
                          </Tooltip>
                        )}
                        <Tooltip title={`SELinux: ${device.selinuxStatus}`}>
                          <Tag 
                            size="small" 
                            color={device.selinuxStatus === 'Permissive' ? 'orange' : 'red'}
                          >
                            SEL
                          </Tag>
                        </Tooltip>
                      </Space>
                    </div>
                  </div>
                </List.Item>
              )}
            />
          </>
        )}

        {nonRootDevices.length > 0 && (
          <>
            <Divider />
            <Text type="secondary">无Root权限设备 ({nonRootDevices.length})</Text>
            <List
              dataSource={nonRootDevices}
              renderItem={(device) => (
                <List.Item className="android-device-item disabled">
                  <div className="device-info">
                    <div className="device-header">
                      <Space>
                        <AndroidOutlined style={{ color: '#d9d9d9' }} />
                        <Text disabled>{device.model}</Text>
                        <Tag color="default" size="small">
                          无Root
                        </Tag>
                      </Space>
                    </div>
                    <Text type="secondary" className="device-detail">
                      {device.serial}
                    </Text>
                  </div>
                </List.Item>
              )}
            />
          </>
        )}

        {devices.length === 0 && (
          <div className="no-devices">
            <AndroidOutlined style={{ fontSize: '32px', color: '#d9d9d9' }} />
            <p>未发现Android设备</p>
            <p><small>请确保设备已连接并开启USB调试</small></p>
          </div>
        )}
      </div>
    </div>
  );
};
```

### 3. AndroidToolBar 组件
```typescript
// src/components/AndroidToolBar/AndroidToolBar.tsx
import React from 'react';
import { Button, Space, Dropdown, message, Tooltip } from 'antd';
import { 
  CameraOutlined, 
  ReloadOutlined, 
  SettingOutlined,
  MobileOutlined,
  HomeOutlined,
  ArrowLeftOutlined,
  PoweroffOutlined,
  RotateRightOutlined
} from '@ant-design/icons';
import { useAndroidScreenStore } from '@stores/androidScreenStore';

interface AndroidToolBarProps {
  selectedDeviceSerial: string | null;
}

export const AndroidToolBar: React.FC<AndroidToolBarProps> = ({
  selectedDeviceSerial,
}) => {
  const { setSelectionMode, selectionMode } = useAndroidScreenStore();

  const handleAndroidControl = async (action: string) => {
    if (!selectedDeviceSerial) {
      message.warning('请先选择Android设备');
      return;
    }

    try {
      const response = await fetch(`/api/android/control/${action}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          deviceSerial: selectedDeviceSerial,
          useRootPrivileges: true,
        }),
      });

      if (!response.ok) {
        throw new Error(`Android控制命令失败: ${response.statusText}`);
      }

      message.success(`Android设备${action}命令执行成功`);
    } catch (error) {
      console.error('Android控制错误:', error);
      message.error(`Android控制失败: ${error.message}`);
    }
  };

  const androidControlMenu = {
    items: [
      {
        key: 'home',
        label: '返回主页',
        icon: <HomeOutlined />,
        onClick: () => handleAndroidControl('home'),
      },
      {
        key: 'back',
        label: '返回',
        icon: <ArrowLeftOutlined />,
        onClick: () => handleAndroidControl('back'),
      },
      {
        key: 'power',
        label: '电源键',
        icon: <PoweroffOutlined />,
        onClick: () => handleAndroidControl('power'),
      },
      {
        key: 'rotate',
        label: '旋转屏幕',
        icon: <RotateRightOutlined />,
        onClick: () => handleAndroidControl('rotate'),
      },
    ],
  };

  return (
    <div className="android-toolbar">
      <Space>
        <Button
          type={selectionMode === 'area' ? 'primary' : 'default'}
          icon={<CameraOutlined />}
          onClick={() => setSelectionMode(selectionMode === 'area' ? 'none' : 'area')}
          disabled={!selectedDeviceSerial}
        >
          区域截图
        </Button>

        <Button
          type={selectionMode === 'node' ? 'primary' : 'default'}
          onClick={() => setSelectionMode(selectionMode === 'node' ? 'none' : 'node')}
          disabled={!selectedDeviceSerial}
        >
          节点选择
        </Button>

        <Dropdown menu={androidControlMenu} disabled={!selectedDeviceSerial}>
          <Button icon={<MobileOutlined />}>
            设备控制
          </Button>
        </Dropdown>

        <Tooltip title="刷新UI树">
          <Button
            icon={<ReloadOutlined />}
            onClick={() => {
              // 触发UI树刷新
              if (selectedDeviceSerial) {
                fetch(`/api/android/ui/refresh/${selectedDeviceSerial}`, {
                  method: 'POST'
                }).then(() => {
                  message.success('Android UI树已刷新');
                }).catch(error => {
                  message.error('刷新Android UI树失败');
                });
              }
            }}
            disabled={!selectedDeviceSerial}
          />
        </Tooltip>
      </Space>
    </div>
  );
};
```

## 总结

这个Android Root设备前端可视化界面开发指南提供了完整的技术实现方案，专门针对Root权限的Android设备进行了深度优化：

### 核心特性

1. **Android Root设备专用** - 完全支持Root权限操作和系统级访问
2. **双协议通信** - WebSocket + WebRTC实现低延迟控制和高质量视频传输  
3. **uiautomator2集成** - 直接使用uiautomator2源码进行系统级UI解析
4. **scrcpy集成** - 使用scrcpy源码实现硬件加速屏幕传输
5. **H.264硬件解码** - Web Codecs API支持的高性能视频渲染
6. **Root权限增强** - 支持framebuffer直接访问、SurfaceFlinger操作等高级功能

### 技术优势

- **高性能**: H.264硬件编解码 + WebRTC P2P传输
- **低延迟**: WebSocket控制通道 < 20ms延迟
- **系统级访问**: Root权限深度集成，支持系统UI和隐藏界面
- **实时交互**: 双协议自动切换，保证最佳用户体验
- **可视化增强**: 丰富的UI节点信息展示和Root权限操作支持

### 应用场景

- Android应用UI自动化测试
- 系统级界面分析和调试  
- Root设备管理和监控
- 移动端性能测试和优化
- Android逆向工程辅助

该方案通过Root权限和源码级集成，实现了比标准Android调试工具更强大的功能和更好的性能表现。

这个前端可视化指南提供了完整的Android Root设备UI分析平台前端实现方案，包括实时屏幕显示、UI元素交互、区域截取和设备管理等核心功能。