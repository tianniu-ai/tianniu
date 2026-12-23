# TianNiu 后端系统设计 - MCP 系统

[English](mcp_system.md) | [中文](mcp_system.zh-CN.md)

## 1. 概述

### 1.1 目的

MCP（模型上下文协议，Model Context Protocol）系统通过标准化协议实现与外部插件的集成，从而扩展 Agent 能力。

### 1.2 设计目标

- **互操作性**：支持任何语言编写的插件
- **隔离性**：沙箱化的执行环境
- **可扩展性**：易于插件开发
- **动态加载**：无需重启即可热加载插件

### 1.3 架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           MCP Manager                                   │
│  [Plugin Management] [Process Management] [Protocol Handling]           │
├──────────────────────────────────────────────────────────────────────────┤
│                                    │                                    │
│         ┌──────────────────────────┼──────────────────────────┐         │
│         ▼                          ▼                          ▼         │
│  ┌─────────────┐         ┌─────────────┐         ┌─────────────┐       │
│  │  Python     │         │   Node.js   │         │   Rust      │       │
│  │   Plugin    │         │   Plugin    │         │   Plugin    │       │
│  └─────────────┘         └─────────────┘         └─────────────┘       │
│         │                          │                          │         │
│         └──────────────────────────┴──────────────────────────┘         │
│                                    │                                    │
│                                    ▼                                    │
│                         ┌─────────────┐                                 │
│                         │   Socket    │                                 │
│                         │  Communication│                               │
│                         └─────────────┘                                 │
└──────────────────────────────────────────────────────────────────────────┘
```

## 2. MCP 管理器

### 2.1 职责

- 插件发现和加载
- 进程生命周期管理
- 协议通信
- 错误处理和恢复

### 2.2 结构

```go
type Manager struct {
    store       McpStore
    pluginsDir  string
    plugins     map[string]*Client
    portManager *PortManager
    sync.RWMutex
}

type Client struct {
    ID       string
    Name     string
    Path     string
    Process  *os.Process
    Port     int
    Status   Status
    LastPing time.Time
}

type Status string

const (
    StatusRunning Status = "running"
    StatusStopped Status = "stopped"
    StatusError   Status = "error"
)
```

### 2.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewManager(store, pluginsDir)` | 创建新的 MCP 管理器 |
| `LoadPlugins()` | 从目录加载所有插件 |
| `StartPlugin(id)` | 启动插件进程 |
| `StopPlugin(id)` | 停止插件进程 |
| `RestartPlugin(id)` | 重启插件 |
| `CallPlugin(id, method, args)` | 调用插件方法 |
| `GetPluginStatus(id)` | 获取插件状态 |

### 2.4 插件加载

```go
func (m *Manager) LoadPlugins() error {
    m.Lock()
    defer m.Unlock()
    
    files, err := os.ReadDir(m.pluginsDir)
    if err != nil {
        return err
    }
    
    for _, file := range files {
        if file.IsDir() {
            plugin, err := m.loadPlugin(file.Name())
            if err != nil {
                log.Warnf("Failed to load plugin %s: %v", file.Name(), err)
                continue
            }
            m.plugins[plugin.ID] = plugin
        }
    }
    
    return nil
}
```

## 3. MCP 协议

### 3.1 协议规范

MCP 插件通过 Unix socket 或 TCP 上的 JSON-RPC 通信：

```json
// 请求
{
    "jsonrpc": "2.0",
    "id": "1",
    "method": "execute",
    "params": {
        "skill_name": "code_analyzer",
        "args": {
            "file_path": "/path/to/file.py"
        }
    }
}

// 响应
{
    "jsonrpc": "2.0",
    "id": "1",
    "result": {
        "success": true,
        "data": {...}
    }
}
```

### 3.2 协议方法

| 方法 | 描述 |
|--------|-------------|
| `execute` | 执行技能 |
| `list_skills` | 列出可用技能 |
| `get_skill_metadata` | 获取技能元数据 |
| `ping` | 健康检查 |

### 3.3 错误处理

```json
{
    "jsonrpc": "2.0",
    "id": "1",
    "error": {
        "code": -32601,
        "message": "Method not found",
        "data": "Skill 'unknown' not found"
    }
}
```

## 4. 插件结构

### 4.1 插件清单

每个插件必须有一个 `mcp.yaml` 清单文件：

```yaml
id: "python_skills"
name: "Python Skills"
description: "Python-based skills for TianNiu"
version: "1.0.0"
runtime: "python3"
main: "main.py"
requirements:
  - mcp>=0.1.0
```

### 4.2 插件实现

```python
from mcp import MCPPlugin

class MyPlugin(MCPPlugin):
    def __init__(self):
        super().__init__("my_plugin")
    
    def execute(self, skill_name, args):
        if skill_name == "analyze_code":
            return self.analyze_code(args)
        raise ValueError(f"Unknown skill: {skill_name}")
    
    def analyze_code(self, args):
        file_path = args.get("file_path")
        # 实现...
        return {"result": "analysis complete"}
```

