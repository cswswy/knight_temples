# Android Root设备UI分析平台部署指南

## 容器化部署架构

### 1. Docker 容器化

#### 1.1 API Gateway 服务
```dockerfile
# deployments/docker/gateway/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/gateway ./cmd/gateway
COPY internal/gateway ./internal/gateway
COPY internal/common ./internal/common
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gateway cmd/gateway/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/gateway .
COPY configs/gateway.yaml ./configs/

EXPOSE 8080
CMD ["./gateway"]
```

#### 1.2 Android Root设备管理服务
```dockerfile
# deployments/docker/android-device-manager/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# 安装网络工具和Java开发环境
RUN apk add --no-cache curl netcat-openbsd openjdk11-jdk

COPY cmd/android-device-manager ./cmd/android-device-manager
COPY internal/android ./internal/android
COPY internal/common ./internal/common
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o android-device-manager cmd/android-device-manager/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates android-tools openjdk11-jre tzdata
WORKDIR /root/

COPY --from=builder /app/android-device-manager .
COPY configs/android-device-manager.yaml ./configs/
COPY assets/ ./assets/
# scrcpy和uiautomator2源码
COPY sources/scrcpy/ ./sources/scrcpy/
COPY sources/uiautomator2/ ./sources/uiautomator2/

EXPOSE 8081
CMD ["./android-device-manager"]
```

#### 1.3 scrcpy视频流服务
```dockerfile
# deployments/docker/scrcpy-video-stream/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/scrcpy-video-stream ./cmd/scrcpy-video-stream
COPY internal/scrcpy ./internal/scrcpy
COPY internal/common ./internal/common
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o scrcpy-video-stream cmd/scrcpy-video-stream/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates curl netcat-openbsd openjdk11-jre tzdata
WORKDIR /root/

COPY --from=builder /app/scrcpy-video-stream .
COPY configs/scrcpy-video-stream.yaml ./configs/
# scrcpy编译后的服务端
COPY assets/scrcpy-server/ ./assets/scrcpy-server/

EXPOSE 8082
CMD ["./scrcpy-video-stream"]
```

#### 1.4 uiautomator2 UI解析服务
```dockerfile
# deployments/docker/uiautomator2-ui-parser/Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/uiautomator2-ui-parser ./cmd/uiautomator2-ui-parser
COPY internal/uiautomator2 ./internal/uiautomator2
COPY internal/common ./internal/common
COPY pkg ./pkg

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o uiautomator2-ui-parser cmd/uiautomator2-ui-parser/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates curl netcat-openbsd openjdk11-jre tzdata
WORKDIR /root/

COPY --from=builder /app/uiautomator2-ui-parser .
COPY configs/uiautomator2-ui-parser.yaml ./configs/
# uiautomator2编译后的APK
COPY assets/uiautomator2-apks/ ./assets/uiautomator2-apks/

EXPOSE 8083
CMD ["./uiautomator2-ui-parser"]
```

#### 1.5 前端应用
```dockerfile
# frontend/Dockerfile
FROM node:18-alpine AS builder

WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production

COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY deployments/nginx/nginx.conf /etc/nginx/nginx.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### 2. Docker Compose 开发环境

```yaml
# docker-compose.dev.yml
version: '3.8'

services:
  # 基础设施
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: android_root_platform
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

  # 应用服务
  gateway:
    build:
      context: ./android-root-backend
      dockerfile: deployments/docker/gateway/Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgresql://postgres:password@postgres:5432/android_root_platform?sslmode=disable
      - REDIS_URL=redis://redis:6379
      - UNIFIED_ROOT_CONNECTION_MANAGER_URL=http://unified-root-connection-manager:8080
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy

  # 统一Root设备连接管理器 - 单一WebSocket连接，按需启动服务
  unified-root-connection-manager:
    build:
      context: ./android-root-backend
      dockerfile: deployments/docker/unified-root-connection-manager/Dockerfile
    ports:
      - "8080:8080"    # 统一WebSocket连接端口
    environment:
      - DATABASE_URL=postgresql://postgres:password@postgres:5432/android_root_platform?sslmode=disable
      - REDIS_URL=redis://redis:6379
      - JAVA_HOME=/usr/lib/jvm/java-11-openjdk
      - UNIFIED_ROOT_WEBSOCKET_PORT=8080    # 统一Root设备WebSocket端口
      - ROOT_DEVICE_DISCOVERY_RANGE=192.168.1.0/24  # Root设备网络发现范围
      - SERVICE_ON_DEMAND=true             # 按需启动服务模式
      - MAX_ROOT_CONNECTIONS=50            # 最大Root设备连接数
      - CONNECTION_TIMEOUT=300             # 连接超时时间(秒)
    volumes:
      - ./sources:/opt/sources             # scrcpy和uiautomator2源码
      - root_device_logs:/var/log/root-devices  # Root设备日志
    networks:
      - android-root-network
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy

  # 注意：scrcpy和uiautomator2服务现在通过统一连接管理器按需启动
  # 以下服务配置仅作为备用或调试用途

  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    ports:
      - "3000:80"
    depends_on:
      - gateway

