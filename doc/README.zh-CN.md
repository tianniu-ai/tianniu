# TianNiu 文档

[English](README.md) | [中文](README.zh-CN.md)

欢迎来到 TianNiu 文档库。本目录包含 TianNiu AI 聊天智能体后端系统的完整文档。

## 📖 文档概览

### 入门
- **[系统概述](overview.md)** - TianNiu 及其核心能力的高层介绍
- **[架构设计](architecture.md)** - 系统架构与组件关系

### 核心模块
- **[Agent 模块](agent_module.md)** - Agent 与上下文引擎设计
- **[记忆系统](memory_system.md)** - 多级记忆管理（工作记忆/短期记忆/长期记忆）
- **[记忆系统设计](memory_system_design.md)** - 记忆系统的详细实现
- **[技能系统](skill_system.md)** - 技能管理与扩展框架
- **[工具系统](tool_system.md)** - 工具调用与执行
- **[MCP 系统](mcp_system.md)** - 模型上下文协议（Model Context Protocol）集成

### API 与数据库
- **[API 设计](api_design.md)** - REST API 设计规范
- **[API 参考](api_reference.md)** - 详细的 API 接口文档
- **[数据库设计](database_design.md)** - 数据库模式与数据模型

### 运维
- **[部署](deployment.md)** - 部署架构与最佳实践
- **[安全](security.md)** - 安全考虑与建议
- **[监控](monitoring.md)** - 监控、日志与可观测性

## 🏗️ 项目结构

```
doc/
├── README.md                 # 本文件 - 文档入口
├── overview.md               # 系统概述
├── architecture.md           # 架构设计
├── agent_module.md           # Agent 模块
├── memory_system.md          # 记忆系统概述
├── memory_system_design.md   # 记忆系统详细设计
├── skill_system.md           # 技能系统
├── tool_system.md            # 工具系统
├── mcp_system.md             # MCP 集成
├── api_design.md             # API 设计
├── api_reference.md          # API 参考
├── database_design.md        # 数据库设计
├── deployment.md             # 部署指南
├── security.md               # 安全指南
├── monitoring.md             # 监控指南
└── tianniu.png               # 系统示意图
```

## 🚀 快速导航

| 模块 | 描述 |
|--------|-------------|
| [系统概述](overview.md) | 了解 TianNiu 的功能与核心特性 |
| [架构设计](architecture.md) | 探索系统的技术架构 |
| [Agent 模块](agent_module.md) | 深入了解核心 Agent 逻辑 |
| [记忆系统](memory_system.md) | 学习多级记忆管理 |
| [API 参考](api_reference.md) | 面向开发者的详细 API 文档 |

## 📝 贡献

新增文档时：
1. 在本目录创建新的 Markdown 文件
2. 在本 README.md 中添加引用
3. 在所有文档之间保持格式一致

---

*TianNiu 文档*