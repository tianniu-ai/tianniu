# TianNiu 后端系统设计 - 安全

[English](security.md) | [中文](security.zh-CN.md)

## 1. 概述

### 1.1 安全原则

- **纵深防御**：多层安全控制
- **最小权限**：操作所需的最小权限
- **零信任**：无论来源如何，验证每个请求
- **默认安全**：默认启用安全机制

### 1.2 安全分层

```
┌──────────────────────────────────────────────────────────────────────────┐
│                        Application Layer                               │
│  [Authentication] [Authorization] [Input Validation] [Encryption]      │
├──────────────────────────────────────────────────────────────────────────┤
│                        Network Layer                                   │
│  [Firewalls] [Network Segmentation] [TLS] [Rate Limiting]             │
├──────────────────────────────────────────────────────────────────────────┤
│                        Data Layer                                      │
│  [Encryption at Rest] [Access Control] [Backup Encryption]            │
├──────────────────────────────────────────────────────────────────────────┤
│                        Infrastructure Layer                            │
│  [Secure Config] [Patch Management] [Audit Logs]                      │
└──────────────────────────────────────────────────────────────────────────┘
```

## 2. 认证

### 2.1 API 密钥认证

```go
func (a *APIKeyAuth) Authenticate(ctx context.Context, token string) (*User, error) {
    user, err := a.store.GetUserByAPIKey(ctx, token)
    if err != nil {
        return nil, errors.New("invalid API key")
    }
    return user, nil
}
```

### 2.2 JWT 认证

```go
type JWTAuthenticator struct {
    secret []byte
}

func (j *JWTAuthenticator) GenerateToken(userID string) (string, error) {
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp":     time.Now().Add(time.Hour * 24).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.secret)
}

func (j *JWTAuthenticator) ValidateToken(tokenString string) (string, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        return j.secret, nil
    })
    if err != nil {
        return "", err
    }
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok || !token.Valid {
        return "", errors.New("invalid token")
    }
    return claims["user_id"].(string), nil
}
```

### 2.3 OAuth 2.0

```go
type OAuthProvider interface {
    GetAuthURL(state string) string
    ExchangeCode(code string) (*Token, error)
    GetUserInfo(token *Token) (*User, error)
}
```

## 3. 授权

### 3.1 基于角色的访问控制（RBAC）

```go
type Role string

const (
    RoleAdmin Role = "admin"
    RoleUser  Role = "user"
    RoleGuest Role = "guest"
)

type Permission struct {
    Resource string
    Action   string
}

var rolePermissions = map[Role][]Permission{
    RoleAdmin: {
        {"conversations", "create"},
        {"conversations", "read"},
        {"conversations", "update"},
        {"conversations", "delete"},
        {"skills", "manage"},
        {"users", "manage"},
    },
    RoleUser: {
        {"conversations", "create"},
        {"conversations", "read"},
        {"conversations", "update"},
        {"conversations", "delete"},
        {"skills", "use"},
    },
    RoleGuest: {
        {"conversations", "read"},
    },
}

func (r Role) HasPermission(resource, action string) bool {
    permissions := rolePermissions[r]
    for _, p := range permissions {
        if p.Resource == resource && p.Action == action {
            return true
        }
    }
    return false
}
```

### 3.2 资源级授权

```go
func (s *ConversationService) GetConversation(ctx context.Context, userID, conversationID string) (*Conversation, error) {
    conv, err := s.store.GetConversation(ctx, conversationID)
    if err != nil {
        return nil, err
    }
    
    // 检查所有权
    if conv.UserID != userID {
        return nil, errors.New("forbidden: not owner")
    }
    
    return conv, nil
}
```

## 4. 输入校验

### 4.1 请求校验

```go
type CreateConversationRequest struct {
    Title    string `json:"title"`
    UserID   string `json:"user_id" validate:"required,uuid"`
}

func (h *ConversationHandler) CreateConversation(w http.ResponseWriter, r *http.Request) {
    var req CreateConversationRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request", http.StatusBadRequest)
        return
    }
    
    if err := validator.New().Struct(req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // 继续创建
}
```

### 4.2 净化

```go
func sanitizePath(path string) (string, error) {
    // 移除空字节
    path = strings.ReplaceAll(path, "\x00", "")
    
    // 规范化路径
    path = filepath.Clean(path)
    
    // 检查路径遍历
    if strings.Contains(path, "..") {
        return "", errors.New("invalid path")
    }
    
    return path, nil
}
```

## 5. 数据保护

### 5.1 静态加密

- **数据库**：PostgreSQL 透明数据加密（TDE）
- **密钥**：Kubernetes Secrets 静态加密
- **文件**：存储前加密敏感文件

### 5.2 传输加密