volumes:
  postgres_data:
  redis_data:

networks:
  android-root-network:
    driver: bridge
    ipam:
      driver: default
      config:
        - subnet: 172.20.0.0/16
```

## Kubernetes 生产部署

### 1. 命名空间和配置

```yaml
# deployments/k8s/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: android-root-platform
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: android-platform-config
  namespace: android-root-platform
data:
  database_url: "postgresql://postgres:password@postgres-service:5432/android_root_platform?sslmode=disable"
  redis_url: "redis://redis-service:6379"
  log_level: "info"
  max_android_devices: "20"  # Android Root设备连接数限制
  max_concurrent_scrcpy_streams: "10"  # scrcpy并发流数限制
  scrcpy_bitrate: "8000000"  # scrcpy默认码率
  uiautomator2_timeout: "30"  # uiautomator2响应超时
  java_home: "/usr/lib/jvm/java-11-openjdk"
```

### 2. 数据库部署

```yaml
# deployments/k8s/postgres.yaml
apiVersion: v1
kind: Secret
metadata:
  name: postgres-secret
  namespace: android-root-platform
type: Opaque
data:
  password: cGFzc3dvcmQ=  # base64 encoded 'password'
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: postgres-pvc
  namespace: android-root-platform
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 20Gi  # Android设备数据需要更大存储
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: postgres
  namespace: android-root-platform
spec:
  replicas: 1
  selector:
    matchLabels:
      app: postgres
  template:
    metadata:
      labels:
        app: postgres
    spec:
      containers:
      - name: postgres
        image: postgres:15
        env:
        - name: POSTGRES_DB
          value: android_root_platform
        - name: POSTGRES_USER
          value: postgres
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        ports:
        - containerPort: 5432
        volumeMounts:
        - name: postgres-storage
          mountPath: /var/lib/postgresql/data
        resources:
          requests:
            memory: "1Gi"  # Android数据处理需要更多内存
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
      volumes:
      - name: postgres-storage
        persistentVolumeClaim:
          claimName: postgres-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
  namespace: android-root-platform
spec:
  selector:
    app: postgres
  ports:
  - port: 5432
    targetPort: 5432
```

### 3. Redis 部署

```yaml
# deployments/k8s/redis.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  namespace: android-root-platform
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
        resources:
          requests:
            memory: "512Mi"  # Android视频帧缓存需要更多内存
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        command: ["redis-server"]
        args: [
          "--maxmemory", "800mb",
          "--maxmemory-policy", "allkeys-lru",
          "--tcp-keepalive", "300",
          "--timeout", "0"
        ]
---
apiVersion: v1
kind: Service
metadata:
  name: redis-service
  namespace: android-root-platform
spec:
  selector:
    app: redis
  ports:
  - port: 6379
    targetPort: 6379
```

### 4. API Gateway 部署

```yaml
# deployments/k8s/gateway.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gateway
  namespace: android-root-platform
spec:
  replicas: 2  # Android专用网关无需过多副本
  selector:
    matchLabels:
      app: gateway
  template:
    metadata:
      labels:
        app: gateway
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
    spec:
      containers:
      - name: gateway
        image: android-root-platform/gateway:latest
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: android-platform-config
        env:
        - name: SERVICE_PORT
          value: "8080"
        - name: ANDROID_DEVICE_MANAGER_URL
          value: "http://android-device-manager-service:8081"
        - name: SCRCPY_VIDEO_STREAM_URL
          value: "http://scrcpy-video-stream-service:8082"
        - name: UIAUTOMATOR2_UI_PARSER_URL
          value: "http://uiautomator2-ui-parser-service:8083"
        resources:
          requests:
            memory: "512Mi"  # WebSocket + WebRTC需要更多内存
            cpu: "300m"
          limits:
            memory: "1Gi"
            cpu: "800m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /android-root/status
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: gateway-service
  namespace: android-root-platform
spec:
  selector:
    app: gateway
  ports:
  - port: 80
    targetPort: 8080
    name: http
  - port: 443
    targetPort: 8080
    name: https
  type: LoadBalancer
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gateway-hpa
  namespace: android-root-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gateway
  minReplicas: 2
  maxReplicas: 5  # Android平台无需过多副本
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### 5. Android Root设备管理服务部署

