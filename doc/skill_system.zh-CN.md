# TianNiu 后端系统设计 - 技能系统

[English](skill_system.md) | [中文](skill_system.zh-CN.md)

## 1. 概述

### 1.1 目的

技能系统提供基于插件的框架，通过模块化、可复用的技能扩展 Agent 能力。

### 1.2 设计目标

- **可扩展性**：允许第三方技能开发
- **隔离性**：沙箱化的执行环境
- **安全性**：基于权限的访问控制
- **可发现性**：自动技能发现和注册

### 1.3 架构

```
┌──────────────────────────────────────────────────────────────────────────┐
│                           Skill Manager                                │
│  [Skill Discovery] [Loading] [Execution] [Lifecycle Management]        │
├──────────────────────────────────────────────────────────────────────────┤
│                                    │                                    │
│         ┌──────────────────────────┼──────────────────────────┐         │
│         ▼                          ▼                          ▼         │
│  ┌─────────────┐         ┌─────────────┐         ┌─────────────┐       │
│  │  Built-in   │         │  User       │         │   MCP       │       │
│  │   Skills    │         │  Installed  │         │  Skills     │       │
│  └─────────────┘         └─────────────┘         └─────────────┘       │
│         │                          │                          │         │
│         └──────────────────────────┴──────────────────────────┘         │
│                                    │                                    │
│                                    ▼                                    │
│                         ┌─────────────┐                                 │
│                         │  Tool       │                                 │
│                         │  Registry   │                                 │
│                         └─────────────┘                                 │
└──────────────────────────────────────────────────────────────────────────┘
```

## 2. 技能管理器

### 2.1 职责

- 技能发现和加载
- 技能生命周期管理
- 技能执行协调
- 用户特定技能管理

### 2.2 结构

```go
type Manager struct {
    store      SkillStore
    skillsDir  string
    skills     map[string]*Skill
    userSkills map[string][]string  // key: userId, value: skill IDs
    sync.RWMutex
}

type Skill struct {
    ID          string
    Name        string
    Description string
    Version     string
    Tool        tool.Tool
    Enabled     bool
    UserID      string
}
```

### 2.3 关键方法

| 方法 | 描述 |
|--------|-------------|
| `NewManager(store, skillsDir)` | 创建新的技能管理器 |
| `LoadSkills()` | 从目录加载所有技能 |
| `GetSkill(id)` | 按 ID 获取技能 |
| `GetUserSkills(userId)` | 获取为用户启用的技能 |
| `EnableSkill(userId, skillId)` | 为用户启用技能 |
| `DisableSkill(userId, skillId)` | 为用户禁用技能 |
| `InstallSkill(skillArchive)` | 安装新技能 |
| `UninstallSkill(skillId)` | 卸载技能 |

### 2.4 技能加载

```go
func (m *Manager) LoadSkills() error {
    m.Lock()
    defer m.Unlock()
    
    files, err := os.ReadDir(m.skillsDir)
    if err != nil {
        return err
    }
    
    for _, file := range files {
        if file.IsDir() {
            skill, err := m.loadSkillFromDir(file.Name())
            if err != nil {
                log.Warnf("Failed to load skill %s: %v", file.Name(), err)
                continue
            }
            m.skills[skill.ID] = skill
        }
    }
    
    return nil
}
```

## 3. 技能结构

### 3.1 技能清单

每个技能必须有一个 `skill.yaml` 清单文件：

```yaml
id: "code_analyzer"
name: "Code Analyzer"
description: "Analyze and understand code files"
version: "1.0.0"
author: "TianNiu Team"
requirements:
  - python >= 3.8
dependencies:
  - ast
  - json
```

### 3.2 技能实现

技能可以使用多种语言实现：
- Go（内置）
- Python（通过 MCP）
- JavaScript（通过 MCP）

### 3.3 技能执行接口

```go
type ExecutableSkill interface {
    Execute(ctx context.Context, args map[string]interface{}) (interface{}, error)
    GetMetadata() SkillMetadata
}
```

## 4. 技能存储

### 4.1 接口

```go
type SkillStore interface {
    Save(ctx context.Context, skill *Skill) error
    Get(ctx context.Context, id string) (*Skill, error)
    List(ctx context.Context) ([]*Skill, error)
    Delete(ctx context.Context, id string) error
    GetUserSkills(ctx context.Context, userId string) ([]*Skill, error)
    AddUserSkill(ctx context.Context, userId, skillId string) error
    RemoveUserSkill(ctx context.Context, userId, skillId string) error
}
```

### 4.2 数据库模式

