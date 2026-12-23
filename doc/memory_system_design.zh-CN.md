# 记忆系统设计文档

[English](memory_system_design.md) | [中文](memory_system_design.zh-CN.md)

## 1. 概述

### 1.1 目的

记忆系统是 TianNiu AI Agent 的核心组件，提供多级记忆管理能力，使 Agent 能够跨对话维护上下文，并从历史交互中检索相关信息。

### 1.2 设计目标

- **多级记忆**：支持工作记忆、短期记忆和长期记忆
- **高效更新**：通过批量处理和智能触发最小化 LLM 调用
- **语义检索**：支持基于相似度的长期记忆搜索
- **可扩展性**：支持并发访问和大规模记忆存储
- **容错性**：通过适当的错误处理优雅地处理故障

## 2. 架构设计

### 2.1 三级记忆层次

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        MultiLevelMemory                               │
│                    (Unified Memory Interface)                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────────┐  │
│  │ WorkingMemory   │    │ ShortTermMemory │    │ LongTermMemory      │  │
│  │ (当前对话上下文)  │    │  (用户偏好/会话)   │    │  (对话摘要/语义检索) │  │
│  ├─────────────────┤    ├─────────────────┤    ├─────────────────────┤  │
│  │ • 内存存储       │    │ • 数据库存储     │    │ • 向量数据库存储    │  │
│  │ • 实时更新       │    │ • 批量缓冲(30s)  │    │ • 混合策略触发     │  │
│  │ • 最多100条消息  │    │ • 消息过滤       │    │ • 最多50条缓冲     │  │
│  └─────────────────┘    └─────────────────┘    └─────────────────────┘  │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

### 2.2 组件职责

| 层级 | 职责 | 存储 | 更新频率 |
|-------|----------------|---------|------------------|
| **工作记忆** | 存储当前对话消息用于提示词构建 | 内存 | 实时 |
| **短期记忆** | 存储用户偏好和对话级记忆 | 数据库（缓存） | 批量（30s / 20 条消息） |
| **长期记忆** | 存储对话摘要用于语义检索 | 向量数据库 | 混合策略 |

## 3. 组件细节

### 3.1 WorkingMemory

**位置**：`pkg/agent/memory/working.go`

**结构**：
```go
type WorkingMemory struct {
    messages  []shared.OpenAIMessage
    maxLength int
    turnCount int
}
```

**关键特性**：
- 内存环形缓冲区，可配置最大长度（默认：100）
- 实时消息追加
- 超出最大长度时自动截断
- 线程安全操作

### 3.2 ShortTermMemory

**位置**：`pkg/agent/memory/shortterm.go`

**结构**：
```go
type ShortTermMemory struct {
    storage       storage.Storage
    updater       *SmartMemoryUpdater
    buffer        map[string][]shared.OpenAIMessage  // key: userId:conversationId
    bufferMutex   sync.Mutex
    lastFlushTime time.Time
    flushInterval time.Duration  // 默认: 30s
}
```

**关键特性**：
- 按对话消息缓冲（每个对话最多 20 条消息）
- 定期刷新（每 30 秒）
- 与 SmartMemoryUpdater 集成，进行基于 LLM 的记忆更新
- 全局与对话级记忆分离

### 3.3 LongTermMemoryManager

**位置**：`pkg/agent/memory/longterm.go`

**结构**：
```go
type LongTermMemoryManager struct {
    vectorStore      *rag.PGVectorStore
    embeddingService *rag.HTTPEmbeddingService
    rerankService    *rag.HTTPRerankService
    llmClient        openai.Client
    config           StrategyConfig
    
    messageBuffer     []shared.OpenAIMessage  // 最多 50 条消息
    lastTopicEmbedding rag.Vector
    lastSaveRound      int
    accumulatedTokens  int
}
```

**关键特性**：
- 向量数据库集成（PostgreSQL + pgvector）
- 基于嵌入的语义搜索
- 重排序服务集成以提高检索精度
- 混合保存策略（见 3.4 节）

### 3.4 保存策略配置