```yaml
# deployments/k8s/android-device-manager.yaml
apiVersion: apps/v1
kind: Deployment  # 改用Deployment支持网络化Root设备管理
metadata:
  name: android-device-manager
  namespace: android-root-platform
spec:
  replicas: 2  # Root设备网络发现服务副本
  selector:
    matchLabels:
      app: android-device-manager
  template:
    metadata:
      labels:
        app: android-device-manager
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8081"
    spec:
      containers:
      - name: android-device-manager
        image: android-root-platform/android-device-manager:latest
        ports:
        - containerPort: 8081
        envFrom:
        - configMapRef:
            name: android-platform-config
        env:
        - name: SERVICE_PORT
          value: "8081"
        - name: ROOT_DEVICE_DISCOVERY_RANGE
          value: "192.168.1.0/24"  # Root设备网络发现范围
        - name: ROOT_WEBSOCKET_PORT
          value: "8080"  # Root设备WebSocket端口
        - name: ROOT_WEBRTC_PORT
          value: "9080"  # Root设备WebRTC端口
        - name: NODE_NAME
          valueFrom:
            fieldRef:
              fieldPath: spec.nodeName
        volumeMounts:
        - name: android-sources
          mountPath: /opt/sources
        - name: android-assets
          mountPath: /root/assets
        securityContext:
          capabilities:
            add:
            - NET_ADMIN  # 网络Root设备发现权限
            - NET_RAW    # 网络扫描权限
        resources:
          requests:
            memory: "1Gi"  # Android Root设备网络管理需要更多内存
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
      volumes:
      - name: android-sources
        configMap:
          name: android-sources-config
      - name: android-assets
        configMap:
          name: android-device-assets
---
apiVersion: v1
kind: Service
metadata:
  name: android-device-manager-service
  namespace: android-root-platform
spec:
  selector:
    app: android-device-manager
  ports:
  - port: 8081
    targetPort: 8081
  type: ClusterIP
```

### 6. scrcpy视频流服务部署

```yaml
# deployments/k8s/scrcpy-video-stream.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scrcpy-video-stream
  namespace: android-root-platform
spec:
  replicas: 2  # scrcpy Root设备视频流服务需要2个副本处理并发流
  selector:
    matchLabels:
      app: scrcpy-video-stream
  template:
    metadata:
      labels:
        app: scrcpy-video-stream
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8082"
    spec:
      containers:
      - name: scrcpy-video-stream
        image: android-root-platform/scrcpy-video-stream:latest
        ports:
        - containerPort: 8082
        - containerPort: 7000  # scrcpy WebSocket动态端口范围开始
        - containerPort: 7001
        - containerPort: 7002
        - containerPort: 7003
        - containerPort: 7004
        envFrom:
        - configMapRef:
            name: android-platform-config
        env:
        - name: SERVICE_PORT
          value: "8082"
        - name: ROOT_DEVICE_DISCOVERY_RANGE
          value: "192.168.1.0/24"  # Root设备网络发现范围
        - name: SCRCPY_WEBSOCKET_PORT_RANGE_START
          value: "7000"
        - name: SCRCPY_WEBSOCKET_PORT_RANGE_END
          value: "7010"
        - name: SCRCPY_WEBRTC_ENABLED
          value: "true"  # 启用WebRTC视频传输
        resources:
          requests:
            memory: "1Gi"  # H.264 Root设备视频处理需要大量内存
            cpu: "800m"    # 视频编解码需要更多CPU
          limits:
            memory: "2Gi"
            cpu: "1500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8082
          initialDelaySeconds: 30
          periodSeconds: 15
        readinessProbe:
          httpGet:
            path: /ready
            port: 8082
          initialDelaySeconds: 10
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: scrcpy-video-stream-service
  namespace: android-root-platform
spec:
  selector:
    app: scrcpy-video-stream
  ports:
  - port: 8082
    targetPort: 8082
    name: http
  - port: 7000
    targetPort: 7000
    name: scrcpy-7000
  - port: 7001
    targetPort: 7001
    name: scrcpy-7001
  - port: 7002
    targetPort: 7002
    name: scrcpy-7002
  - port: 7003
    targetPort: 7003
    name: scrcpy-7003
  - port: 7004
    targetPort: 7004
    name: scrcpy-7004
  type: ClusterIP
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: scrcpy-video-stream-hpa
  namespace: android-root-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: scrcpy-video-stream
  minReplicas: 2
  maxReplicas: 8  # 根据并发视频流数量扩展
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 75  # scrcpy CPU密集型
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

### 7. uiautomator2 UI解析服务部署

```yaml
# deployments/k8s/uiautomator2-ui-parser.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: uiautomator2-ui-parser
  namespace: android-root-platform
spec:
  replicas: 2
  selector:
    matchLabels:
      app: uiautomator2-ui-parser
  template:
    metadata:
      labels:
        app: uiautomator2-ui-parser
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8083"
    spec:
      containers:
      - name: uiautomator2-ui-parser
        image: android-root-platform/uiautomator2-ui-parser:latest
        ports:
        - containerPort: 8083
        - containerPort: 8000  # uiautomator2 WebSocket动态端口范围开始
        - containerPort: 8001
        - containerPort: 8002
        - containerPort: 8003
        - containerPort: 8004
        envFrom:
        - configMapRef:
            name: android-platform-config
        env:
        - name: SERVICE_PORT
          value: "8083"
        - name: ROOT_DEVICE_DISCOVERY_RANGE
          value: "192.168.1.0/24"  # Root设备网络发现范围
        - name: UIAUTOMATOR2_WEBSOCKET_PORT_RANGE_START
          value: "8000"
        - name: UIAUTOMATOR2_WEBSOCKET_PORT_RANGE_END
          value: "8010"
        - name: ROOT_UI_PARSING_ENABLED
          value: "true"  # 启用Root权限UI解析
        resources:
          requests:
            memory: "800Mi"  # Root UI解析需要较多内存
            cpu: "400m"
          limits:
            memory: "1.5Gi"
            cpu: "800m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8083
          initialDelaySeconds: 30
          periodSeconds: 15
        readinessProbe:
          httpGet:
            path: /ready
            port: 8083
          initialDelaySeconds: 10
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: uiautomator2-ui-parser-service
  namespace: android-root-platform
