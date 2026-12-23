# TianNiu 后端系统设计 - API 设计

[English](api_design.md) | [中文](api_design.zh-CN.md)

## 1. 概述

### 1.1 API 结构

| API 分组 | 基础路径 | 描述 |
|-----------|-----------|-------------|
| **对话 API** | `/api/conversations` | 对话管理 |
| **消息 API** | `/api/conversations/{id}/messages` | 消息操作 |
| **技能 API** | `/api/skills` | 技能管理 |
| **MCP API** | `/api/mcp` | MCP 插件管理 |
| **用户 API** | `/api/users` | 用户管理 |
| **健康检查 API** | `/health` | 健康检查 |

### 1.2 API 设计原则

- **RESTful**：遵循 REST 设计原则
- **版本控制**：通过 URL 进行 API 版本控制
- **错误处理**：一致的错误响应格式
- **认证**：API 密钥或 JWT 认证
- **限流**：防止滥用
- **幂等性**：在可能的情况下使请求幂等

### 1.3 关键设计决策

| 决策 | 理由 |
|----------|-----------|
| **使用 SSE 流式传输** | 实时消息传递，无 WebSocket 开销 |
| **JWT 认证** | 无状态认证，利于扩展 |
| **JSON 请求/响应** | 标准格式，便于集成 |
| **一致的错误格式** | 简化客户端错误处理 |

## 2. 认证设计

### 2.1 认证流程

```
Client → Login → JWT Token → API Requests → Validate Token → Response
```

### 2.2 安全考虑

- **令牌过期**：短期访问令牌（1 小时）
- **令牌刷新**：用于长会话的刷新令牌机制
- **安全存储**：仅 HTTPS，刷新令牌使用 HttpOnly Cookie
- **限流**：防止对登录端点的暴力破解攻击

## 3. API 架构

### 3.1 分层架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           API Gateway                                   │
│  [Authentication] [Rate Limiting] [Request Validation] [Logging]       │
├──────────────────────────────────────────────────────────────────────────┤
│                           API Handlers                                  │
│  [ConversationHandler] [SkillHandler] [MCPHandler] [UserHandler]       │
├──────────────────────────────────────────────────────────────────────────┤
│                           Services                                      │
│  [ConversationService] [SkillService] [MCPManager] [UserService]       │
├──────────────────────────────────────────────────────────────────────────┤
│                           Repositories                                  │
│  [ConversationRepo] [SkillRepo] [MCPRepo] [UserRepo]                   │
├──────────────────────────────────────────────────────────────────────────┤
│                           Databases                                     │
│  [PostgreSQL] [Redis] [VectorDB]                                        │
└──────────────────────────────────────────────────────────────────────────┘
```

### 3.2 请求处理流程

```
HTTP Request
    │
    ├─→ Authentication Middleware
    │       └─→ Validate JWT token
    │
    ├─→ Rate Limiting Middleware
    │       └─→ Check request count
    │
    ├─→ Request Validation
    │       └─→ Validate request body/schema
    │
    ├─→ Handler
    │       └─→ Business logic
    │
    ├─→ Service
    │       └─→ Domain logic
    │
    ├─→ Repository
    │       └─→ Data access
    │
    └─→ Response
            └─→ Serialize and return
```

## 4. 错误处理设计

### 4.1 错误响应格式

```json
{
    "error": {
        "code": "string",
        "message": "string",
        "details": "string (optional)",
        "timestamp": "timestamp"
    }
}
```

### 4.2 错误码分类

| 分类 | 错误码 | HTTP 状态码 |
|----------|-------|-------------|
| **客户端错误** | INVALID_REQUEST、UNAUTHORIZED、FORBIDDEN、NOT_FOUND、CONFLICT | 4xx |
| **服务端错误** | INTERNAL_ERROR、SERVICE_UNAVAILABLE | 5xx |

### 4.3 错误处理策略

1. **校验错误**：返回 400 及详细的字段错误
2. **认证错误**：返回 401 并附带质询信息
3. **授权错误**：返回 403，不泄露细节
4. **资源未找到**：返回 404 及资源标识符
5. **服务端错误**：返回 500，不返回堆栈信息，在内部记录日志

## 5. 限流设计

### 5.1 限流配置

| 端点 | 限制 | 时间窗口 |
|----------|-------|--------|
| `/api/user/login` | 10 次请求 | 1 分钟 |
| `/api/conversation` | 100 次请求 | 1 分钟 |
| `/api/conversation/:id/message` | 50 条消息 | 1 分钟 |
| `/api/skills/install` | 5 次请求 | 1 小时 |

### 5.2 限流响应头

```http
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1699999999
Retry-After: 60
```

## 6. 版本控制策略

### 6.1 基于 URL 的版本控制

```
/api/v1/conversations
/api/v2/conversations
```

### 6.2 废弃策略

- **阶段 1**：使用 `X-API-Deprecated` 响应头标记废弃端点
- **阶段 2**：添加带有移除日期的 `X-API-Deprecation-Date` 响应头
- **阶段 3**：宽限期过后移除废弃端点

## 7. 安全设计

### 7.1 HTTP 安全响应头

| 响应头 | 值 | 用途 |
|--------|-------|---------|
| `X-Content-Type-Options` | nosniff | 防止 MIME 嗅探 |
| `X-Frame-Options` | DENY | 防止点击劫持 |
| `X-XSS-Protection` | 1; mode=block | 启用 XSS 防护 |
| `Strict-Transport-Security` | max-age=31536000 | 强制 HTTPS |
| `Content-Security-Policy` | default-src 'self' | 缓解 XSS |

### 7.2 输入净化

- **参数校验**：根据模式校验所有输入
- **路径净化**：防止路径遍历攻击
- **SQL 注入**：使用预处理语句
- **XSS 防护**：转义用户生成的内容

## 8. API 参考

详细的端点文档请参阅 [API 参考](api_reference.md)。

## 9. 未来增强

- **GraphQL API**：作为 REST 的替代方案，支持灵活查询
- **gRPC API**：高性能内部通信
- **Webhook 支持**：事件驱动集成
- **实时更新**：用于推送通知的 WebSocket