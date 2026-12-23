# TianNiu 后端系统设计 - 架构

[English](architecture.md) | [中文](architecture.zh-CN.md)

## 1. 高层架构

### 1.1 系统架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           Client Layer                                  │
│  [Web UI] [CLI] [API Clients] [Mobile Apps]                            │
└──────────────────────────────────────────────────────────────────────────┘
                                    │ HTTP/gRPC/WebSocket
                                    ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                           API Gateway                                   │
│  [Authentication] [Rate Limiting] [Request Routing] [Logging]          │
└──────────────────────────────────────────────────────────────────────────┘
                                    │
          ┌─────────────────────────┼─────────────────────────┐
          ▼                         ▼                         ▼
┌───────────────────┐    ┌───────────────────┐    ┌───────────────────┐
│   Conversation    │    │      Skill        │    │       MCP         │
│      API          │    │      API          │    │      API          │
│  [REST/WebSocket] │    │     [REST]        │    │     [REST]        │
└───────────────────┘    └───────────────────┘    └───────────────────┘
          │                         │                         │
          ▼                         ▼                         ▼
┌──────────────────────────────────────────────────────────────────────────┐
│                          Core Services                                  │
│                                                                         │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                        Agent Manager                            │   │
│  │  [Agent Pool] [Session Management] [Policy Enforcement]         │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                              │                                          │
│                              ▼                                          │
│  ┌──────────────────────────────────────────────────────────────────┐   │
│  │                      Context Engine                              │   │
│  │  [Message Management] [Token Counting] [Prompt Building]         │   │
│  │  [Policy Application] [Turn Management]                          │   │
│  └──────────────────────────────────────────────────────────────────┘   │
│                              │                                          │
│          ┌───────────────────┼───────────────────┐                      │
│          ▼                   ▼                   ▼                      │
│  ┌─────────────┐    ┌─────────────┐    ┌──────────────┐                │
│  │   Memory    │    │   Skill     │    │    LLM       │                │
│  │  Manager    │    │  Manager    │    │  Client      │                │
│  └─────────────┘    └─────────────┘    └──────────────┘                │
│          │                   │                   │                      │
│          ▼                   ▼                   ▼                      │
│  ┌─────────────┐    ┌─────────────┐    ┌──────────────┐                │
│  │  Tool       │    │    MCP      │    │   RAG        │                │
│  │  Registry   │    │  Manager    │    │  Components  │                │
│  └─────────────┘    └─────────────┘    └──────────────┘                │
│                                                                         │
└──────────────────────────────────────────────────────────────────────────┘
                                    │
          ┌─────────────────────────┼─────────────────────────┐
          ▼                         ▼                         ▼
┌───────────────────┐    ┌───────────────────┐    ┌───────────────────┐
│   PostgreSQL      │    │      Redis        │    │    Vector DB      │
│  (Conversation    │    │   (Cache/Queue)   │    │   (Long-term     │
│    History)       │    │                   │    │    Memory)        │
└───────────────────┘    └───────────────────┘    └───────────────────┘
```

### 1.2 分层架构

| 层 | 组件 | 职责 |
|-------|------------|----------------|
| **表现层** | API Gateway | 请求处理、认证、路由 |
| **应用层** | Conversation API、Skill API、MCP API | 业务逻辑、请求处理 |
| **领域层** | Agent Manager、Context Engine | 核心业务逻辑 |
| **服务层** | Memory Manager、Skill Manager、LLM Client | 领域服务 |
| **基础设施层** | Database、Redis、Vector DB | 数据存储和缓存 |

## 2. 组件交互流程

### 2.1 消息处理流程

```
User Message
    │
    ▼
API Gateway → Authentication → Rate Limiting
    │
    ▼
Conversation API → Agent Manager.GetAgent()
    │
    ▼
Context Engine.ProcessMessages()
    │
    ├─→ Memory.Update()
    │       ├─→ WorkingMemory.Add()
    │       ├─→ ShortTermMemory.Add()
    │       └─→ LongTermMemory.ProcessConversation()
    │
    ├─→ BuildSystemPrompt()
    │       ├─→ GetShortTermMemory()
    │       ├─→ GetWorkingMemory()
    │       └─→ GetLongTermMemory()
    │
    ├─→ LLMClient.ChatCompletion()
    │
    └─→ Tool/Skill Execution (if needed)
            ├─→ SkillManager.Execute()
            └─→ Tool.Execute()
    │
    ▼