spec:
  selector:
    app: uiautomator2-ui-parser
  ports:
  - port: 8083
    targetPort: 8083
    name: http
  - port: 8000
    targetPort: 8000
    name: uiautomator2-8000
  - port: 8001
    targetPort: 8001
    name: uiautomator2-8001
  - port: 8002
    targetPort: 8002
    name: uiautomator2-8002
  - port: 8003
    targetPort: 8003
    name: uiautomator2-8003
  - port: 8004
    targetPort: 8004
    name: uiautomator2-8004
  type: ClusterIP
---
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: uiautomator2-ui-parser-hpa
  namespace: android-root-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: uiautomator2-ui-parser
  minReplicas: 2
  maxReplicas: 6
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Android专用生产环境配置

### 1. Nginx配置

```nginx
# deployments/nginx/nginx.conf
upstream android_gateway_backend {
    least_conn;
    server gateway-service:80 max_fails=3 fail_timeout=30s;
}

# WebSocket + WebRTC双协议负载均衡
upstream android_websocket_backend {
    hash $remote_addr consistent;  # WebSocket粘性会话
    server gateway-service:80 max_fails=3 fail_timeout=30s;
}

upstream android_webrtc_backend {
    hash $remote_addr consistent;  # WebRTC P2P粘性会话
    server gateway-service:80 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name android-ui-platform.example.com;
    
    # 重定向到HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name android-ui-platform.example.com;
    
    # SSL配置
    ssl_certificate /etc/nginx/ssl/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    
    # 安全头
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains";
    
    # 静态文件缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff2?)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
        root /usr/share/nginx/html;
        try_files $uri $uri/ =404;
    }
    
    # Android设备WebSocket连接
    location /comm/ws/android-device/ {
        proxy_pass http://android_websocket_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400s;  # Android长连接
        proxy_send_timeout 86400s;
    }
    
    # Android WebRTC信令
    location /comm/webrtc/ {
        proxy_pass http://android_webrtc_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 300s;   # WebRTC信令超时
        proxy_send_timeout 300s;
    }
    
    # Android API代理
    location /api/v1/android/ {
        proxy_pass http://android_gateway_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Android设备限流
        limit_req zone=android_api burst=30 nodelay;
        limit_req_status 429;
        
        # Android操作超时设置
        proxy_connect_timeout 10s;
        proxy_send_timeout 60s;   # Android操作可能较慢
        proxy_read_timeout 60s;
    }
    
    # 前端应用
    location / {
        root /usr/share/nginx/html;
        try_files $uri $uri/ /index.html;
        
        # Android平台安全策略
        add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; font-src 'self'; media-src 'self' blob:;";
    }
    
    # Android设备健康检查
    location /android-root/status {
        proxy_pass http://android_gateway_backend;
        access_log off;
    }
}

# Android专用限流配置
http {
    limit_req_zone $binary_remote_addr zone=android_api:10m rate=20r/s;  # Android API限流
    limit_req_zone $binary_remote_addr zone=android_device:10m rate=5r/s; # 设备操作限流
    
    # 连接限制
    limit_conn_zone $binary_remote_addr zone=android_perip:10m;
    limit_conn android_perip 20;  # Android设备允许更多连接
}
```

### 2. 监控和日志

```yaml
# deployments/k8s/monitoring.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-config
  namespace: android-root-platform
data:
  prometheus.yml: |
    global:
      scrape_interval: 15s
    
    scrape_configs:
    - job_name: 'android-gateway'
      static_configs:
      - targets: ['gateway-service:8080']
      metrics_path: '/metrics'
      
    - job_name: 'android-device-manager'
      static_configs:
      - targets: ['android-device-manager-service:8081']
      metrics_path: '/metrics'
      
    - job_name: 'scrcpy-video-stream'
      static_configs:
      - targets: ['scrcpy-video-stream-service:8082']
      metrics_path: '/metrics'
      
    - job_name: 'uiautomator2-ui-parser'
      static_configs:
      - targets: ['uiautomator2-ui-parser-service:8083']
      metrics_path: '/metrics'
      
    - job_name: 'kubernetes-android-pods'
      kubernetes_sd_configs:
      - role: pod
        namespaces:
          names:
          - android-root-platform
      relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
        action: replace
        target_label: __metrics_path__
        regex: (.+)
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: prometheus
  namespace: android-root-platform
spec:
  replicas: 1
  selector:
    matchLabels:
      app: prometheus
  template:
    metadata:
      labels:
        app: prometheus
    spec:
      containers:
      - name: prometheus
        image: prom/prometheus:latest
        ports:
        - containerPort: 9090
        volumeMounts:
        - name: config
          mountPath: /etc/prometheus
        args:
        - '--config.file=/etc/prometheus/prometheus.yml'
        - '--storage.tsdb.path=/prometheus'
        - '--web.console.libraries=/etc/prometheus/console_libraries'
        - '--web.console.templates=/etc/prometheus/consoles'
        - '--storage.tsdb.retention.time=7d'  # Android平台日志保留时间
        resources:
          requests:
            memory: "1Gi"     # Android设备监控需要更多内存
            cpu: "300m"
          limits:
            memory: "2Gi"
            cpu: "800m"
      volumes:
      - name: config
        configMap:
          name: prometheus-config
---
apiVersion: v1
kind: Service
metadata:
  name: prometheus-service
  namespace: android-root-platform
spec:
  selector:
    app: prometheus
  ports:
  - port: 9090
    targetPort: 9090
```