```go
type StrategyConfig struct {
    QuickSaveRounds          int     // 快速保存前的最小轮数（默认: 5）
    RegularSaveRounds        int     // 常规保存间隔（默认: 10）
    ForceSaveRounds          int     // 强制保存阈值（默认: 20）
    MinTokenThreshold        int     // 保存前的最小令牌数（默认: 500）
    TopicSimilarityThreshold float32 // 话题变化阈值（默认: 0.7）
}
```

**保存触发条件**：
1. **强制保存**：当 `roundsSinceLastSave >= ForceSaveRounds`
2. **重要内容**：当检测到重要关键词 AND `roundsSinceLastSave >= QuickSaveRounds`
3. **令牌阈值**：当 `accumulatedTokens >= MinTokenThreshold` AND `roundsSinceLastSave >= QuickSaveRounds`
4. **话题变化**：当余弦相似度 < `TopicSimilarityThreshold` AND `roundsSinceLastSave >= QuickSaveRounds`

### 3.5 SmartMemoryUpdater

**位置**：`pkg/agent/memory/update.go`

**结构**：
```go
type SmartMemoryUpdater struct {
    llmUpdater        *LLMMemoryUpdater
    batchSize         int           // 默认: 3
    maxBatchSize      int           // 默认: 10
    minUpdateInterval time.Duration // 默认: 60s
    messageBuffer     []shared.OpenAIMessage
    lastUpdateTime    time.Time
}
```

**关键特性**：
- 琐碎消息过滤（如「你好」「谢谢」等短问候）
- 批量处理以最小化 LLM 调用
- 基于时间的更新触发（两次更新之间最少 60 秒）
- 记忆格式转换（XML 标签：`<global>` 和 `<workspace>`）

## 4. 数据流

### 4.1 记忆更新流程

```
User Message
    │
    ▼
MultiLevelMemory.Update()
    │
    ├─→ WorkingMemory.Add()
    │       │
    │       ▼
    │   [Store in in-memory buffer]
    │
    ├─→ ShortTermMemory.Add()
    │       │
    │       ▼
    │   [Buffer messages (max 20 per conv)]
    │       │
    │       ├─→ [Every 30s] → Flush() → SmartMemoryUpdater.Update() → Database
    │       │
    │       └─→ [Every message] → SmartMemoryUpdater.Update()
    │                   │
    │                   └─→ [Batch size >= 3 OR Time >= 60s] → LLM Call
    │
    └─→ LongTermMemory.ProcessConversation()
            │
            ▼
        [Buffer messages (max 50)]
            │
            ├─→ [Check save triggers]
            │       │
            │       ├─→ Force Save?
            │       ├─→ Important Content?
            │       ├─→ Token Threshold?
            │       └─→ Topic Changed?
            │
            └─→ [Save triggered] → Generate Summary → Embed → Vector DB
```

### 4.2 提示词构建流程

```
BuildSystemPrompt()
    │
    ├─→ GetShortTermMemory()
    │       │
    │       ▼
    │   [Retrieve from Database]
    │       │
    │       └─→ {memory}
    │
    ├─→ GetWorkingMemory()
    │       │
    │       ▼
    │   [Retrieve from in-memory buffer]
    │       │
    │       └─→ {working_memory}
    │
    └─→ GetLongTermMemory(query)
            │
            ▼
        [Semantic Search]
            │
            ├─→ Embed Query
            ├─→ Vector Search (top 10)
            ├─→ Rerank (top 5)
            │
            └─→ {long_term_memory}
```

## 5. API 规范

### 5.1 记忆接口

```go
type Memory interface {
    // GetShortTermMemory 获取用户偏好和对话记忆
    GetShortTermMemory(userId, conversationId string) string
    
    // GetWorkingMemory 获取当前对话消息
    GetWorkingMemory() []shared.OpenAIMessage
    
    // Update 处理新消息并更新所有记忆层级
    Update(ctx context.Context, userId, conversationId string, 
           newMessages []shared.OpenAIMessage, turnCount int) error
    
    // GetLongTermMemory 检索相关的历史摘要
    GetLongTermMemory(ctx context.Context, userId, query string) (string, error)
    
    // Flush 将缓冲的短期记忆写入存储
    Flush(ctx context.Context, userId, conversationId string) error
}
```

