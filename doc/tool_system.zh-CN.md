# TianNiu 后端系统设计 - 工具系统

[English](tool_system.md) | [中文](tool_system.zh-CN.md)

## 1. 概述

### 1.1 目的

工具系统提供与系统及外部服务交互的内置工具，使 Agent 能够执行实际操作。

### 1.2 设计目标

- **简单性**：易于使用和扩展
- **安全性**：安全的执行环境
- **一致性**：工具之间统一的接口
- **可扩展性**：基于插件的架构

### 1.3 工具接口

```go
type Tool interface {
    Name() string
    Description() string
    Parameters() []Parameter
    Execute(ctx context.Context, args map[string]interface{}) (interface{}, error)
}

type Parameter struct {
    Name        string
    Type        string
    Description string
    Required    bool
}
```

## 2. 工具注册表

### 2.1 职责

- 工具注册和发现
- 工具元数据管理
- 工具执行协调

### 2.2 结构

```go
type Registry struct {
    tools map[string]Tool
    sync.RWMutex
}
```

### 2.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewRegistry()` | 创建新的工具注册表 |
| `Register(tool)` | 注册新工具 |
| `Get(name)` | 按名称获取工具 |
| `List()` | 列出所有已注册工具 |
| `Execute(name, args)` | 执行工具 |

### 2.4 注册流程

```go
func (r *Registry) Register(tool Tool) {
    r.Lock()
    defer r.Unlock()
    r.tools[tool.Name()] = tool
}
```

## 3. 内置工具

### 3.1 Bash 工具

**职责**：执行 Shell 命令

```go
type BashTool struct {
    workingDir string
}

func (b *BashTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    command, ok := args["command"].(string)
    if !ok {
        return nil, fmt.Errorf("command is required")
    }
    
    cmd := exec.CommandContext(ctx, "bash", "-c", command)
    cmd.Dir = b.workingDir
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        return string(output), fmt.Errorf("command failed: %w", err)
    }
    
    return string(output), nil
}
```

**配置**：
```yaml
bash_tool:
  enabled: true
  working_dir: /workspace
  allowed_commands:
    - ls
    - cat
    - grep
    - git
```

### 3.2 文件工具

**职责**：文件操作（读取、写入、删除）

```go
type FileTool struct{}

func (f *FileTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    action, ok := args["action"].(string)
    if !ok {
        return nil, fmt.Errorf("action is required")
    }
    
    switch action {
    case "read":
        return f.readFile(args)
    case "write":
        return f.writeFile(args)
    case "delete":
        return f.deleteFile(args)
    default:
        return nil, fmt.Errorf("unknown action: %s", action)
    }
}
```

**支持的操作**：
| 操作 | 描述 |
|--------|-------------|
| `read` | 读取文件内容 |
| `write` | 向文件写入内容 |
| `delete` | 删除文件 |
| `list` | 列出目录内容 |

### 3.3 网页搜索工具

**职责**：搜索网页信息

```go
type WebSearchTool struct {
    apiKey string
}

func (w *WebSearchTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    query, ok := args["query"].(string)
    if !ok {
        return nil, fmt.Errorf("query is required")
    }
    
    results, err := w.search(ctx, query)
    if err != nil {
        return nil, err
    }
    
    return results, nil
}
```

### 3.4 计算器工具

**职责**：执行数学计算

```go
type CalculatorTool struct{}

func (c *CalculatorTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    expression, ok := args["expression"].(string)
    if !ok {
        return nil, fmt.Errorf("expression is required")
    }
    
    result, err := evaluateExpression(expression)
    if err != nil {
        return nil, err
    }
    
    return result, nil
}
```

### 3.5 Python 运行器工具

**职责**：执行 Python 代码

```go
type PythonRunnerTool struct{}

func (p *PythonRunnerTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    code, ok := args["code"].(string)
    if !ok {
        return nil, fmt.Errorf("code is required")
    }
    
    result, err := p.executePython(ctx, code)
    if err != nil {
        return nil, err
    }
    
    return result, nil
}
```

## 4. 工具执行流程