### 3. 日志聚合

```yaml
# deployments/k8s/logging.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: fluentd-config
  namespace: android-root-platform
data:
  fluent.conf: |
    <source>
      @type tail
      path /var/log/containers/*.log
      pos_file /var/log/fluentd-containers.log.pos
      tag kubernetes.*
      read_from_head true
      <parse>
        @type json
        time_format %Y-%m-%dT%H:%M:%S.%NZ
      </parse>
    </source>
    
    <filter kubernetes.**>
      @type kubernetes_metadata
    </filter>
    
    # Android设备日志过滤和增强
    <filter kubernetes.android-root-platform.**>
      @type record_transformer
      <record>
        platform android
        log_type ${tag_parts[2] =~ /android-device-manager/ ? "device_mgmt" : tag_parts[2] =~ /scrcpy/ ? "video_stream" : tag_parts[2] =~ /uiautomator2/ ? "ui_parsing" : "general"}
      </record>
    </filter>
    
    <match kubernetes.**>
      @type elasticsearch
      host elasticsearch-service
      port 9200
      index_name android-root-platform-logs
      type_name _doc
    </match>
---
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: fluentd
  namespace: android-root-platform
spec:
  selector:
    matchLabels:
      app: fluentd
  template:
    metadata:
      labels:
        app: fluentd
    spec:
      containers:
      - name: fluentd
        image: fluent/fluentd-kubernetes-daemonset:v1-debian-elasticsearch
        env:
        - name: FLUENT_ELASTICSEARCH_HOST
          value: "elasticsearch-service"
        - name: FLUENT_ELASTICSEARCH_PORT
          value: "9200"
        volumeMounts:
        - name: config
          mountPath: /fluentd/etc
        - name: varlog
          mountPath: /var/log
        - name: varlibdockercontainers
          mountPath: /var/lib/docker/containers
          readOnly: true
        resources:
          requests:
            memory: "200Mi"
            cpu: "100m"
          limits:
            memory: "400Mi"
            cpu: "200m"
      volumes:
      - name: config
        configMap:
          name: fluentd-config
      - name: varlog
        hostPath:
          path: /var/log
      - name: varlibdockercontainers
        hostPath:
          path: /var/lib/docker/containers
```

## 扩展策略

### 1. Android设备专用水平扩展配置

```yaml
# deployments/k8s/hpa-android-advanced.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gateway-android-advanced-hpa
  namespace: android-root-platform
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gateway
  minReplicas: 2
  maxReplicas: 10  # Android设备连接数量有限，无需过多副本
  metrics:
  # CPU使用率 - Android视频处理CPU密集
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 75  # Android H.264处理需要更多CPU
  # 内存使用率 - Android视频帧缓存
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  # Android设备连接数
  - type: Pods
    pods:
      metric:
        name: android_device_connections
      target:
        type: AverageValue
        averageValue: "5"  # 每个Pod最多处理5个Android设备
  # Android WebSocket + WebRTC连接数
  - type: Pods
    pods:
      metric:
        name: dual_protocol_connections
      target:
        type: AverageValue
        averageValue: "10"  # 双协议连接数
  # scrcpy视频流负载
  - type: External
    external:
      metric:
        name: scrcpy_video_streams
        selector:
          matchLabels:
            service: scrcpy-video-stream
      target:
        type: Value
        value: "8"  # 最多8个并发视频流
  behavior:
    scaleUp:
      stabilizationWindowSeconds: 30  # Android设备连接响应要快
      policies:
      - type: Percent
        value: 50
        periodSeconds: 15
    scaleDown:
      stabilizationWindowSeconds: 180  # Android设备断开需要稳定时间
      policies:
      - type: Percent
        value: 20
        periodSeconds: 60
```

### 2. Android设备专用垂直扩展配置

```yaml
# deployments/k8s/android-vpa.yaml
apiVersion: autoscaling.k8s.io/v1
kind: VerticalPodAutoscaler
metadata:
  name: android-gateway-vpa
  namespace: android-root-platform
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gateway
  updatePolicy:
    updateMode: "Auto"
  resourcePolicy:
    containerPolicies:
    - containerName: gateway
      minAllowed:
        cpu: 200m        # Android WebSocket + WebRTC处理最小需求
        memory: 256Mi     # Android双协议通信缓存
      maxAllowed:
        cpu: 2           # Android H.264处理上限
        memory: 4Gi      # Android视频帧缓存上限
      controlledResources: ["cpu", "memory"]
---
apiVersion: autoscaling.k8s.io/v1
kind: VerticalPodAutoscaler
metadata:
  name: scrcpy-video-stream-vpa
  namespace: android-root-platform
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: scrcpy-video-stream
  updatePolicy:
    updateMode: "Auto"
  resourcePolicy:
    containerPolicies:
    - containerName: scrcpy-video-stream
      minAllowed:
        cpu: 500m        # scrcpy H.264编码最小需求
        memory: 512Mi     # 视频帧缓存
      maxAllowed:
        cpu: 3           # H.264硬件编码上限
        memory: 8Gi      # 多设备视频流上限
      controlledResources: ["cpu", "memory"]
```

