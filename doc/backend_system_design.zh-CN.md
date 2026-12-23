# TianNiu 后端系统设计文档

[English](backend_system_design.md) | [中文](backend_system_design.zh-CN.md)

## 1. 系统概述

### 1.1 目的

TianNiu 是一个 AI 驱动的编程助手后端系统，提供智能对话能力，具备记忆管理、技能执行和工具集成功能。

### 1.2 核心特性

| 特性 | 描述 |
|---------|-------------|
| **多级记忆** | 工作记忆、短期记忆和长期记忆管理 |
| **技能系统** | 基于插件的技能执行框架 |
| **工具集成** | Bash、文件操作和外部 API 工具 |
| **MCP 集成** | 通过模型上下文协议扩展能力 |
| **LLM 编排** | 前后端模型架构下的多模型支持 |
| **对话管理** | 基于会话的对话处理 |

### 1.3 设计原则

- **模块化**：组件之间清晰的关注点分离
- **可扩展性**：支持水平扩展的无状态设计
- **可扩展性**：技能和工具的插件化架构
- **可靠性**：优雅的错误处理和兜底机制

## 2. 架构设计

### 2.1 高层架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           客户端层                                      │
│  [Web UI] [CLI] [API 客户端]                                            │
└──────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                           API 网关                                      │
│  [REST API] [WebSocket] [认证] [限流]                                  │
└──────────────────────────────────────────────────────────────────────────┘
                                    │
          ┌─────────────────────────┼─────────────────────────┐
          ▼                         ▼                         ▼
┌───────────────────┐    ┌───────────────────┐    ┌───────────────────┐
│   对话            │    │      技能         │    │       MCP         │
│      API          │    │      API          │    │      API          │
└───────────────────┘    └───────────────────┘    └───────────────────┘
          │                         │                         │
          ▼                         ▼                         ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                          核心服务                                       │
│  ┌──────────┐  ┌─────────────┐  ┌─────────────┐  ┌──────────────┐     │
│  │  Agent   │  │   记忆      │  │   技能      │  │    LLM       │     │
│  │ 管理器   │  │  管理器     │  │  管理器     │  │   客户端     │     │
│  └──────────┘  └─────────────┘  └─────────────┘  └──────────────┘     │
└──────────────────────────────────────────────────────────────────────────┘
                                    │
          ┌─────────────────────────┼─────────────────────────┐
          ▼                         ▼                         ▼
┌───────────────────┐    ┌───────────────────┐    ┌───────────────────┐
│   PostgreSQL      │    │      Redis        │    │    向量数据库     │
│  (对话历史)       │    │   (缓存/队列)     │    │   (长期记忆)      │
└───────────────────┘    └───────────────────┘    └───────────────────┘
```

### 2.2 模块结构

```
pkg/
├── agent/                    # 核心 Agent 逻辑
│   ├── agent.go              # Agent 实现
│   ├── manager.go            # Agent 生命周期管理
│   ├── context/              # 对话上下文管理
│   │   └── engine.go         # 上下文引擎
│   ├── memory/               # 记忆系统
│   │   ├── memory.go         # 统一记忆接口
│   │   ├── working.go        # 工作记忆
│   │   ├── shortterm.go      # 短期记忆
│   │   ├── longterm.go       # 长期记忆
│   │   └── update.go         # 记忆更新器
│   ├── llm/                  # LLM 客户端
│   ├── skill/                # 技能系统
│   ├── tool/                 # 工具实现
│   └── mcp/                  # MCP 集成
├── repository/               # 数据访问层
├── server/                   # API 服务器
├── shared/                   # 共享工具
├── rag/                      # RAG 组件
│   ├── vector_store.go       # 向量数据库
│   ├── embedding.go          # 嵌入服务
│   └── rerank.go             # 重排序服务
└── config/                   # 配置管理
```

## 3. 核心组件

### 3.1 Agent 模块

#### 3.1.1 Agent 管理器

**职责**：
- Agent 生命周期管理（创建、获取、销毁）
- 对话会话管理
- 策略执行

**关键方法**：
```go
type Manager struct {
    agents map[string]*Agent  // key: conversationId
    memory memory.Memory
}

