# TianNiu 后端系统设计 - Agent 模块

[English](agent_module.md) | [中文](agent_module.zh-CN.md)

## 1. Agent 管理器

### 1.1 职责

- Agent 生命周期管理（创建、获取、销毁）
- 对话会话管理
- 策略执行协调
- 多租户支持

### 1.2 结构

```go
type Manager struct {
    repo         *repository.SQLStore
    modelConf    shared.ModelConfig
    client       openai.Client
    tools        []tool.Tool
    systemPrompt string
    mcpClients   []*mcp.Client
    policies     []context.Policy
    memory       memory.Memory
    skillManager *skill.Manager
    
    agents       map[string]*Agent  // key: conversationId
    sync.RWMutex
}
```

### 1.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewManager()` | 创建新的 Agent 管理器 |
| `GetAgent(userId, conversationId)` | 获取或创建对话对应的 Agent |
| `RemoveAgent(conversationId)` | 移除 Agent 并清理 |
| `loadSkillTools(userId)` | 加载用户的技能 |

### 1.4 Agent 池管理

```go
func (m *Manager) GetAgent(userId, conversationId string) *Agent {
    // 1. 检查缓存
    m.RLock()
    agent, ok := m.agents[conversationId]
    if ok {
        m.RUnlock()
        return agent
    }
    m.RUnlock()
    
    // 2. 使用双重检查锁创建新 Agent
    m.Lock()
    defer m.Unlock()
    
    // 3. 创建上下文引擎
    engine := context.NewContextEngine(m.memory, userId, conversationId, m.policies, m.repo)
    
    // 4. 加载技能
    skillTools := m.loadSkillTools(userId)
    
    // 5. 创建 Agent
    agent = NewAgent(m.modelConf, m.systemPrompt, m.tools, skillTools, m.mcpClients, engine)
    m.agents[conversationId] = agent
    
    return agent
}
```

## 2. 上下文引擎

### 2.1 职责

- 消息管理和令牌计数
- 策略应用（截断等）
- 系统提示词构建
- 轮次管理

### 2.2 结构

```go
type Engine struct {
    memory               memory.Memory
    userId               string
    conversationId       string
    currentUserMsg       shared.OpenAIMessage
    repo                 *repository.SQLStore
    systemPromptTemplate string
    messages             []messageWrap
    policies             []Policy
    onPolicyEvent        func(policyName string, running bool, err error)
    contextTokens        int
    contextWindow        int
    turnCount            int
}
```

### 2.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewContextEngine()` | 创建新的上下文引擎 |
| `Init(systemPrompt, budget)` | 初始化引擎 |
| `CommitTurn(draft, usage)` | 提交轮次并更新记忆 |
| `BuildSystemPrompt()` | 构建带记忆的系统提示词 |
| `ProcessMessages(messages)` | 处理传入消息 |
| `applyPolicies()` | 应用上下文策略 |

### 2.4 轮次管理

```go
func (e *Engine) CommitTurn(ctx context.Context, draft TurnDraft, usage Usage) error {
    // 1. 将消息添加到内部缓冲区
    for _, msg := range draft.NewMessages {
        e.messages = append(e.messages, messageWrap{Message: msg, Tokens: CountTokens(msg)})
    }
    
    // 2. 重新统计令牌
    e.recountTokens()
    
    // 3. 应用策略（截断等）
    if err := e.applyPolicies(ctx); err != nil {
        return err
    }
    
    // 4. 递增轮次计数
    e.turnCount++
    
    // 5. 更新记忆
    err := e.memory.Update(ctx, e.userId, e.conversationId, draft.NewMessages, e.turnCount)
    if err != nil {
        return err
    }
    
    return nil
}
```

### 2.5 系统提示词构建

