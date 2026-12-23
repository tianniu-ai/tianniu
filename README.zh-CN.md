# TianNiu

[English](README.md) | [中文](README.zh-CN.md)

> 一个使用 Go 构建的轻量级 AI 聊天智能体后端，支持流式消息处理、工具调用、MCP 集成和多级记忆管理。

[![Go Version](https://img.shields.io/badge/go-1.26.4-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen)]()

## 🚀 功能特性

### 核心能力
- ✅ **智能对话**：流畅的 AI 模型交互，支持流式响应
- ✅ **多线程管理**：创建、重命名和删除对话线程
- ✅ **流式消息**：通过服务器发送事件（SSE）实时传递消息
- ✅ **工具调用**：AI 可调用外部工具获取信息
- ✅ **MCP 集成**：连接任意兼容 MCP 的工具服务器（stdio / HTTP）
- ✅ **记忆系统**：多级记忆管理（工作记忆 / 短期记忆 / 长期记忆）

### 安全与认证
- ✅ **JWT 认证**：用户注册、登录以及基于令牌的访问控制
- ✅ **Bash 工具**：执行带内置安全限制的 Shell 命令
- ✅ **上下文管理**：自动消息摘要和内容卸载

### 可扩展性
- ✅ **技能管理**：安装、卸载和管理技能
- ✅ **MCP 服务器管理**：安装和管理 MCP 服务器
- ✅ **多数据库支持**：SQLite、PostgreSQL 和 MySQL

### 规划中的功能
- [ ] **文件处理**：支持文件上传和分析（RAG）
- [ ] **消息编辑**：编辑和撤回已发送的消息
- [ ] **消息搜索**：搜索历史消息
- [ ] **对话导出**：以 JSON/Markdown 格式导出聊天记录
- [ ] **参数调优**：自定义 temperature、max tokens 等参数
- [ ] **网络搜索**：实时互联网搜索能力
- [ ] **多模态支持**：图像生成与理解
- [ ] **语音能力**：语音转文字和文字转语音

## 🛠️ 技术栈

### 后端
| 组件 | 技术 |
|-----------|------------|
| 语言 | Go 1.26.4 |
| 框架 | Gin |
| LLM SDK | OpenAI Go SDK v3 |
| MCP SDK | MCP Go SDK v1 |
| ORM | GORM |
| 数据库 | SQLite / PostgreSQL / MySQL |
| 认证 | JWT (golang-jwt/v5) |

### 记忆系统
- **工作记忆**：内存环形缓冲区（最多 100 条消息）
- **短期记忆**：数据库支持，批量更新
- **长期记忆**：向量数据库（PostgreSQL + pgvector）语义检索

## 📦 安装

### 前置条件
- Go 1.26.4+
- PostgreSQL 16+（生产环境，需启用 pgvector 扩展）
- Redis 7+（用于缓存）

### 快速开始

1. **克隆仓库**
```bash
git clone https://github.com/tianniu-ai/tianniu.git
cd tianniu
```

2. **安装依赖**
```bash
go mod download
```

3. **配置应用**
```bash
cp config.example.yaml config.yaml
```

编辑 `config.yaml`，填写你的 LLM 提供商和数据库设置。

4. **启动后端**
```bash
go run ./tianniu/main.go
```

服务运行在 `http://localhost:8006`。

### 环境变量

| 变量 | 描述 | 默认值 |
|----------|-------------|---------|
| `DB_TYPE` | 数据库类型（`sqlite`、`postgres`、`mysql`） | `sqlite` |
| `DB_DSN` | 数据库连接字符串 | `test.db` |
| `JWT_SECRET` | JWT 令牌签名密钥（≥16 字节） | `tian-niu-dev-secret-change-in-production` |
| `GIN_MODE` | Gin 运行模式（`debug`/`release`） | `debug` |
| `FRONT_MODEL_API_KEY` | 前端 LLM 模型的 API 密钥 | - |
| `BACK_MODEL_API_KEY` | 后端 LLM 模型的 API 密钥（可选） | - |

## 🗄️ 数据库配置

### SQLite（开发环境）
```yaml
database:
  type: "sqlite"
  dsn: "test.db"
```

### PostgreSQL（生产环境）
```yaml
database:
  type: "postgres"
  dsn: "host=localhost port=5432 user=postgres password=postgres dbname=tianniu sslmode=disable"
```

### MySQL
```yaml
database:
  type: "mysql"
  dsn: "user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
```

### 向量数据库（长期记忆）

如需启用带语义检索的长期记忆，开启向量数据库：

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
```

## 🔌 MCP 服务器配置

MCP（模型上下文协议）允许智能体使用外部工具服务器。在 `mcp-server.json` 中配置：

**Stdio 传输**（本地进程）：
```json
{
  "filesystem": {
    "command": "npx",
    "args": ["-y", "@modelcontextprotocol/server-filesystem", "/path/to/dir"]
  }
}
```

**HTTP 传输**（远程服务器）：
```json
{
  "remote-api": {
    "type": "http",
    "url": "http://localhost:3001/mcp",
    "headers": {
      "Authorization": "Bearer token"
    }
  }
}
```

## 🧠 支持的模型

| 提供商 | 模型 |
|----------|--------|
| OpenAI | gpt-4o, gpt-4o-mini, gpt-4-turbo, gpt-5.2 |
| DeepSeek | deepseek-chat, deepseek-reasoner |
| 智谱 AI | GLM-5.2, GLM-4, GLM-4.6V |
| Qwen | QwQ, Qwen3 |
| 自定义 | 任意兼容 OpenAI API 格式的模型 |

## 🔌 API 文档

详细的 API 文档请参阅 [API Reference](doc/api_reference.md)。

### 关键接口摘要

| 分类 | 接口 |
|----------|-----------|
| **认证** | `/api/user/register`, `/api/user/login` |
| **对话** | `/api/conversation`, `/api/conversation/:id/message` |
| **技能** | `/api/skills`, `/api/skills/:id/enable` |
| **MCP 服务器** | `/api/mcps`, `/api/mcps/:id/enable` |
| **健康检查** | `/health`, `/metrics` |

## 📁 项目结构

```
tianniu/
├── tianniu/                    # 主应用入口
│   └── main.go                 # 应用入口点
├── pkg/                        # 包目录
│   ├── agent/                  # 核心智能体逻辑
│   │   ├── agent.go            # 智能体实现
│   │   ├── manager.go          # 智能体生命周期管理
│   │   ├── context/            # 对话上下文
│   │   ├── memory/             # 记忆系统
│   │   ├── llm/                # LLM 客户端
│   │   ├── skill/              # 技能系统
│   │   ├── tool/               # 工具实现
│   │   └── mcp/                # MCP 集成
│   ├── repository/             # 数据访问层
│   ├── server/                 # API 服务器
│   ├── shared/                 # 共享工具
│   └── rag/                    # RAG 组件
├── config.example.yaml         # 配置模板
├── doc/                        # 文档
│   ├── overview.md             # 系统概述
│   ├── architecture.md         # 架构设计
│   ├── agent_module.md         # 智能体模块设计
│   ├── memory_system.md        # 记忆系统设计
│   └── ...                     # 其他设计文档
└── go.mod                      # Go 依赖
```

## 📚 文档

完整文档请参阅 [文档中心](doc/README.md)。

| 文档 | 描述 |
|----------|-------------|
| `doc/README.md` | 文档入口 |
| `doc/overview.md` | 系统概述和设计原则 |
| `doc/architecture.md` | 高层架构设计 |
| `doc/agent_module.md` | 智能体和上下文引擎设计 |
| `doc/memory_system.md` | 多级记忆系统设计 |
| `doc/skill_system.md` | 技能系统设计 |
| `doc/tool_system.md` | 工具系统设计 |
| `doc/mcp_system.md` | MCP 集成设计 |
| `doc/database_design.md` | 数据库结构设计 |
| `doc/api_design.md` | REST API 设计 |
| `doc/deployment.md` | 部署架构 |
| `doc/security.md` | 安全考虑 |
| `doc/monitoring.md` | 监控与可观测性 |

## 🔧 开发

### 运行测试
```bash
go test ./...
```

### 构建
```bash
go build -o tianniu ./tianniu/main.go
```

### Docker
```bash
docker build -t tianniu .
docker run -p 8006:8006 tianniu
```

## 🤝 贡献

欢迎社区贡献！

### 如何贡献
1. Fork 仓库
2. 创建功能分支（`git checkout -b feature/my-feature`）
3. 提交更改（`git commit -am 'Add my feature'`）
4. 推送到分支（`git push origin feature/my-feature`）
5. 创建 Pull Request

### 代码规范
- 遵循 Go 编码规范（`go fmt`）
- 为新功能编写单元测试
- 为新功能添加文档
- 使用有意义的提交信息

## 📋 许可证

本项目基于 MIT 许可证发布 - 详情请参阅 [LICENSE](LICENSE) 文件。

## 📞 联系方式

如有问题或需要支持，请在 GitHub 上提交 issue 或联系开发团队。

---

**TianNiu** - 为 AI 驱动的对话而生 ❤️