Context Engine.CommitTurn()
    │
    ▼
Database.SaveMessage()
    │
    ▼
Response to Client
```

### 2.2 技能执行流程

```
LLM Response with <function_call>
    │
    ▼
SkillManager.Resolve(skill_id)
    │
    ▼
Skill.Validate()
    │
    ├─→ [Valid] → Skill.Execute()
    │       │
    │       ├─→ Tool.Execute()
    │       ├─→ MCP.Call()
    │       │
    │       ▼
    │   Return Result
    │
    └─→ [Invalid] → Return Error
    │
    ▼
Context Engine.ProcessToolResult()
    │
    ▼
LLMClient.ChatCompletion() (with tool result)
```

## 3. 关键设计模式

### 3.1 工厂模式

用于创建具有不同配置的 Agent 实例：

```go
func NewAgent(modelConf shared.ModelConfig, systemPrompt string, 
              tools []tool.Tool, mcpClients []*mcp.Client, engine *context.Engine) *Agent
```

### 3.2 策略模式

用于记忆保存策略：

```go
type StrategyConfig struct {
    QuickSaveRounds          int
    ForceSaveRounds          int
    MinTokenThreshold        int
    TopicSimilarityThreshold float32
}
```

### 3.3 观察者模式

用于策略事件：

```go
func (e *Engine) SetPolicyEventHook(hook func(policyName string, running bool, err error))
```

### 3.4 建造者模式

用于构建复杂提示词：

```go
func (e *Engine) BuildSystemPrompt() string
```

## 4. 数据流图

### 4.1 记忆更新流程

```
User Message
    │
    ▼
MultiLevelMemory.Update()
    │
    ├─→ WorkingMemory.Add()         [In-memory, real-time]
    │
    ├─→ ShortTermMemory.Add()       [Buffered, 30s flush]
    │       │
    │       ▼
    │   SmartMemoryUpdater.Update() [Batch: 3 msg OR 60s]
    │       │
    │       ▼
    │   Database.Store()
    │
    └─→ LongTermMemory.ProcessConversation() [Hybrid strategy]
            │
            ├─→ [Check triggers]
            │       ├─→ Force Save (20 rounds)
            │       ├─→ Important Content (5 rounds)
            │       ├─→ Token Threshold (500 tokens)
            │       └─→ Topic Change (similarity < 0.7)
            │
            └─→ [Save] → GenerateSummary() → Embed() → VectorDB.Insert()
```

### 4.2 提示词构建流程

```
BuildSystemPrompt()
    │
    ├─→ {memory}        ← GetShortTermMemory()
    │
    ├─→ {working_memory} ← GetWorkingMemory()
    │
    └─→ {long_term_memory} ← GetLongTermMemory(query)
            │
            ├─→ Embed(query)
            ├─→ VectorDB.Search()
            ├─→ Rerank()
            │
            └─→ FormatResults()
```

## 5. 可扩展性考虑

### 5.1 水平扩展

- **无状态服务**：API Gateway、Agent Manager 可以水平扩展
- **共享缓存**：Redis 用于会话管理和缓存
- **数据库分片**：PostgreSQL 读副本用于高可用

### 5.2 负载均衡

- 轮询或最少连接算法
- WebSocket 连接的会话亲和性
- 服务发现的健康检查

### 5.3 缓存策略

| 缓存层级 | 缓存类型 | TTL |
|-------------|------------|-----|
| 短期记忆 | Redis | 5 分钟 |
| 对话历史 | Redis | 1 小时 |
| 技能元数据 | 内存 | 应用生命周期 |
| 嵌入缓存 | Redis | 24 小时 |

## 6. 容错

### 6.1 重试机制

- LLM API 调用：3 次重试，指数退避
- 数据库操作：2 次重试
- 外部服务调用：断路器模式

### 6.2 回退策略

- 主 LLM 失败 → 回退到备用 LLM
- 向量数据库失败 → 跳过长期记忆检索
- 技能执行失败 → 优雅返回错误

### 6.3 优雅降级

- 高负载 → 降低记忆更新频率
- 数据库过载 → 使用缓存响应
- LLM 限流 → 请求排队或返回错误