```go
func (e *Engine) BuildSystemPrompt() string {
    replaceMap := make(map[string]string)
    
    if e.memory != nil {
        // 短期记忆（用户偏好）
        replaceMap["{short_term_memory}"] = e.memory.GetShortTermMemory(e.userId, e.conversationId)
        
        // 工作记忆（当前对话）
        workingMessages := e.memory.GetWorkingMemory()
        replaceMap["{working_memory}"] = e.formatWorkingMemory(workingMessages)
        
        // 长期记忆（语义检索）
        longTermMem, err := e.memory.GetLongTermMemory(ctx, e.userId, e.getCurrentUserQuery())
        if err != nil {
            log.Warnf("failed to get long-term memory: %v", err)
            longTermMem = ""
        }
        replaceMap["{long_term_memory}"] = longTermMem
    }
    
    // 替换模板中的占位符
    prompt := e.systemPromptTemplate
    for k, v := range replaceMap {
        prompt = strings.ReplaceAll(prompt, k, v)
    }
    
    return prompt
}
```

### 2.6 策略应用

```go
func (e *Engine) applyPolicies(ctx context.Context) error {
    for _, policy := range e.policies {
        result, err := policy.Apply(ctx, PolicyContext{
            Messages:       e.messages,
            ContextTokens:  e.contextTokens,
            ContextWindow:  e.contextWindow,
        })
        if err != nil {
            return fmt.Errorf("apply policy %s: %w", policy.Name(), err)
        }
        e.messages = result.Messages
        e.recountTokens()
    }
    return nil
}
```

## 3. Agent 核心

### 3.1 职责

- LLM 交互编排
- 工具/技能执行协调
- 响应生成
- 错误处理

### 3.2 结构

```go
type Agent struct {
    modelConf    shared.ModelConfig
    systemPrompt string
    tools        []tool.Tool
    mcpClients   []*mcp.Client
    engine       *context.Engine
    client       openai.Client
}
```

### 3.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewAgent()` | 创建新的 Agent 实例 |
| `Chat(ctx, messages)` | 处理聊天消息 |
| `ExecuteTool(toolCall)` | 执行工具/技能 |
| `generateResponse()` | 生成 LLM 响应 |

### 3.4 消息处理流程

```
Agent.Chat(ctx, messages)
    │
    ├─→ Engine.ProcessMessages(messages)
    │
    ├─→ Engine.BuildSystemPrompt()
    │
    ├─→ LLMClient.ChatCompletion()
    │       │
    │       ├─→ [Tool call detected] → ExecuteTool() → Recurse
    │       │
    │       └─→ [Direct response] → Return
    │
    └─→ Engine.CommitTurn()
```

## 4. 策略系统

### 4.1 策略接口

```go
type Policy interface {
    Name() string
    Apply(ctx context.Context, ctx PolicyContext) (PolicyResult, error)
}
```

### 4.2 内置策略

| 策略 | 描述 |
|--------|-------------|
| **TruncatePolicy** | 令牌超限时截断消息 |
| **FilterPolicy** | 过滤不相关消息 |
| **SummarizePolicy** | 总结长对话 |

### 4.3 策略上下文

```go
type PolicyContext struct {
    Messages       []messageWrap
    ContextTokens  int
    ContextWindow  int
    TurnCount      int
}

type PolicyResult struct {
    Messages      []messageWrap
    ShouldContinue bool
}
```

## 5. 令牌管理

### 5.1 令牌计数

```go
func CountTokens(msg shared.OpenAIMessage) int {
    contentAny := msg.GetContent().AsAny()
    contentStr, ok := contentAny.(*string)
    if !ok {
        return 0
    }
    // 近似令牌计数（英文约 1 令牌 ≈ 4 字符）
    return len([]rune(*contentStr)) / 4
}
```

### 5.2 上下文窗口管理

```go
func (e *Engine) recountTokens() {
    e.contextTokens = 0
    for _, msg := range e.messages {
        e.contextTokens += msg.Tokens
    }
}
```

## 6. 错误处理

### 6.1 错误类型

| 错误 | 描述 |
|-------|-------------|
| `ErrPolicyFailed` | 策略应用失败 |
| `ErrMemoryUpdateFailed` | 记忆更新失败 |
| `ErrLLMCallFailed` | LLM API 调用失败 |
| `ErrToolExecutionFailed` | 工具执行失败 |

### 6.2 错误处理策略

- **重试**：重试瞬时错误（LLM 超时）
- **回退**：失败时使用备用 LLM
- **优雅降级**：以降低的功能继续运行
- **日志记录**：详细的错误日志便于调试