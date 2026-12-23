# TianNiu API 参考

[English](api_reference.md) | [中文](api_reference.zh-CN.md)

## Base URL

所有 API 端点都以 `/api` 为前缀。

## 认证

大多数端点需要通过 JWT token 认证。在 Authorization 头中包含该 token：

```http
Authorization: Bearer <your_jwt_token>
```

## 端点

### 1. 认证

#### 1.1 注册用户

**POST** `/api/user/register`

注册新用户。

**请求体：**
```json
{
    "email": "string (必填)",
    "password": "string (必填)",
    "name": "string (可选)"
}
```

**响应：**
```json
{
    "id": "string",
    "email": "string",
    "name": "string",
    "created_at": "timestamp"
}
```

#### 1.2 登录

**POST** `/api/user/login`

登录并获取 JWT token。

**请求体：**
```json
{
    "email": "string (必填)",
    "password": "string (必填)"
}
```

**响应：**
```json
{
    "access_token": "string",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": {
        "id": "string",
        "email": "string",
        "name": "string"
    }
}
```

### 2. 对话

#### 2.1 创建对话

**POST** `/api/conversation`

创建新对话。

**请求体：**
```json
{
    "title": "string (可选)"
}
```

**响应：**
```json
{
    "id": "string",
    "title": "string",
    "user_id": "string",
    "created_at": "timestamp",
    "updated_at": "timestamp"
}
```

#### 2.2 列出对话

**GET** `/api/conversation`

列出当前认证用户的全部对话。

**查询参数：**
- `limit`：每页结果数（默认：20）
- `offset`：分页偏移量（默认：0）

**响应：**
```json
{
    "conversations": [
        {
            "id": "string",
            "title": "string",
            "created_at": "timestamp",
            "updated_at": "timestamp"
        }
    ],
    "total": 100,
    "limit": 20,
    "offset": 0
}
```

#### 2.3 获取对话

**GET** `/api/conversation/:id`

获取对话的详细信息。

**响应：**
```json
{
    "id": "string",
    "title": "string",
    "user_id": "string",
    "messages": [...],
    "created_at": "timestamp",
    "updated_at": "timestamp"
}
```

#### 2.4 更新对话

**PATCH** `/api/conversation/:id`

更新对话详情（例如重命名）。

**请求体：**
```json
{
    "title": "string"
}
```

**响应：**
```json
{
    "id": "string",
    "title": "string",
    "updated_at": "timestamp"
}
```

#### 2.5 删除对话

**DELETE** `/api/conversation/:id`

删除对话。

**响应：** `204 No Content`

### 3. 消息

#### 3.1 发送消息

**POST** `/api/conversation/:id/message`

向对话发送消息。返回 SSE 流以支持流式响应。

**请求体：**
```json
{
    "content": "string (必填)",
    "role": "user"
}
```

**响应（SSE 流）：**
```
event: message
data: {"id": "string", "content": "partial response..."}

event: done
data: {"id": "string", "content": "complete response", "token_count": 0}
```

#### 3.2 列出消息

**GET** `/api/conversation/:id/message`

列出对话中的消息。

**查询参数：**
- `limit`：每页结果数（默认：50）
- `offset`：分页偏移量（默认：0）

**响应：**
```json
{
    "messages": [
        {
            "id": "string",
            "conversation_id": "string",
            "role": "user|assistant|system",
            "content": "string",
            "token_count": 0,
            "created_at": "timestamp"
        }
    ],
    "total": 100,
    "limit": 50,
    "offset": 0
}
```

#### 3.3 删除消息

**DELETE** `/api/conversation/:id/message/:message_id`

删除特定消息。

**响应：** `204 No Content`

### 4. 技能

#### 4.1 列出技能

**GET** `/api/skills`

列出所有可用技能。

**响应：**
```json
{
    "skills": [
        {
            "id": "string",
            "name": "string",
            "description": "string",
            "version": "string",
            "enabled": true,
            "created_at": "timestamp"
        }
    ]
}
```

#### 4.2 安装技能

**POST** `/api/skills/install`

从 ZIP 归档安装新技能。

**请求：** `multipart/form-data`
- `file`：包含技能的 ZIP 文件

