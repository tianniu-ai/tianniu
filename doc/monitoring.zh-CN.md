# TianNiu 后端系统设计 - 监控与可观测性

[English](monitoring.md) | [中文](monitoring.zh-CN.md)

## 1. 概述

### 1.1 监控策略

- **指标**：跟踪系统性能和用量
- **日志**：用于调试和审计的结构化日志
- **追踪**：用于延迟分析的分布式追踪
- **告警**：异常情况实时通知

### 1.2 监控架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                          TianNiu Backend                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                     │
│  │   Metrics   │  │    Logs     │  │   Traces    │                     │
│  │  (Prometheus)│  │  (Fluentd) │  │  (Jaeger)  │                     │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘                     │
└─────────┼────────────────┼────────────────┼───────────────────────────┘
          │                │                │
          ▼                ▼                ▼
   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐
   │ Prometheus  │  │ Elasticsearch│  │   Jaeger    │
   │   Server    │  │     (ELK)    │  │   Server    │
   └──────┬──────┘  └──────┬──────┘  └──────┬──────┘
          │                │                │
          ▼                ▼                ▼
   ┌─────────────┐  ┌─────────────┐  ┌─────────────┐
   │  Grafana    │  │   Kibana    │  │   Jaeger UI │
   │  Dashboard  │  │  Dashboard  │  │  UI        │
   └─────────────┘  └─────────────┘  └─────────────┘
```

## 2. 指标

### 2.1 Prometheus 指标

```go
type Metrics struct {
    // HTTP 请求指标
    HTTPRequestsTotal   *prometheus.CounterVec
    HTTPRequestDuration *prometheus.HistogramVec
    HTTPErrorsTotal     *prometheus.CounterVec
    
    // 数据库指标
    DBQueriesTotal    *prometheus.CounterVec
    DBQueryDuration   *prometheus.HistogramVec
    
    // 模型指标
    ModelInferenceTotal    *prometheus.CounterVec
    ModelInferenceDuration *prometheus.HistogramVec
    ModelTokensTotal       *prometheus.CounterVec
    
    // 内存指标
    MemorySaveTotal    *prometheus.CounterVec
    MemorySearchTotal  *prometheus.CounterVec
    
    // 技能指标
    SkillExecutionTotal    *prometheus.CounterVec
    SkillExecutionDuration *prometheus.HistogramVec
}

func NewMetrics() *Metrics {
    return &Metrics{
        HTTPRequestsTotal: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "tianniu_http_requests_total",
                Help: "Total number of HTTP requests",
            },
            []string{"method", "path", "status"},
        ),
        HTTPRequestDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "tianniu_http_request_duration_seconds",
                Help:    "HTTP request duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "path"},
        ),
    }
}
```

### 2.2 自定义指标

```go
func (m *Metrics) RecordHTTPRequest(method, path, status string, duration time.Duration) {
    m.HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
    m.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

func (m *Metrics) RecordModelInference(model string, tokens int, duration time.Duration) {
    m.ModelInferenceTotal.WithLabelValues(model).Inc()
    m.ModelInferenceDuration.WithLabelValues(model).Observe(duration.Seconds())
    m.ModelTokensTotal.WithLabelValues(model).Add(float64(tokens))
}
```

## 3. 日志

### 3.1 结构化日志

```go
type LogFields map[string]interface{}

func (l *Logger) WithFields(fields LogFields) *Logger {
    return &Logger{fields: fields}
}

func (l *Logger) Info(msg string) {
    log.Info().
        Fields(map[string]interface{}(l.fields)).
        Msg(msg)
}

func (l *Logger) Error(err error, msg string) {
    log.Error().
        Err(err).
        Fields(map[string]interface{}(l.fields)).
        Msg(msg)
}
```

### 3.2 日志级别

| 级别 | 描述 |
|-------|-------------|
| `DEBUG` | 详细调试信息 |
| `INFO` | 一般信息消息 |
| `WARN` | 警告消息 |
| `ERROR` | 错误消息 |
| `FATAL` | 致命错误，应用退出 |

### 3.3 日志格式

```json
{
    "timestamp": "2024-01-01T12:00:00Z",
    "level": "info",
    "message": "Request processed",
    "request_id": "abc123",
    "user_id": "user456",
    "method": "POST",
    "path": "/api/v1/chat",
    "status": 200,
    "duration_ms": 150
}
```

## 4. 追踪

### 4.1 分布式追踪

```go
type Tracer struct {
    tracer trace.Tracer
}

func (t *Tracer) StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
    return t.tracer.Start(ctx, name)
}

