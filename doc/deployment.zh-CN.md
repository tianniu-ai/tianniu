# TianNiu 后端系统设计 - 部署

[English](deployment.md) | [中文](deployment.zh-CN.md)

## 1. 概述

### 1.1 部署架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           Kubernetes 集群                                │
├──────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌──────────────────┐    ┌──────────────────┐    ┌──────────────────┐  │
│  │   API 网关       │    │   应用           │    │   数据库         │  │
│  │   (Ingress/Nginx)│    │    (Pods)        │    │   (StatefulSet)  │  │
│  └──────────────────┘    └──────────────────┘    └──────────────────┘  │
│         │                         │                         │          │
│         ▼                         ▼                         ▼          │
│  ┌──────────────────┐    ┌──────────────────┐    ┌──────────────────┐  │
│  │   负载均衡       │    │   服务网格       │    │   持久化         │  │
│  │                  │    │   (Istio)        │    │   卷             │  │
│  └──────────────────┘    └──────────────────┘    └──────────────────┘  │
│                                                                         │
└──────────────────────────────────────────────────────────────────────────┘
```

### 1.2 部署环境

| 环境 | 用途 | 配置 |
|-------------|---------|---------------|
| **开发** | 本地开发 | 本地数据库，启用调试 |
| **预发布** | 上线前测试 | 预发布数据库，类似生产 |
| **生产** | 线上环境 | 生产数据库，高可用 |

## 2. 容器化

### 2.1 Dockerfile

```dockerfile
# 构建阶段
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o tianniu ./tianniu/main.go

# 运行阶段
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/tianniu .
COPY --from=builder /app/config ./config

EXPOSE 8006

CMD ["./tianniu"]
```

### 2.2 Docker Compose

```yaml
version: '3.8'

services:
  tianniu:
    build: .
    ports:
      - "8006:8006"
    environment:
      - DATABASE_URL=postgres://admin:password@postgres:5432/tianniu
      - REDIS_URL=redis://redis:6379/0
      - FRONT_MODEL_API_KEY=${FRONT_MODEL_API_KEY}
    depends_on:
      - postgres
      - redis
      - vector-db
    volumes:
      - ./skills:/app/skills
      - ./mcp_plugins:/app/mcp_plugins

  postgres:
    image: postgres:16
    environment:
      - POSTGRES_USER=admin
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=tianniu
    volumes:
      - postgres-data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  redis:
    image: redis:7
    volumes:
      - redis-data:/data
    ports:
      - "6379:6379"

  vector-db:
    image: pgvector/pgvector:pg16
    environment:
      - POSTGRES_USER=admin
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=memory_db
    volumes:
      - vector-data:/var/lib/postgresql/data
    ports:
      - "5433:5432"

volumes:
  postgres-data:
  redis-data:
  vector-data:
```

## 3. Kubernetes 部署

### 3.1 Deployment 配置

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tianniu
  labels:
    app: tianniu
spec:
  replicas: 3
  selector:
    matchLabels:
      app: tianniu
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    metadata:
      labels:
        app: tianniu
    spec:
      containers:
      - name: tianniu
        image: tianniu:latest
        ports:
        - containerPort: 8006
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: database-url
        - name: REDIS_URL
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: redis-url
        - name: FRONT_MODEL_API_KEY
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: front-model-api-key
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8006
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8006
          initialDelaySeconds: 10
          periodSeconds: 5
```

### 3.2 Service 配置

```yaml
apiVersion: v1
kind: Service
metadata:
  name: tianniu-service
spec:
  selector:
    app: tianniu
  ports:
  - port: 80
    targetPort: 8006
  type: ClusterIP
```

### 3.3 Ingress 配置

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: tianniu-ingress
  annotations:
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - api.tianniu.example.com
    secretName: tianniu-tls
  rules:
  - host: api.tianniu.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: tianniu-service
            port:
              number: 80
```

### 3.4 PostgreSQL StatefulSet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres
spec:
  serviceName: postgres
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
        image: postgres:16
        ports:
        - containerPort: 5432
        env:
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: postgres-user
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: postgres-password
        - name: POSTGRES_DB
          value: tianniu
        volumeMounts:
        - name: postgres-data
          mountPath: /var/lib/postgresql/data
  volumeClaimTemplates:
  - metadata:
      name: postgres-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 10Gi
```

### 3.5 Redis 部署

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  labels:
    app: redis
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
        image: redis:7
        ports:
        - containerPort: 6379
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
        volumeMounts:
        - name: redis-data
          mountPath: /data
      volumes:
      - name: redis-data
        persistentVolumeClaim:
          claimName: redis-pvc
```

## 4. 密钥管理

### 4.1 Kubernetes Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: tianniu-secrets
type: Opaque
data:
  database-url: cG9zdGdyZXM6Ly9hZG1pbi5wb3N0Z3Jlczo1NDMyL3RpYW5uaXU=
  redis-url: cmVkaXM6Ly9yZWRpczo2Mzc5LzA=
  front-model-api-key: dGVzdC1hcGkta2V5
  postgres-user: YWRtaW4=
  postgres-password: cGFzc3dvcmQ=
```