```go
// TLS 配置
tlsConfig := &tls.Config{
    MinVersion:               tls.VersionTLS12,
    CurvePreferences:         []tls.CurveID{tls.CurveP521, tls.CurveP384, tls.CurveP256},
    PreferServerCipherSuites: true,
    CipherSuites: []uint16{
        tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
        tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
        tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
        tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
    },
}
```

### 5.3 敏感数据处理

```go
func maskEmail(email string) string {
    atIndex := strings.Index(email, "@")
    if atIndex == -1 {
        return email
    }
    prefix := email[:atIndex]
    domain := email[atIndex:]
    if len(prefix) <= 2 {
        return prefix + "***" + domain
    }
    return prefix[:2] + "***" + domain
}
```

## 6. 安全配置

### 6.1 环境变量

```go
func loadConfig() (*Config, error) {
    config := &Config{
        DatabaseURL:     getEnv("DATABASE_URL", ""),
        RedisURL:        getEnv("REDIS_URL", ""),
        FrontModelAPIKey: getEnv("FRONT_MODEL_API_KEY", ""),
    }
    
    // 校验必需变量
    if config.DatabaseURL == "" {
        return nil, errors.New("DATABASE_URL is required")
    }
    
    return config, nil
}

func getEnv(key, defaultValue string) string {
    value := os.Getenv(key)
    if value == "" {
        return defaultValue
    }
    return value
}
```

### 6.2 密钥管理

- **Kubernetes Secrets**：存储敏感配置
- **Vault 集成**：企业级密钥管理
- **切勿提交密钥**：对配置文件使用 .gitignore

## 7. 限流

### 7.1 限流器实现

```go
type RateLimiter struct {
    store  *RedisCache
    prefix string
}

func (r *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
    redisKey := fmt.Sprintf("%s:%s", r.prefix, key)
    
    count, err := r.store.Incr(ctx, redisKey)
    if err != nil {
        return false, err
    }
    
    if count == 1 {
        r.store.Expire(ctx, redisKey, window)
    }
    
    return count <= int64(limit), nil
}
```

### 7.2 限流配置

```yaml
rate_limiting:
  enabled: true
  limits:
    requests_per_minute: 100
    requests_per_hour: 1000
    messages_per_conversation: 1000
```

## 8. 安全响应头

### 8.1 HTTP 安全响应头

```go
func securityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        w.Header().Set("Content-Security-Policy", "default-src 'self'")
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        next.ServeHTTP(w, r)
    })
}
```

## 9. 审计日志

### 9.1 审计日志结构

```go
type AuditLog struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    Action    string    `json:"action"`
    Resource  string    `json:"resource"`
    ResourceID string    `json:"resource_id"`
    Timestamp time.Time `json:"timestamp"`
    IPAddress string    `json:"ip_address"`
    UserAgent string    `json:"user_agent"`
    Success   bool      `json:"success"`
    Error     string    `json:"error,omitempty"`
}

func (s *AuditService) Log(ctx context.Context, logEntry AuditLog) error {
    return s.store.CreateAuditLog(ctx, logEntry)
}
```

### 9.2 需要记录的敏感操作

| 操作 | 资源 |
|--------|----------|
| `create` | conversation |
| `delete` | conversation |
| `login` | user |
| `logout` | user |
| `install` | skill |
| `uninstall` | skill |
| `start` | mcp_plugin |
| `stop` | mcp_plugin |

## 10. 漏洞管理

### 10.1 依赖扫描

```yaml
# .github/workflows/vulnerability-scan.yml
name: Vulnerability Scan
on: [push]
jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - name: Run trivy scan
      uses: aquasecurity/trivy-action@master
      with:
        scan-type: 'fs'
        scan-ref: '.'
        format: 'table'
        exit-code: '1'
        severity: 'CRITICAL,HIGH'
```

### 10.2 安全测试

- **渗透测试**：定期安全评估
- **静态代码分析**：带安全规则的 golangci-lint
- **动态测试**：用于 API 安全的 OWASP ZAP

## 11. 事件响应

### 11.1 事件响应计划

1. **检测**：监控日志和告警以发现可疑活动
2. **遏制**：隔离受影响的系统
3. **根除**：移除恶意代码/数据
4. **恢复**：将系统恢复到正常运行
5. **经验总结**：记录并改进

### 11.2 告警

```yaml
alerting:
  enabled: true
  thresholds:
    error_rate: 0.1
    request_timeout: 5s
    unauthorized_attempts: 10
  channels:
    - slack
    - email
```

## 12. 合规

### 12.1 数据隐私

- **GDPR**：欧盟数据保护合规
- **CCPA**：加州消费者隐私合规
- **数据保留**：定义用户数据的保留策略

### 12.2 合规清单

- [ ] 静态和传输中的数据加密
- [ ] 访问控制和审计日志
- [ ] 定期安全评估
- [ ] 事件响应计划
- [ ] 数据泄露通知流程
- [ ] 隐私政策和服务条款