```sql
CREATE TABLE skills (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    version VARCHAR(20),
    path VARCHAR(255),
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_skills (
    user_id VARCHAR(36),
    skill_id VARCHAR(36),
    enabled BOOLEAN DEFAULT true,
    PRIMARY KEY (user_id, skill_id),
    FOREIGN KEY (skill_id) REFERENCES skills(id)
);
```

## 5. 技能执行流程

### 5.1 执行流水线

```
Agent receives LLM response with tool call
    │
    ▼
SkillManager.GetSkill(skillId)
    │
    ▼
Skill.Validate(args)
    │
    ├─→ [Valid] → Continue
    │
    └─→ [Invalid] → Return error
    │
    ▼
Skill.Execute(ctx, args)
    │
    ├─→ [Built-in] → Direct execution
    │
    └─→ [MCP] → MCP Client call
    │
    ▼
Return result to Agent
    │
    ▼
Agent processes result and continues conversation
```

### 5.2 技能校验

```go
func (s *Skill) Validate(args map[string]interface{}) error {
    // 1. 检查必需参数
    required := []string{"file_path"}
    for _, param := range required {
        if _, ok := args[param]; !ok {
            return fmt.Errorf("missing required parameter: %s", param)
        }
    }
    
    // 2. 校验参数类型
    if _, ok := args["file_path"].(string); !ok {
        return fmt.Errorf("file_path must be string")
    }
    
    return nil
}
```

## 6. 内置技能

### 6.1 代码分析技能

| 技能 | 描述 |
|-------|-------------|
| **CodeAnalyzer** | 分析代码结构和依赖 |
| **BugDetector** | 检测代码中的潜在缺陷 |
| **CodeOptimizer** | 建议代码优化 |
| **DocGenerator** | 为代码生成文档 |

### 6.2 文件操作技能

| 技能 | 描述 |
|-------|-------------|
| **FileReader** | 读取文件内容 |
| **FileWriter** | 向文件写入内容 |
| **FileSearch** | 搜索文件 |
| **DirectoryList** | 列出目录内容 |

### 6.3 开发技能

| 技能 | 描述 |
|-------|-------------|
| **GitSkill** | Git 操作 |
| **BuildSkill** | 构建项目 |
| **TestRunner** | 运行测试 |
| **DependencyManager** | 管理依赖 |

## 7. 技能安装

### 7.1 安装流程

```
User uploads skill archive
    │
    ▼
Validate archive structure
    │
    ├─→ [Invalid] → Return error
    │
    └─→ [Valid] → Continue
    │
    ▼
Extract archive to skills directory
    │
    ▼
Parse skill.yaml manifest
    │
    ▼
Register in database
    │
    ▼
Load skill into memory
    │
    ▼
Return success
```

### 7.2 压缩包结构

```
skill_archive.zip/
├── skill.yaml          # 清单文件
├── main.py             # 主实现
├── requirements.txt    # 依赖
└── README.md           # 文档
```

## 8. 安全考虑

### 8.1 权限模型

| 角色 | 权限 |
|------|-------------|
| **管理员** | 安装、卸载、启用、禁用所有技能 |
| **用户** | 为个人使用启用/禁用技能 |
| **访客** | 对公共技能只读访问 |

### 8.2 沙箱化

- **文件系统限制**：限制对特定目录的访问
- **网络限制**：仅允许批准的外部调用
- **资源限制**：每次执行的 CPU、内存和时间限制

### 8.3 输入净化

- 执行前校验所有输入
- 净化文件路径以防止路径遍历
- 限制命令执行为批准的命令

## 9. 配置

### 9.1 配置结构

```yaml
skill:
  enabled: true
  skills_dir: ./skills
  max_execution_time: 30s
  sandbox_enabled: true
  allowed_directories:
    - /workspace
    - /tmp
```

### 9.2 环境变量

| 变量 | 描述 |
|----------|-------------|
| `SKILLS_DIR` | 技能安装目录 |
| `SKILL_MAX_EXEC_TIME` | 每个技能的最大执行时间 |
| `SKILL_SANDBOX_ENABLED` | 启用沙箱模式 |

## 10. 错误处理

### 10.1 错误类型

| 错误 | 描述 |
|-------|-------------|
| `ErrSkillNotFound` | 技能未找到 |
| `ErrSkillDisabled` | 技能已禁用 |
| `ErrInvalidArgs` | 参数无效 |
| `ErrExecutionTimeout` | 执行超时 |
| `ErrPermissionDenied` | 权限被拒绝 |

### 10.2 错误恢复

- **超时**：终止进程并返回超时错误
- **崩溃**：记录错误并返回优雅的错误消息
- **权限拒绝**：返回权限错误