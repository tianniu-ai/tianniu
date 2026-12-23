# TianNiu 后端系统设计 - 记忆系统

[English](memory_system.md) | [中文](memory_system.zh-CN.md)

## 1. 概述

### 1.1 目的

记忆系统为 TianNiu AI Agent 提供多级记忆管理能力，使其能够跨对话保留上下文，并智能检索相关信息。

### 1.2 三级记忆层次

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

### 1.3 记忆接口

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

## 2. 工作记忆

### 2.1 职责

- 存储当前对话消息以提供即时上下文
- 支持使用最近对话历史构建提示词
- 线程安全操作

### 2.2 结构

```go
type WorkingMemory struct {
    messages  []shared.OpenAIMessage
    maxLength int
    turnCount int
    sync.Mutex
}
```

### 2.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewWorkingMemory(maxLength)` | 创建新的工作记忆 |
| `Add(messages)` | 向缓冲区添加消息 |
| `GetMessages()` | 获取所有消息 |
| `Clear()` | 清空所有消息 |
| `GetTurnCount()` | 获取当前轮次计数 |

### 2.4 实现细节

```go
func (w *WorkingMemory) Add(messages []shared.OpenAIMessage) error {
    w.Lock()
    defer w.Unlock()
    
    w.messages = append(w.messages, messages...)
    
    if w.maxLength > 0 && len(w.messages) > w.maxLength {
        w.messages = w.messages[len(w.messages)-w.maxLength:]
    }
    
    w.turnCount += len(messages)
    return nil
}
```

## 3. 短期记忆

### 3.1 职责

- 存储用户偏好和对话级记忆
- 批量处理以最小化 LLM 调用
- 定期刷入数据库

### 3.2 结构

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

### 3.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewShortTermMemory()` | 创建新的短期记忆 |
| `Add(userId, conversationId, messages)` | 向缓冲区添加消息 |
| `Flush(userId, conversationId)` | 将缓冲区刷入存储 |
| `FlushAll()` | 刷新所有缓冲区 |
| `GetMemory(userId, conversationId)` | 获取记忆内容 |

### 3.4 缓冲策略

- **按对话缓冲**：每个对话最多 20 条消息
- **刷新间隔**：每 30 秒
- **记忆格式**：使用 `<global>` 和 `<workspace>` 标签的 XML

## 4. 长期记忆

### 4.1 职责

- 存储对话摘要以进行语义检索
- 管理向量嵌入
- 实现智能保存触发

### 4.2 结构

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
    sync.Mutex
}
```

### 4.3 保存策略配置

```go
type StrategyConfig struct {
    QuickSaveRounds          int     // 默认: 5
    RegularSaveRounds        int     // 默认: 10
    ForceSaveRounds          int     // 默认: 20
    MinTokenThreshold        int     // 默认: 500
    TopicSimilarityThreshold float32 // 默认: 0.7
    BufferMaxLength          int     // 默认: 50
}
```

### 4.4 保存触发条件

| 触发条件 | 判断条件 |
|---------|-----------|
| **强制保存** | `roundsSinceLastSave >= ForceSaveRounds` |
| **重要内容** | 检测到重要关键词 AND `rounds >= QuickSaveRounds` |
| **令牌阈值** | `accumulatedTokens >= MinTokenThreshold` AND `rounds >= QuickSaveRounds` |
| **话题变化** | 余弦相似度 < `TopicSimilarityThreshold` AND `rounds >= QuickSaveRounds` |

### 4.5 记忆检索流程

```
GetLongTermMemory(ctx, userId, query)
    │
    ├─→ 1. Embed query text
    │       └─→ embeddingService.Embed(query)
    │
    ├─→ 2. Vector search
    │       └─→ vectorStore.Search(embedding, topK=10)
    │
    ├─→ 3. Rerank results
    │       └─→ rerankService.Rerank(query, results, topN=5)
    │
    └─→ 4. Format and return
            └─→ Join summaries with relevance scores