### 3. 集群自动扩展

```yaml
# deployments/k8s/cluster-autoscaler.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: cluster-autoscaler
  namespace: kube-system
spec:
  selector:
    matchLabels:
      app: cluster-autoscaler
  template:
    metadata:
      labels:
        app: cluster-autoscaler
    spec:
      containers:
      - image: k8s.gcr.io/autoscaling/cluster-autoscaler:v1.21.0
        name: cluster-autoscaler
        resources:
          limits:
            cpu: 100m
            memory: 300Mi
          requests:
            cpu: 100m
            memory: 300Mi
        command:
        - ./cluster-autoscaler
        - --v=4
        - --stderrthreshold=info
        - --cloud-provider=aws
        - --skip-nodes-with-local-storage=false
        - --expander=least-waste
        - --node-group-auto-discovery=asg:tag=k8s.io/cluster-autoscaler/enabled,k8s.io/cluster-autoscaler/mobile-ui-platform
        - --balance-similar-node-groups
        - --skip-nodes-with-system-pods=false
        env:
        - name: AWS_REGION
          value: us-west-2
```

## 性能优化

### 1. 数据库优化

```sql
-- 性能优化索引
CREATE INDEX CONCURRENTLY idx_devices_status ON devices(status) WHERE status = 'connected';
CREATE INDEX CONCURRENTLY idx_ui_trees_device_timestamp ON ui_trees(device_id, created_at DESC);
CREATE INDEX CONCURRENTLY idx_screenshots_device_timestamp ON screenshots(device_id, created_at DESC);

-- 分区表设置
CREATE TABLE screenshots_2024 PARTITION OF screenshots 
FOR VALUES FROM ('2024-01-01') TO ('2025-01-01');

-- 自动清理旧数据
CREATE OR REPLACE FUNCTION cleanup_old_screenshots()
RETURNS void AS $$
BEGIN
    DELETE FROM screenshots 
    WHERE created_at < NOW() - INTERVAL '30 days';
    
    DELETE FROM ui_trees 
    WHERE created_at < NOW() - INTERVAL '7 days';
END;
$$ LANGUAGE plpgsql;

SELECT cron.schedule('cleanup-screenshots', '0 2 * * *', 'SELECT cleanup_old_screenshots();');
```

### 2. Redis 缓存策略

```yaml
# redis 配置优化
apiVersion: v1
kind: ConfigMap
metadata:
  name: redis-config
  namespace: mobile-ui-platform
data:
  redis.conf: |
    # 内存优化
    maxmemory 1gb
    maxmemory-policy allkeys-lru
    
    # 持久化配置
    save 900 1
    save 300 10  
    save 60 10000
    
    # 网络优化
    tcp-keepalive 300
    timeout 0
    
    # 性能优化
    hash-max-ziplist-entries 512
    hash-max-ziplist-value 64
    list-max-ziplist-size -2
    set-max-intset-entries 512
    
    # 安全配置
    requirepass your-redis-password
    rename-command FLUSHALL ""
    rename-command FLUSHDB ""
```

### 3. CDN 配置

```yaml
# deployments/k8s/cdn-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: cdn-config
  namespace: mobile-ui-platform
data:
  cloudflare-config.json: |
    {
      "cache_rules": [
        {
          "expression": "(http.request.uri.path matches \"^/static/.*\\.(js|css|png|jpg|jpeg|gif|ico|svg|woff2?)$\")",
          "action": "cache",
          "cache_ttl": 31536000,
          "edge_cache_ttl": 31536000
        },
        {
          "expression": "(http.request.uri.path matches \"^/api/.*\")",
          "action": "bypass_cache"
        }
      ],
      "compression": {
        "algorithms": ["gzip", "brotli"]
      },
      "minify": {
        "css": true,
        "html": true,
        "js": true
      }
    }
```

## 安全配置

### 1. 网络策略

```yaml
# deployments/k8s/network-policy.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: android-root-platform-netpol
  namespace: android-root-platform
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8080
  - from:
    - podSelector:
        matchLabels:
          app: gateway
    ports:
    - protocol: TCP
      port: 8081
    - protocol: TCP
      port: 8082
    - protocol: TCP
      port: 8083
  egress:
  - to: []
    ports:
    - protocol: TCP
      port: 5432  # PostgreSQL
    - protocol: TCP
      port: 6379  # Redis
  - to: []
    ports:
    - protocol: TCP
      port: 80   # HTTP
    - protocol: TCP
      port: 443  # HTTPS
    - protocol: TCP
      port: 53   # DNS
    - protocol: UDP
      port: 53   # DNS
```