func (t *Tracer) AddEvent(ctx context.Context, name string, attributes map[string]interface{}) {
    span := trace.SpanFromContext(ctx)
    span.AddEvent(name, trace.WithAttributes(attributesToAttributes(attributes)...))
}
```

### 4.2 追踪 span

```go
func (h *ChatHandler) HandleChat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // 开始 chat span
    ctx, span := h.tracer.StartSpan(ctx, "chat.handle")
    defer span.End()
    
    // 开始 LLM 调用 span
    ctx, llmSpan := h.tracer.StartSpan(ctx, "llm.generate")
    response, err := h.llmClient.Generate(ctx, req.Messages)
    llmSpan.End()
    
    if err != nil {
        h.tracer.AddEvent(ctx, "error", map[string]interface{}{
            "error": err.Error(),
        })
        return nil, err
    }
    
    return response, nil
}
```

## 5. 告警

### 5.1 告警规则

```yaml
# prometheus_rules.yml
groups:
  - name: tianniu
    rules:
      - alert: HighErrorRate
        expr: rate(tianniu_http_errors_total[5m]) / rate(tianniu_http_requests_total[5m]) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          
      - alert: SlowResponses
        expr: histogram_quantile(0.95, rate(tianniu_http_request_duration_seconds_bucket[5m])) > 5
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Slow responses detected"
```

### 5.2 告警级别

| 级别 | 描述 | 响应时间 |
|---------|-------------|----------------|
| `critical` | 严重问题，系统宕机 | 立即 |
| `error` | 主要功能受损 | 15 分钟 |
| `warning` | 轻微问题，降级 | 1 小时 |
| `info` | 信息性，无需行动 | 不需要 |

## 6. 健康检查

### 6.1 健康检查端点

```go
func (s *Server) healthCheck(c *gin.Context) {
    c.JSON(200, gin.H{
        "status": "healthy",
        "timestamp": time.Now(),
    })
}

func (s *Server) readinessCheck(c *gin.Context) {
    // 检查数据库
    if err := s.db.Ping(); err != nil {
        c.JSON(503, gin.H{
            "status": "not_ready",
            "error": "database unavailable",
        })
        return
    }
    
    // 检查 Redis
    if err := s.cache.Ping(); err != nil {
        c.JSON(503, gin.H{
            "status": "not_ready",
            "error": "cache unavailable",
        })
        return
    }
    
    c.JSON(200, gin.H{
        "status": "ready",
    })
}
```

### 6.2 健康检查配置

```yaml
health_check:
  enabled: true
  interval: 30s
  timeout: 5s
  endpoints:
    - /health
    - /ready
```

## 7. 性能监控

### 7.1 性能指标

| 指标 | 描述 | 阈值 |
|--------|-------------|-----------|
| **响应时间** | API 响应时间 | < 500ms |
| **吞吐量** | 每秒请求数 | > 100 |
| **错误率** | 错误请求百分比 | < 1% |
| **资源使用率** | CPU/内存使用率 | < 70% |

### 7.2 资源监控

```go
type ResourceMetrics struct {
    CPUUsage    float64
    MemoryUsage uint64
    Goroutines  int
    Connections int
}

func (s *Server) GetResourceMetrics() *ResourceMetrics {
    var memStats runtime.MemStats
    runtime.ReadMemStats(&memStats)
    
    return &ResourceMetrics{
        MemoryUsage: memStats.Alloc,
        Goroutines:  runtime.NumGoroutine(),
    }
}
```

## 8. 可视化

### 8.1 Grafana 仪表盘

- **概览仪表盘**：系统健康概览
- **性能仪表盘**：响应时间、吞吐量、错误率
- **资源仪表盘**：CPU、内存、磁盘
- **模型仪表盘**：模型性能、token 使用量
- **记忆仪表盘**：记忆保存/搜索性能

### 8.2 仪表盘配置

```json
{
    "dashboard": {
        "title": "TianNiu Overview",
        "panels": [
            {
                "title": "HTTP Request Rate",
                "targets": [
                    {
                        "expr": "rate(tianniu_http_requests_total[5m])"
                    }
                ]
            },
            {
                "title": "Error Rate",
                "targets": [
                    {
                        "expr": "rate(tianniu_http_errors_total[5m])"
                    }
                ]
            }
        ]
    }
}
```

## 9. 监控配置

### 9.1 监控配置

```yaml
monitoring:
  metrics:
    enabled: true
    prometheus_endpoint: ":9090"
  logging:
    level: "info"
    format: "json"
    output: "stdout"
  tracing:
    enabled: true
    jaeger_endpoint: "localhost:14268"
  alerting:
    enabled: true
    alertmanager_endpoint: "localhost:9093"
```

### 9.2 环境变量

| 变量 | 描述 |
|----------|-------------|
| `MONITORING_METRICS_ENABLED` | 启用指标采集 |
| `MONITORING_LOGGING_LEVEL` | 日志级别 |
| `MONITORING_TRACING_ENABLED` | 启用追踪 |
| `MONITORING_ALERTING_ENABLED` | 启用告警 |