func (m *Manager) GetAgent(userId, conversationId string) *Agent
func (m *Manager) RemoveAgent(conversationId string)
```

#### 3.1.2 上下文引擎

**职责**：
- 消息管理和 token 计数
- 策略应用（截断等）
- 系统提示词构建

**关键方法**：
```go
type Engine struct {
    messages        []messageWrap
    memory          memory.Memory
    turnCount       int
}

func (e *Engine) CommitTurn(ctx context.Context, draft TurnDraft, usage Usage) error
func (e *Engine) BuildSystemPrompt() string
func (e *Engine) ProcessMessages(ctx context.Context, messages []shared.OpenAIMessage) error
```

### 3.2 记忆系统

详细设计参见 [记忆系统设计文档](memory_system_design.md)。

### 3.3 技能系统

**位置**：`pkg/agent/skill/`

**结构**：
```go
type Manager struct {
    store     SkillStore
    skillsDir string
    skills    map[string]*Skill
}

type Skill struct {
    ID          string
    Name        string
    Description string
    Tool        tool.Tool
}
```

**关键特性**：
- 技能发现与加载
- 动态工具注册
- 技能安装/卸载

### 3.4 工具系统

**位置**：`pkg/agent/tool/`

**支持的工具**：
| 工具 | 描述 |
|------|-------------|
| **BashTool** | 执行 shell 命令 |
| **FileTool** | 文件读写操作 |
| **MCPTool** | MCP 集成 |

### 3.5 MCP 集成

**位置**：`pkg/agent/mcp/`

**结构**：
```go
type Manager struct {
    store McpStore
    clients []*Client
}

type Client struct {
    name    string
    process *os.Process
    port    int
}
```

**关键特性**：
- MCP 服务器管理
- 动态插件加载
- 协议处理

## 4. 数据库设计

### 4.1 PostgreSQL 表

#### 4.1.1 conversations 表

| 列 | 类型 | 描述 |
|--------|------|-------------|
| id | VARCHAR(36) | 主键 |
| user_id | VARCHAR(36) | 用户标识 |
| title | TEXT | 对话标题 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 最后更新时间 |
| status | VARCHAR(20) | 状态（active/closed） |

#### 4.1.2 messages 表

| 列 | 类型 | 描述 |
|--------|------|-------------|
| id | VARCHAR(36) | 主键 |
| conversation_id | VARCHAR(36) | 外键 |
| role | VARCHAR(20) | 消息角色（user/assistant/system） |
| content | TEXT | 消息内容 |
| created_at | TIMESTAMP | 创建时间 |
| token_count | INTEGER | token 数量 |

#### 4.1.3 skills 表

| 列 | 类型 | 描述 |
|--------|------|-------------|
| id | VARCHAR(36) | 主键 |
| name | VARCHAR(100) | 技能名称 |
| description | TEXT | 技能描述 |
| version | VARCHAR(20) | 版本 |
| installed_at | TIMESTAMP | 安装时间 |
| enabled | BOOLEAN | 启用状态 |

#### 4.1.4 mcp_plugins 表

| 列 | 类型 | 描述 |
|--------|------|-------------|
| id | VARCHAR(36) | 主键 |
| name | VARCHAR(100) | 插件名称 |
| path | VARCHAR(255) | 插件路径 |
| port | INTEGER | 监听端口 |
| status | VARCHAR(20) | 状态（running/stopped） |

### 4.2 向量数据库模式

#### memory_chunks 表

| 列 | 类型 | 描述 |
|--------|------|-------------|
| id | VARCHAR(36) | 主键 |
| user_id | VARCHAR(36) | 用户标识 |
| conversation_id | VARCHAR(36) | 对话 ID |
| content | TEXT | 原始内容 |
| summary | TEXT | 生成的摘要 |
| embedding | vector(1536) | 向量嵌入 |
| round_number | INTEGER | 对话轮次 |
| created_at | TIMESTAMP | 创建时间 |

## 5. API 设计

### 5.1 对话 API

#### 5.1.1 创建对话

```http
POST /api/conversations
Content-Type: application/json