### 4.2 环境变量

| 变量 | 描述 | 是否必填 |
|----------|-------------|----------|
| `DATABASE_URL` | PostgreSQL 连接字符串 | 是 |
| `REDIS_URL` | Redis 连接字符串 | 是 |
| `FRONT_MODEL_API_KEY` | 前端 LLM API key | 是 |
| `BACK_MODEL_API_KEY` | 后端 LLM API key | 否 |
| `SKILLS_DIR` | 技能目录 | 否 |
| `MCP_PLUGINS_DIR` | MCP 插件目录 | 否 |

## 5. CI/CD 流水线

### 5.1 流水线阶段

```
代码提交
    │
    ▼
代码检查 → 测试 → 构建 → 发布 → 部署
    │         │         │         │
    ▼         ▼         ▼         ▼
golangci-lint  go test  docker build  k8s apply
```

### 5.2 GitHub Actions 工作流

```yaml
name: CI/CD

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - name: Run linter
      run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest && golangci-lint run

  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env:
          POSTGRES_USER: admin
          POSTGRES_PASSWORD: password
          POSTGRES_DB: test_db
        ports:
          - 5432:5432
      redis:
        image: redis:7
        ports:
          - 6379:6379
    steps:
    - uses: actions/checkout@v4
    - name: Run tests
      run: go test ./...

  build:
    needs: [lint, test]
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - name: Build Docker image
      run: docker build -t tianniu:${{ github.sha }} .
    - name: Push to registry
      run: docker push tianniu:${{ github.sha }}

  deploy:
    needs: build
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - name: Deploy to Kubernetes
      run: kubectl apply -f k8s/deployment.yaml
```

## 6. 监控集成

### 6.1 Prometheus Service Monitor

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: tianniu-monitor
  labels:
    release: prometheus
spec:
  selector:
    matchLabels:
      app: tianniu
  endpoints:
  - port: 8006
    path: /metrics
    interval: 30s
```

### 6.2 Grafana 仪表盘

```json
{
  "title": "TianNiu Dashboard",
  "panels": [
    {
      "type": "graph",
      "title": "HTTP Requests",
      "targets": ["rate(http_request_count[5m])"]
    },
    {
      "type": "graph",
      "title": "Request Duration",
      "targets": ["histogram_quantile(0.95, sum(rate(http_request_duration_bucket[5m])) by (le))"]
    },
    {
      "type": "singlestat",
      "title": "Active Agents",
      "targets": ["agent_count"]
    },
    {
      "type": "graph",
      "title": "LLM Calls",
      "targets": ["rate(llm_call_count[5m])"]
    }
  ]
}
```

## 7. 扩缩容策略

### 7.1 Pod 水平自动扩缩容

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: tianniu-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: tianniu
  minReplicas: 3
  maxReplicas: 10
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

### 7.2 数据库扩缩容

- **读副本**：为高读流量添加 PostgreSQL 读副本
- **连接池**：使用 PgBouncer 进行连接池管理
- **分片**：对于超大数据集考虑分片

## 8. 备份与恢复

### 8.1 自动备份

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: postgres-backup
spec:
  schedule: "0 2 * * *"
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: postgres:16
            command: ["/bin/sh", "-c", "pg_dump -h postgres -U admin tianniu > /backup/backup_$(date +%Y%m%d_%H%M%S).sql"]
            volumeMounts:
            - name: backup-volume
              mountPath: /backup
          volumes:
          - name: backup-volume
            persistentVolumeClaim:
              claimName: backup-pvc
          restartPolicy: OnFailure
```

### 8.2 恢复流程

```bash
# 复制备份到 pod
kubectl cp backup_20240101.sql postgres-0:/tmp/

# 恢复
kubectl exec -it postgres-0 -- psql -U admin -d tianniu -f /tmp/backup_20240101.sql
```

## 9. 环境配置

### 9.1 开发环境配置

```yaml
server:
  address: ":8006"
  debug: true

database:
  host: localhost
  port: 5432

llm_providers:
  front_model:
    api_key: ${FRONT_MODEL_API_KEY}
```

### 9.2 生产环境配置

```yaml
server:
  address: ":8006"
  debug: false
  timeout: 30s

database:
  host: postgres-service
  port: 5432
  pool_size: 20

llm_providers:
  front_model:
    api_key: ${FRONT_MODEL_API_KEY}
```

## 10. 安全

### 10.1 网络策略

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: tianniu-network-policy
spec:
  podSelector:
    matchLabels:
      app: tianniu
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - ipBlock:
        cidr: 10.0.0.0/8
    ports:
    - protocol: TCP
      port: 8006
  egress:
  - to:
    - podSelector:
        matchLabels:
          app: postgres
    ports:
    - protocol: TCP
      port: 5432
  - to:
    - podSelector:
        matchLabels:
          app: redis
    ports:
    - protocol: TCP
      port: 6379
```

### 10.2 TLS 配置

- 使用 Let's Encrypt 获取 SSL 证书
- 在 ingress 层配置 TLS 终止
- 启用 HTTP/2 以获得更好的性能