### 5.2 LongTermMemoryProvider 接口

```go
type LongTermMemoryProvider interface {
    ProcessConversation(ctx context.Context, userId, conversationId string, 
                        messages []shared.OpenAIMessage, turnCount int) error
    GetMemoryPrompt(ctx context.Context, userId, query string) (string, error)
}
```

## 6. 配置

### 6.1 配置结构

```yaml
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
    dimensions: 1536
  rerank_service:
    api_key: ""
    base_url: http://localhost:8000/v1
    model: cross-encoder/ms-marco-MiniLM-L-6-v2
  strategy:
    quick_save_rounds: 5
    regular_save_rounds: 10
    force_save_rounds: 20
    min_token_threshold: 500
    topic_similarity_threshold: 0.7
```

### 6.2 默认值

| 参数 | 默认值 | 描述 |
|-----------|---------|-------------|
| `quick_save_rounds` | 5 | 快速保存触发的最小轮数 |
| `regular_save_rounds` | 10 | 常规保存间隔 |
| `force_save_rounds` | 20 | 强制保存阈值 |
| `min_token_threshold` | 500 | 保存前的最小令牌数 |
| `topic_similarity_threshold` | 0.7 | 话题变化检测阈值 |
| `working_memory_max_length` | 100 | 工作记忆中的最大消息数 |
| `short_term_buffer_max` | 20 | 每个对话缓冲区的最大消息数 |
| `long_term_buffer_max` | 50 | 长期缓冲区的最大消息数 |
| `flush_interval` | 30s | 短期记忆刷新间隔 |
| `min_update_interval` | 60s | LLM 更新之间的最小间隔 |

## 7. 部署考虑

### 7.1 依赖

| 组件 | 是否必需 | 用途 |
|-----------|----------|---------|
| PostgreSQL + pgvector | 长期记忆必需 | 向量存储和相似度搜索 |
| 嵌入服务 | 长期记忆必需 | 文本转向量 |
| 重排序服务 | 可选 | 提高检索精度 |
| LLM 服务 | 记忆更新和摘要必需 | 核心 AI 能力 |

### 7.2 可扩展性

- **水平扩展**：记忆系统无状态，可以水平扩展
- **数据库优化**：高流量检索场景使用读副本
- **缓存**：对频繁访问的短期记忆实现 Redis 缓存

### 7.3 容错

- **缓冲区持久化**：考虑将消息缓冲区持久化到磁盘以进行崩溃恢复
- **重试机制**：为外部服务调用（嵌入、重排序）实现重试逻辑
- **断路器**：添加断路器模式以防止级联故障

### 7.4 安全

- **数据加密**：加密静态和传输中的敏感记忆数据
- **访问控制**：对记忆检索实现基于角色的访问控制
- **审计日志**：维护记忆访问和修改的日志

## 8. 监控与可观测性

### 8.1 指标

| 指标 | 描述 |
|--------|-------------|
| `memory_update_count` | 记忆更新总次数 |
| `llm_call_count` | 用于记忆更新的 LLM 调用次数 |
| `embedding_call_count` | 嵌入服务调用次数 |
| `memory_retrieval_count` | 记忆检索操作次数 |
| `avg_memory_size` | 每用户的平均记忆大小 |
| `save_trigger_distribution` | 保存触发分布（强制/重要/令牌/话题） |

### 8.2 日志

- **Info**：记忆保存事件及原因
- **Warn**：失败的记忆操作
- **Debug**：详细流程信息

## 9. 未来增强

1. **记忆压缩**：对大型记忆内容实现压缩
2. **记忆过期**：为过时的记忆条目添加 TTL
3. **多模态记忆**：支持图像和音频记忆
4. **记忆编辑**：允许用户编辑或删除记忆条目
5. **分布式记忆**：支持分布式向量数据库