### 2. Pod 安全策略

```yaml
# deployments/k8s/pod-security-policy.yaml
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: android-root-platform-psp
  namespace: android-root-platform
spec:
  privileged: false
  allowPrivilegeEscalation: false
  allowedCapabilities:
    - 'NET_ADMIN'  # Android Root设备网络发现权限
    - 'NET_RAW'    # 网络扫描权限
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
    - 'persistentVolumeClaim'
  runAsUser:
    rule: 'MustRunAsNonRoot'
  seLinux:
    rule: 'RunAsAny'
  fsGroup:
    rule: 'RunAsAny'
  seccomp:
    rule: 'MustRunAs'
    profiles:
      - 'runtime/default'
---
# Android Root设备管理服务专用策略（网络发现和Root权限通信）
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: android-root-device-manager-psp
  namespace: android-root-platform
spec:
  privileged: false
  allowPrivilegeEscalation: false
  allowedCapabilities:
    - 'NET_ADMIN'   # Root设备网络发现
    - 'NET_RAW'     # 网络扫描和Root设备连接
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
    - 'persistentVolumeClaim'
  runAsUser:
    rule: 'MustRunAsNonRoot'
  seLinux:
    rule: 'RunAsAny'
  fsGroup:
    rule: 'RunAsAny'
```

### 3. 服务网格安全

```yaml
# deployments/k8s/istio-security.yaml
apiVersion: security.istio.io/v1beta1
kind: PeerAuthentication
metadata:
  name: default
  namespace: android-root-platform
spec:
  mtls:
    mode: STRICT
---
apiVersion: security.istio.io/v1beta1
kind: AuthorizationPolicy
metadata:
  name: allow-gateway
  namespace: android-root-platform
spec:
  selector:
    matchLabels:
      app: gateway
  rules:
  - from:
    - source:
        principals: ["cluster.local/ns/istio-system/sa/istio-ingressgateway-service-account"]
  - to:
    - operation:
        methods: ["GET", "POST", "PUT", "DELETE"]
---
apiVersion: security.istio.io/v1beta1
kind: AuthorizationPolicy
metadata:
  name: deny-all
  namespace: android-root-platform
spec:
  {}  # 默认拒绝所有未明确允许的流量
```

## 运维和监控

### 1. 健康检查

```go
// 服务健康检查实现
func (h *HealthHandler) HealthCheck(c *gin.Context) {
    checks := make(map[string]interface{})
    
    // 数据库连接检查
    if err := h.db.Ping(); err != nil {
        checks["database"] = map[string]interface{}{
            "status": "unhealthy",
            "error":  err.Error(),
        }
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "unhealthy",
            "checks": checks,
        })
        return
    }
    checks["database"] = map[string]interface{}{
        "status": "healthy",
    }
    
    // Redis 连接检查
    if _, err := h.redis.Ping().Result(); err != nil {
        checks["redis"] = map[string]interface{}{
            "status": "unhealthy",
            "error":  err.Error(),
        }
        c.JSON(http.StatusServiceUnavailable, gin.H{
            "status": "unhealthy",
            "checks": checks,
        })
        return
    }
    checks["redis"] = map[string]interface{}{
        "status": "healthy",
    }
    
    // 设备连接检查
    deviceCount := h.deviceManager.GetConnectedAndroidDeviceCount()
    checks["android_devices"] = map[string]interface{}{
        "status":           "healthy",
        "connected_count": deviceCount,
    }
    
    c.JSON(http.StatusOK, gin.H{
        "status": "healthy",
        "checks": checks,
        "timestamp": time.Now().Unix(),
    })
}
```

### 2. 告警规则

```yaml
# deployments/k8s/alertmanager-config.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: alertmanager-config
  namespace: android-root-platform
data:
  alertmanager.yml: |
    global:
      smtp_smarthost: 'smtp.example.com:587'
      smtp_from: 'alerts@example.com'
    
    route:
      group_by: ['alertname']
      group_wait: 10s
      group_interval: 10s
      repeat_interval: 1h
      receiver: 'default'
      routes:
      - match:
          severity: critical
        receiver: 'critical-alerts'
    
    receivers:
    - name: 'default'
      email_configs:
      - to: 'team@example.com'
        subject: 'Android Root Platform Alert'
        body: |
          {{ range .Alerts }}
          Alert: {{ .Annotations.summary }}
          Description: {{ .Annotations.description }}
          {{ end }}
    
    - name: 'critical-alerts'
      email_configs:
      - to: 'oncall@example.com'
        subject: 'CRITICAL: Android Root Platform Alert'
      slack_configs:
      - api_url: 'https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK'
        channel: '#alerts'
        text: '{{ range .Alerts }}{{ .Annotations.summary }}{{ end }}'
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: prometheus-rules
  namespace: android-root-platform
data:
  rules.yml: |
    groups:
    - name: android-root-platform-alerts
      rules:
      - alert: HighCPUUsage
        expr: rate(container_cpu_usage_seconds_total[5m]) > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High CPU usage detected"
          description: "CPU usage is above 80% for 5 minutes"
      
      - alert: HighMemoryUsage
        expr: container_memory_usage_bytes / container_spec_memory_limit_bytes > 0.9
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage detected"
          description: "Memory usage is above 90% for 5 minutes"
      
      - alert: DatabaseConnectionFailed
        expr: up{job="postgres"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Database connection failed"
          description: "PostgreSQL database is not responding"
      
      - alert: DeviceDisconnected
        expr: connected_devices_total < 1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "No devices connected"
          description: "All mobile devices are disconnected"
```