{
    "user_id": "string",
    "title": "string (可选)"
}

响应：
{
    "id": "string",
    "user_id": "string",
    "title": "string",
    "created_at": "timestamp"
}
```

#### 5.1.2 获取对话

```http
GET /api/conversations/{id}

响应：
{
    "id": "string",
    "user_id": "string",
    "title": "string",
    "messages": [...],
    "created_at": "timestamp",
    "updated_at": "timestamp"
}
```

#### 5.1.3 发送消息

```http
POST /api/conversations/{id}/messages
Content-Type: application/json

{
    "content": "string",
    "role": "user"
}

响应：
{
    "id": "string",
    "conversation_id": "string",
    "role": "assistant",
    "content": "string",
    "created_at": "timestamp"
}
```

#### 5.1.4 列出对话

```http
GET /api/conversations?user_id={user_id}&limit=10&offset=0

响应：
{
    "conversations": [...],
    "total": 0
}
```

#### 5.1.5 删除对话

```http
DELETE /api/conversations/{id}

响应：204 No Content
```

### 5.2 技能 API

#### 5.2.1 列出技能

```http
GET /api/skills

响应：
{
    "skills": [
        {
            "id": "string",
            "name": "string",
            "description": "string",
            "version": "string",
            "enabled": true
        }
    ]
}
```

#### 5.2.2 安装技能

```http
POST /api/skills
Content-Type: multipart/form-data

Body: skill.zip

响应：
{
    "id": "string",
    "name": "string",
    "status": "installed"
}
```

#### 5.2.3 启用/禁用技能

```http
PUT /api/skills/{id}/toggle

响应：
{
    "id": "string",
    "enabled": true
}
```

#### 5.2.4 卸载技能

```http
DELETE /api/skills/{id}

响应：204 No Content
```

### 5.3 MCP API

#### 5.3.1 列出插件

```http
GET /api/mcp/plugins

响应：
{
    "plugins": [
        {
            "id": "string",
            "name": "string",
            "status": "running",
            "port": 0
        }
    ]
}
```

#### 5.3.2 启动插件

```http
POST /api/mcp/plugins/{id}/start

响应：
{
    "id": "string",
    "status": "running"
}
```

#### 5.3.3 停止插件

```http
POST /api/mcp/plugins/{id}/stop

响应：
{
    "id": "string",
    "status": "stopped"
}
```

## 6. 配置

### 6.1 配置结构

```yaml
server:
  address: ":8006"
  timeout: 30s

database:
  host: localhost
  port: 5432
  user: admin
  password: password
  database: tianniu

redis:
  address: localhost:6379
  password: ""
  db: 0

llm_providers:
  front_model:
    api_base: https://api.openai.com/v1
    api_key: ${FRONT_MODEL_API_KEY}
    model: gpt-4o-mini
  back_model:
    api_base: http://localhost:8000/v1
    api_key: ""
    model: llama-3-70b

long_term_memory:
  enabled: true
  vector_db:
    host: localhost
    port: 5432
    user: admin
    password: password
    database: memory_db
    dimension: 1536
  embedding_service:
    api_key: ""
    base_url: http://localhost:8000/v1
    model: text-embedding-ada-002
  rerank_service:
    api_key: ""
    base_url: http://localhost:8000/v1
    model: cross-encoder/ms-marco-MiniLM-L-6-v2

bash_tool:
  enabled: true
  working_dir: /workspace

mcp:
  plugins_dir: ./mcp_plugins
```

### 6.2 环境变量

| 变量 | 描述 | 是否必填 |
|----------|-------------|----------|
| `FRONT_MODEL_API_KEY` | 前端模型 API key | 是 |
| `BACK_MODEL_API_KEY` | 后端模型 API key | 否 |
| `DATABASE_URL` | 数据库连接字符串 | 是 |
| `REDIS_URL` | Redis 连接字符串 | 是 |
| `SKILLS_DIR` | 技能目录路径 | 否 |

## 7. 部署架构

### 7.1 容器化部署

```yaml
# docker-compose.yml
version: '3.8'