**响应：**
```json
{
    "id": "string",
    "name": "string",
    "version": "string",
    "status": "installed"
}
```

#### 4.3 启用技能

**POST** `/api/skills/:id/enable`

启用技能。

**响应：**
```json
{
    "id": "string",
    "enabled": true
}
```

#### 4.4 禁用技能

**POST** `/api/skills/:id/disable`

禁用技能。

**响应：**
```json
{
    "id": "string",
    "enabled": false
}
```

#### 4.5 卸载技能

**POST** `/api/skills/:id/uninstall`

卸载技能。

**响应：** `204 No Content`

### 5. MCP 服务器

#### 5.1 列出 MCP 服务器

**GET** `/api/mcps`

列出所有已配置的 MCP 服务器。

**响应：**
```json
{
    "servers": [
        {
            "id": "string",
            "name": "string",
            "type": "stdio|http",
            "status": "running|stopped|error",
            "created_at": "timestamp"
        }
    ]
}
```

#### 5.2 安装 MCP 服务器

**POST** `/api/mcps/install`

安装新的 MCP 服务器。

**请求体：**
```json
{
    "name": "string",
    "type": "stdio|http",
    "command": "string (stdio 模式)",
    "args": ["string"],
    "url": "string (http 模式)",
    "headers": {"key": "value"}
}
```

**响应：**
```json
{
    "id": "string",
    "name": "string",
    "status": "installed"
}
```

#### 5.3 启用 MCP 服务器

**POST** `/api/mcps/:id/enable`

启用 MCP 服务器。

**响应：**
```json
{
    "id": "string",
    "status": "running"
}
```

#### 5.4 禁用 MCP 服务器

**POST** `/api/mcps/:id/disable`

禁用 MCP 服务器。

**响应：**
```json
{
    "id": "string",
    "status": "stopped"
}
```

#### 5.5 卸载 MCP 服务器

**POST** `/api/mcps/:id/uninstall`

卸载 MCP 服务器。

**响应：** `204 No Content`

### 6. 健康检查

#### 6.1 健康状态

**GET** `/health`

检查服务健康状态。

**响应：**
```json
{
    "status": "healthy",
    "timestamp": "timestamp",
    "services": {
        "database": "healthy",
        "redis": "healthy",
        "vector_db": "healthy"
    }
}
```

#### 6.2 指标

**GET** `/metrics`

获取 Prometheus 指标。

**响应：** 纯文本指标输出。

## 错误响应

所有错误响应遵循以下格式：

```json
{
    "error": {
        "code": "string",
        "message": "string",
        "details": "string (可选)",
        "timestamp": "timestamp"
    }
}
```

### 错误码

| 错误码 | HTTP 状态 | 描述 |
|------|-------------|-------------|
| `INVALID_REQUEST` | 400 | 请求参数无效 |
| `UNAUTHORIZED` | 401 | 需要认证 |
| `FORBIDDEN` | 403 | 权限不足 |
| `NOT_FOUND` | 404 | 资源不存在 |
| `CONFLICT` | 409 | 资源冲突 |
| `INTERNAL_ERROR` | 500 | 内部服务器错误 |
| `SERVICE_UNAVAILABLE` | 503 | 服务不可用 |

## 限流

所有 API 端点都有限流。每个响应都会返回以下响应头：

- `X-RateLimit-Limit`：每分钟最大请求数
- `X-RateLimit-Remaining`：当前窗口剩余请求数
- `X-RateLimit-Reset`：窗口重置的 Unix 时间戳

## 版本管理

API 通过 URL 路径进行版本管理。当前版本为 v1：

```
/api/v1/conversation
```

## WebSocket API

实时通信请使用 WebSocket 端点：

```
ws://localhost:8006/api/ws
```

### WebSocket 消息类型

| 类型 | 描述 |
|------|-------------|
| `subscribe` | 订阅对话事件 |
| `message` | 收到新消息 |
| `typing` | Agent 正在输入 |
| `error` | 发生错误 |

### WebSocket 使用示例

```javascript
const ws = new WebSocket('ws://localhost:8006/api/ws');

ws.onopen = () => {
    ws.send(JSON.stringify({
        type: 'subscribe',
        conversationId: 'conv-123'
    }));
};

ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    console.log('Received:', message);
};
```