### 3. 自动备份

```yaml
# deployments/k8s/backup-job.yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: postgres-backup
  namespace: android-root-platform
spec:
  schedule: "0 2 * * *"  # 每天凌晨2点执行
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: postgres-backup
            image: postgres:15
            env:
            - name: PGPASSWORD
              valueFrom:
                secretKeyRef:
                  name: postgres-secret
                  key: password
            command:
            - /bin/bash
            - -c
            - |
              DATE=$(date +%Y%m%d_%H%M%S)
              BACKUP_FILE="android_root_platform_backup_${DATE}.sql"
              
              # 创建备份
              pg_dump -h postgres-service -U postgres -d android_root_platform > /tmp/${BACKUP_FILE}
              
              # 上传到S3
              aws s3 cp /tmp/${BACKUP_FILE} s3://android-root-platform-backups/${BACKUP_FILE}
              
              # 清理本地文件
              rm /tmp/${BACKUP_FILE}
              
              # 保留最近7天的备份
              aws s3 ls s3://android-root-platform-backups/ | \
              awk '{print $4}' | \
              sort | \
              head -n -7 | \
              xargs -I {} aws s3 rm s3://android-root-platform-backups/{}
            volumeMounts:
            - name: aws-credentials
              mountPath: /root/.aws
          volumes:
          - name: aws-credentials
            secret:
              secretName: aws-credentials
          restartPolicy: OnFailure
```

## 灾难恢复

### 1. 数据恢复脚本

```bash
#!/bin/bash
# scripts/disaster-recovery.sh

set -e

BACKUP_DATE=${1:-$(date +%Y%m%d)}
NAMESPACE="android-root-platform"
POSTGRES_POD=$(kubectl get pods -n $NAMESPACE -l app=postgres -o jsonpath='{.items[0].metadata.name}')

echo "Starting disaster recovery for date: $BACKUP_DATE"

# 1. 停止所有应用服务
echo "Scaling down application services..."
kubectl scale deployment gateway --replicas=0 -n $NAMESPACE
kubectl scale deployment device-manager --replicas=0 -n $NAMESPACE
kubectl scale deployment screen-stream --replicas=0 -n $NAMESPACE
kubectl scale deployment ui-parser --replicas=0 -n $NAMESPACE

# 2. 下载备份文件
echo "Downloading backup from S3..."
aws s3 cp s3://android-root-platform-backups/android_root_platform_backup_${BACKUP_DATE}_*.sql ./backup.sql

# 3. 恢复数据库
echo "Restoring database..."
kubectl exec -i $POSTGRES_POD -n $NAMESPACE -- psql -U postgres -c "DROP DATABASE IF EXISTS android_root_platform;"
kubectl exec -i $POSTGRES_POD -n $NAMESPACE -- psql -U postgres -c "CREATE DATABASE android_root_platform;"
kubectl exec -i $POSTGRES_POD -n $NAMESPACE -- psql -U postgres -d android_root_platform < backup.sql

# 4. 清理Redis缓存
echo "Clearing Redis cache..."
REDIS_POD=$(kubectl get pods -n $NAMESPACE -l app=redis -o jsonpath='{.items[0].metadata.name}')
kubectl exec $REDIS_POD -n $NAMESPACE -- redis-cli FLUSHALL

# 5. 重新启动服务
echo "Scaling up application services..."
kubectl scale deployment gateway --replicas=2 -n $NAMESPACE
kubectl scale deployment android-device-manager --replicas=2 -n $NAMESPACE
kubectl scale deployment scrcpy-video-stream --replicas=2 -n $NAMESPACE
kubectl scale deployment uiautomator2-ui-parser --replicas=2 -n $NAMESPACE

# 6. 健康检查
echo "Waiting for services to be ready..."
kubectl wait --for=condition=available --timeout=300s deployment/gateway -n $NAMESPACE
kubectl wait --for=condition=available --timeout=300s deployment/android-device-manager -n $NAMESPACE
kubectl wait --for=condition=available --timeout=300s deployment/scrcpy-video-stream -n $NAMESPACE
kubectl wait --for=condition=available --timeout=300s deployment/uiautomator2-ui-parser -n $NAMESPACE

echo "Disaster recovery completed successfully!"

# 清理临时文件
rm -f backup.sql
```

这个部署和扩展指南提供了Android Root设备UI分析平台从开发到生产的完整部署方案，通过Root权限深度集成uiautomator2和scrcpy源码，采用统一WebSocket连接架构和按需服务启动机制，大幅减少网络连接数量并提升资源利用效率，包括容器化、Kubernetes编排、监控告警、安全配置和灾难恢复等关键运维能力。