services:
  tianniu:
    image: tianniu:latest
    ports:
      - "8006:8006"
    environment:
      - FRONT_MODEL_API_KEY=${FRONT_MODEL_API_KEY}
      - DATABASE_URL=postgres://admin:password@postgres:5432/tianniu
      - REDIS_URL=redis://redis:6379/0
    depends_on:
      - postgres
      - redis
      - vector-db

  postgres:
    image: postgres:16
    environment:
      - POSTGRES_USER=admin
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=tianniu
    volumes:
      - postgres-data:/var/lib/postgresql/data

  redis:
    image: redis:7
    volumes:
      - redis-data:/data

  vector-db:
    image: pgvector/pgvector:pg16
    environment:
      - POSTGRES_USER=admin
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=memory_db
    volumes:
      - vector-data:/var/lib/postgresql/data

volumes:
  postgres-data:
  redis-data:
  vector-data:
```

### 7.2 Kubernetes 部署

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: tianniu
spec:
  replicas: 3
  selector:
    matchLabels:
      app: tianniu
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
        - name: FRONT_MODEL_API_KEY
          valueFrom:
            secretKeyRef:
              name: tianniu-secrets
              key: front-model-api-key
        - name: DATABASE_URL
          value: postgres://admin:password@postgres:5432/tianniu
        - name: REDIS_URL
          value: redis://redis:6379/0
```

## 8. 安全考虑

### 8.1 认证

- 服务器间通信使用 API key 认证
- 用户认证使用 OAuth 2.0
- 会话管理使用 JWT token

### 8.2 授权

- 基于角色的访问控制（RBAC）
- 用户数据隔离
- 技能执行权限

### 8.3 数据保护

- 数据库静态加密
- 传输 TLS 加密
- 日志中敏感数据脱敏

### 8.4 输入校验

- 所有 API 端点严格输入校验
- 用户输入净化
- 限流防止滥用

## 9. 监控与可观测性

### 9.1 指标

| 指标 | 描述 |
|--------|-------------|
| `http_request_count` | HTTP 请求总数 |
| `http_request_duration` | 请求耗时直方图 |
| `agent_count` | 活跃 Agent 数量 |
| `memory_update_count` | 记忆更新操作数 |
| `llm_call_count` | LLM API 调用数 |
| `skill_execution_count` | 技能执行次数 |
| `error_count` | 按类型统计的错误数 |

### 9.2 日志

- 结构化日志（JSON 格式）
- 带关联 ID 的请求追踪
- 带堆栈的错误日志
- 慢操作的性能日志

### 9.3 追踪

- 使用 OpenTelemetry 的分布式追踪
- LLM 调用、数据库查询和外部 API 调用的追踪 span
- 高流量端点的采样

## 10. 错误处理

### 10.1 错误类型

| 错误码 | 描述 | HTTP 状态 |
|------------|-------------|-------------|
| `CONV_NOT_FOUND` | 对话不存在 | 404 |
| `MSG_INVALID` | 消息格式无效 | 400 |
| `SKILL_NOT_FOUND` | 技能不存在 | 404 |
| `SKILL_DISABLED` | 技能已禁用 | 403 |
| `LLM_ERROR` | LLM 服务错误 | 503 |
| `MEMORY_ERROR` | 记忆操作错误 | 500 |

### 10.2 错误响应格式

```json
{
    "error": {
        "code": "string",
        "message": "string",
        "details": "string (可选)"
    }
}
```

## 11. 性能优化

### 11.1 缓存策略

- 常用查询的 Redis 缓存
- 对话上下文的记忆缓存
- 重复查询的结果缓存

### 11.2 异步处理

- 记忆更新的后台 worker
- 技能执行的异步任务队列
- 非关键操作的事件驱动架构

### 11.3 数据库优化

- 常用查询列的索引
- 连接池
- 高流量场景的读副本

## 12. 未来增强

1. **多租户支持**：面向 SaaS 部署的多租户架构
2. **实时协作**：基于 WebSocket 的实时对话
3. **模型微调**：内置微调能力
4. **分析仪表盘**：内置分析和报表
5. **移动 SDK**：移动应用 SDK
6. **语音支持**：语音转文字和文字转语音能力