### 4.3 插件目录结构

```
python_skills/
├── mcp.yaml          # 清单文件
├── main.py           # 主入口
├── requirements.txt  # 依赖
└── skills/           # 技能实现
    └── code_analyzer.py
```

## 5. 插件生命周期

### 5.1 启动流程

```
MCP Manager starts
    │
    ▼
LoadPlugins()
    │
    ▼
For each plugin:
    │
    ├─→ Parse mcp.yaml
    │
    ├─→ Allocate port
    │
    ├─→ Start process
    │       └─→ python main.py --port <port>
    │
    ├─→ Wait for ready signal
    │
    └─→ Register in plugins map
```

### 5.2 关闭流程

```
MCP Manager shutdown
    │
    ▼
For each running plugin:
    │
    ├─→ Send shutdown signal
    │
    ├─→ Wait for graceful exit (10s timeout)
    │
    └─→ Force kill if needed
```

### 5.3 健康监控

```go
func (m *Manager) MonitorPlugins() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        m.RLock()
        for _, plugin := range m.plugins {
            if plugin.Status == StatusRunning {
                go m.checkHealth(plugin)
            }
        }
        m.RUnlock()
    }
}

func (m *Manager) checkHealth(plugin *Client) {
    _, err := m.pingPlugin(plugin)
    if err != nil {
        log.Warnf("Plugin %s is unhealthy: %v", plugin.ID, err)
        plugin.Status = StatusError
    }
}
```

## 6. 端口管理

### 6.1 端口分配

```go
type PortManager struct {
    usedPorts map[int]bool
    minPort   int
    maxPort   int
    sync.Mutex
}

func (p *PortManager) AllocatePort() (int, error) {
    p.Lock()
    defer p.Unlock()
    
    for port := p.minPort; port <= p.maxPort; port++ {
        if !p.usedPorts[port] {
            p.usedPorts[port] = true
            return port, nil
        }
    }
    
    return 0, fmt.Errorf("no available ports")
}

func (p *PortManager) ReleasePort(port int) {
    p.Lock()
    defer p.Unlock()
    delete(p.usedPorts, port)
}
```

### 6.2 配置

```yaml
mcp:
  port_range:
    min: 50000
    max: 51000
```

## 7. 安全考虑

### 7.1 插件隔离

- **进程隔离**：每个插件在独立进程中运行
- **网络隔离**：插件仅通过 MCP 协议通信
- **资源限制**：CPU、内存和文件系统限制

### 7.2 认证

- **API 密钥**：插件必须向管理器认证
- **TLS 加密**：加密通信
- **访问控制**：对插件的基于角色的访问

### 7.3 输入校验

- **模式校验**：根据模式校验所有输入
- **净化**：净化输入以防止注入攻击
- **限流**：限制每个用户对插件的调用

## 8. 错误处理

### 8.1 错误类型

| 错误 | 描述 |
|-------|-------------|
| `ErrPluginNotFound` | 插件未找到 |
| `ErrPluginNotRunning` | 插件未运行 |
| `ErrPortAllocationFailed` | 端口分配失败 |
| `ErrPluginTimeout` | 插件响应超时 |
| `ErrProtocolError` | 协议消息无效 |

### 8.2 错误恢复

- **插件崩溃**：自动重启插件
- **超时**：重试或返回错误
- **协议错误**：记录并返回错误

## 9. 配置

### 9.1 MCP 配置

```yaml
mcp:
  enabled: true
  plugins_dir: ./mcp_plugins
  port_range:
    min: 50000
    max: 51000
  max_restart_attempts: 3
  restart_delay: 5s
  health_check_interval: 30s
```

### 9.2 环境变量

| 变量 | 描述 |
|----------|-------------|
| `MCP_PLUGINS_DIR` | MCP 插件目录 |
| `MCP_PORT_MIN` | 最小端口号 |
| `MCP_PORT_MAX` | 最大端口号 |

## 10. MCP 与 Agent 集成

### 10.1 技能解析

```go
func (a *Agent) resolveSkill(skillID string) (skill.ExecutableSkill, error) {
    // 1. 检查内置技能
    if skill, ok := a.skillManager.GetSkill(skillID); ok {
        return skill, nil
    }
    
    // 2. 检查 MCP 插件
    for _, client := range a.mcpClients {
        if client.Status == StatusRunning {
            skills, err := client.ListSkills()
            if err != nil {
                continue
            }
            for _, skill := range skills {
                if skill.ID == skillID {
                    return &MCPSkill{client: client, skill: skill}, nil
                }
            }
        }
    }
    
    return nil, fmt.Errorf("skill not found: %s", skillID)
}
```

### 10.2 MCP 技能执行

```go
type MCPSkill struct {
    client *mcp.Client
    skill  SkillMetadata
}

func (s *MCPSkill) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    result, err := s.client.Call(ctx, "execute", map[string]interface{}{
        "skill_name": s.skill.ID,
        "args":       args,
    })
    if err != nil {
        return nil, err
    }
    
    return result, nil
}
```