```
LLM generates tool call
    │
    ▼
ToolRegistry.Get(toolName)
    │
    ▼
Tool.Validate(args)
    │
    ├─→ [Invalid] → Return error
    │
    └─→ [Valid] → Continue
    │
    ▼
Tool.Execute(ctx, args)
    │
    ├─→ [Success] → Return result
    │
    └─→ [Error] → Return error with details
    │
    ▼
Format result for LLM
    │
    ▼
Return to Agent
```

## 5. 安全考虑

### 5.1 输入校验

- **命令净化**：防止命令注入
- **路径校验**：防止路径遍历
- **资源限制**：限制执行时间和内存

### 5.2 沙箱环境

- **隔离文件系统**：限制对特定目录的访问
- **网络限制**：控制外部网络访问
- **进程隔离**：在隔离进程中运行工具

### 5.3 权限模型

| 角色 | 权限 |
|------|-------------|
| **管理员** | 对所有工具的完全访问 |
| **用户** | 基于角色的有限访问 |
| **访客** | 只读操作 |

### 5.4 允许的命令

```yaml
security:
  allowed_commands:
    - ls
    - cat
    - grep
    - git
    - python
    - go
  allowed_directories:
    - /workspace
    - /tmp
  blocked_commands:
    - rm
    - sudo
    - chmod
```

## 6. 错误处理

### 6.1 错误类型

| 错误 | 描述 |
|-------|-------------|
| `ErrToolNotFound` | 工具未找到 |
| `ErrInvalidArgs` | 参数无效 |
| `ErrExecutionFailed` | 执行失败 |
| `ErrTimeout` | 执行超时 |
| `ErrPermissionDenied` | 权限被拒绝 |

### 6.2 错误恢复

- **超时**：终止进程并返回超时错误
- **权限拒绝**：返回权限错误
- **未知错误**：记录详细信息并返回通用错误

## 7. 配置

### 7.1 工具配置

```yaml
tools:
  bash:
    enabled: true
    working_dir: /workspace
  file:
    enabled: true
    allowed_directories:
      - /workspace
      - /tmp
  web_search:
    enabled: true
    api_key: ${SEARCH_API_KEY}
  calculator:
    enabled: true
  python_runner:
    enabled: true
```

### 7.2 环境变量

| 变量 | 描述 |
|----------|-------------|
| `TOOL_BASH_WORKING_DIR` | bash 的默认工作目录 |
| `SEARCH_API_KEY` | 网页搜索的 API 密钥 |

## 8. 工具与 Agent 集成

### 8.1 Agent 中的工具注册

```go
func NewAgent(modelConf shared.ModelConfig, systemPrompt string, 
              tools []tool.Tool, mcpClients []*mcp.Client, engine *context.Engine) *Agent {
    // 在注册表中注册工具
    registry := tool.NewRegistry()
    for _, t := range tools {
        registry.Register(t)
    }
    
    return &Agent{
        modelConf:    modelConf,
        systemPrompt: systemPrompt,
        tools:        tools,
        mcpClients:   mcpClients,
        engine:       engine,
    }
}
```

### 8.2 对话中的工具调用

```go
func (a *Agent) ExecuteTool(ctx context.Context, toolCall shared.ToolCall) (interface{}, error) {
    tool := a.findTool(toolCall.Tool)
    if tool == nil {
        return nil, fmt.Errorf("tool not found: %s", toolCall.Tool)
    }
    
    args := toolCall.ToArgs()
    result, err := tool.Execute(ctx, args)
    if err != nil {
        return nil, fmt.Errorf("tool execution failed: %w", err)
    }
    
    return result, nil
}
```

## 9. 扩展工具系统

### 9.1 创建新工具

```go
type MyTool struct{}

func (m *MyTool) Name() string {
    return "my_tool"
}

func (m *MyTool) Description() string {
    return "My custom tool"
}

func (m *MyTool) Parameters() []tool.Parameter {
    return []tool.Parameter{
        {
            Name:        "param1",
            Type:        "string",
            Description: "First parameter",
            Required:    true,
        },
    }
}

func (m *MyTool) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    param1, ok := args["param1"].(string)
    if !ok {
        return nil, fmt.Errorf("param1 is required")
    }
    
    // 实现工具逻辑
    return fmt.Sprintf("Result: %s", param1), nil
}
```

### 9.2 注册工具

```go
registry := tool.NewRegistry()
registry.Register(&MyTool{})
```