```

## 5. 智能记忆更新器

### 5.1 职责

- 过滤琐碎消息
- 批量处理以最小化 LLM 调用
- 基于时间的更新触发

### 5.2 结构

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

### 5.3 消息过滤

```go
func (u *SmartMemoryUpdater) filterMessages(messages []shared.OpenAIMessage) []shared.OpenAIMessage {
    trivialKeywords := []string{"你好", "嗨", "谢谢", "再见", "好的", "知道了", "嗯", "哦", "啊"}
    var filtered []shared.OpenAIMessage
    
    for _, msg := range messages {
        content := extractContent(msg)
        if len(content) < 10 {
            isTrivial := false
            for _, kw := range trivialKeywords {
                if strings.Contains(content, kw) {
                    isTrivial = true
                    break
                }
            }
            if isTrivial {
                continue
            }
        }
        filtered = append(filtered, msg)
    }
    return filtered
}
```

### 5.4 批量更新逻辑

```go
func (u *SmartMemoryUpdater) Update(ctx context.Context, oldMemory MemoryContent, 
                                     newMessages []shared.OpenAIMessage) (MemoryContent, error) {
    // 1. 过滤琐碎消息
    filtered := u.filterMessages(newMessages)
    
    // 2. 添加到缓冲区
    u.messageBuffer = append(u.messageBuffer, filtered...)
    if len(u.messageBuffer) > u.maxBatchSize {
        u.messageBuffer = u.messageBuffer[len(u.messageBuffer)-u.maxBatchSize:]
    }
    
    // 3. 检查条件
    now := time.Now()
    hasEnoughMessages := len(u.messageBuffer) >= u.batchSize
    hasEnoughTime := now.Sub(u.lastUpdateTime) >= u.minUpdateInterval
    
    if !hasEnoughMessages && !hasEnoughTime {
        return oldMemory, nil
    }
    
    // 4. 使用 LLM 更新
    result, err := u.llmUpdater.Update(ctx, oldMemory, u.messageBuffer)
    if err != nil {
        return oldMemory, err
    }
    
    // 5. 重置
    u.messageBuffer = make([]shared.OpenAIMessage, 0)
    u.lastUpdateTime = now
    
    return result, nil
}
```

## 6. 向量数据库集成

### 6.1 向量存储接口

```go
type VectorStore interface {
    Insert(ctx context.Context, userId, conversationId string, 
           content, summary string, embedding rag.Vector, roundNumber int) error
    Search(ctx context.Context, userId string, queryEmbedding rag.Vector, topK int) ([]MemoryChunk, error)
    Delete(ctx context.Context, userId, conversationId string) error
}
```

### 6.2 记忆块结构

```go
type MemoryChunk struct {
    ID             string
    UserID         string
    ConversationID string
    Content        string
    Summary        string
    Embedding      rag.Vector
    RoundNumber    int
    CreatedAt      time.Time
}
```

## 7. RAG 组件

### 7.1 嵌入服务

```go
type HTTPEmbeddingService struct {
    client     *resty.Client
    apiKey     string
    baseURL    string
    model      string
    dimensions int
}

func (e *HTTPEmbeddingService) Embed(ctx context.Context, text string) (rag.Vector, error)
```

### 7.2 重排序服务

```go
type HTTPRerankService struct {
    client  *resty.Client
    apiKey  string
    baseURL string
    model   string
}

func (r *HTTPRerankService) Rerank(ctx context.Context, query string, 
                                   documents []string, topN int) ([]RerankResult, error)
```

## 8. 记忆更新流程

```
MultiLevelMemory.Update(ctx, userId, conversationId, messages, turnCount)
    │
    ├─→ WorkingMemory.Add(messages)
    │       │
    │       ▼
    │   [Store in circular buffer, max 100 messages]
    │
    ├─→ ShortTermMemory.Add(userId, conversationId, messages)
    │       │
    │       ▼
    │   [Buffer, max 20 per conversation]
    │       │
    │       ├─→ [Every 30s] → Flush() → SmartMemoryUpdater → Database
    │       │
    │       └─→ [Every message] → SmartMemoryUpdater.Update()
    │                   │
    │                   └─→ [Batch >= 3 OR Time >= 60s] → LLM Call
    │
    └─→ LongTermMemory.ProcessConversation(userId, conversationId, messages, turnCount)
            │
            ▼
        [Buffer messages, max 50]
            │
            ├─→ CheckSaveTriggers()
            │       ├─→ Force Save?
            │       ├─→ Important Content?
            │       ├─→ Token Threshold?
            │       └─→ Topic Changed?
            │
            └─→ [Save] → GenerateSummary() → Embed() → VectorDB.Insert()
```

## 9. 配置

### 9.1 默认配置

| 参数 | 默认值 | 描述 |
|-----------|---------|-------------|
| `working_memory_max_length` | 100 | 工作记忆中的最大消息数 |
| `short_term_buffer_max` | 20 | 每个对话缓冲区的最大消息数 |
| `short_term_flush_interval` | 30s | 刷新间隔 |
| `long_term_buffer_max` | 50 | 长期缓冲区的最大消息数 |
| `quick_save_rounds` | 5 | 快速保存的最小轮数 |
| `force_save_rounds` | 20 | 强制保存阈值 |
| `min_token_threshold` | 500 | 保存前的最小令牌数 |
| `topic_similarity_threshold` | 0.7 | 话题变化阈值 |

### 9.2 YAML 配置

```yaml
memory:
  working_memory:
    max_length: 100
  
  short_term:
    buffer_max: 20
    flush_interval: 30s
  
  long_term:
    enabled: true
    buffer_max: 50
    strategy:
      quick_save_rounds: 5
      regular_save_rounds: 10
      force_save_rounds: 20
      min_token_threshold: 500
      topic_similarity_threshold: 0.7
```