# TianNiu 后端系统设计 - 数据库设计

[English](database_design.md) | [中文](database_design.zh-CN.md)

## 1. 概述

### 1.1 数据库组件

| 组件 | 数据库 | 用途 |
|-----------|----------|---------|
| **主数据库** | PostgreSQL | 对话历史、用户数据、技能元数据 |
| **缓存** | Redis | 会话管理、短期缓存 |
| **向量数据库** | PostgreSQL + pgvector | 长期记忆存储和检索 |

### 1.2 ER 图

```
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│  users       │      │conversations │      │   messages   │
├──────────────┤      ├──────────────┤      ├──────────────┤
│ id (PK)      │◄─────│ id (PK)      │◄─────│ id (PK)      │
│ name         │      │ user_id (FK) │      │ conv_id (FK) │
│ email        │      │ title        │      │ role         │
│ created_at   │      │ created_at   │      │ content      │
└──────────────┘      │ updated_at   │      │ created_at   │
                      └──────────────┘      └──────────────┘

┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│   skills     │      │ user_skills  │      │  mcp_plugins │
├──────────────┤      ├──────────────┤      ├──────────────┤
│ id (PK)      │◄─────│ user_id (FK) │      │ id (PK)      │
│ name         │      │ skill_id(FK) │      │ name         │
│ description  │      │ enabled      │      │ path         │
│ version      │      └──────────────┘      │ port         │
│ enabled      │                           │ status       │
└──────────────┘                           └──────────────┘

┌─────────────────────┐
│  memory_chunks      │
├─────────────────────┤
│ id (PK)             │
│ user_id             │
│ conversation_id     │
│ content             │
│ summary             │
│ embedding (vector)  │
│ round_number        │
│ created_at          │
└─────────────────────┘
```

## 2. PostgreSQL 模式

### 2.1 用户表

```sql
CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    role VARCHAR(20) DEFAULT 'user',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
```

### 2.2 对话表

```sql
CREATE TABLE conversations (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_conversations_user_id ON conversations(user_id);
CREATE INDEX idx_conversations_status ON conversations(status);
CREATE INDEX idx_conversations_updated_at ON conversations(updated_at);
```

### 2.3 消息表

```sql
CREATE TABLE messages (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id VARCHAR(36) NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    token_count INTEGER DEFAULT 0,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX idx_messages_role ON messages(role);
CREATE INDEX idx_messages_created_at ON messages(created_at);
```

### 2.4 技能表

```sql
CREATE TABLE skills (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    version VARCHAR(20) DEFAULT '1.0.0',
    path VARCHAR(255),
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_skills_name ON skills(name);
CREATE INDEX idx_skills_enabled ON skills(enabled);
```

### 2.5 用户技能表

```sql
CREATE TABLE user_skills (
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    skill_id VARCHAR(36) NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    enabled BOOLEAN DEFAULT true,
    PRIMARY KEY (user_id, skill_id)
);

CREATE INDEX idx_user_skills_user_id ON user_skills(user_id);
CREATE INDEX idx_user_skills_skill_id ON user_skills(skill_id);
```

### 2.6 MCP 插件表

```sql
CREATE TABLE mcp_plugins (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    path VARCHAR(255) NOT NULL,
    port INTEGER,
    status VARCHAR(20) DEFAULT 'stopped',
    last_started_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_mcp_plugins_name ON mcp_plugins(name);
CREATE INDEX idx_mcp_plugins_status ON mcp_plugins(status);
```

### 2.7 记忆块表（向量数据库）

```sql
-- 启用 pgvector 扩展
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE memory_chunks (
    id VARCHAR(36) PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(36) NOT NULL,
    conversation_id VARCHAR(36),
    content TEXT NOT NULL,
    summary TEXT,
    embedding vector(1536) NOT NULL,
    round_number INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_memory_chunks_user_id ON memory_chunks(user_id);
CREATE INDEX idx_memory_chunks_conversation_id ON memory_chunks(conversation_id);
CREATE INDEX idx_memory_chunks_embedding ON memory_chunks USING hnsw(embedding vector_cosine_ops);
```

## 3. 仓库层

### 3.1 仓库接口

```go
type Store interface {
    // 对话操作
    CreateConversation(ctx context.Context, conv *Conversation) error
    GetConversation(ctx context.Context, id string) (*Conversation, error)
    ListConversations(ctx context.Context, userId string, limit, offset int) ([]*Conversation, error)
    UpdateConversation(ctx context.Context, conv *Conversation) error
    DeleteConversation(ctx context.Context, id string) error
    
    // 消息操作
    CreateMessage(ctx context.Context, msg *Message) error
    GetMessages(ctx context.Context, conversationId string, limit, offset int) ([]*Message, error)
    DeleteMessages(ctx context.Context, conversationId string) error
    
    // 技能操作
    CreateSkill(ctx context.Context, skill *Skill) error
    GetSkill(ctx context.Context, id string) (*Skill, error)
    ListSkills(ctx context.Context) ([]*Skill, error)
    UpdateSkill(ctx context.Context, skill *Skill) error
    DeleteSkill(ctx context.Context, id string) error
    
    // 用户-技能操作
    AddUserSkill(ctx context.Context, userId, skillId string) error
    RemoveUserSkill(ctx context.Context, userId, skillId string) error
    GetUserSkills(ctx context.Context, userId string) ([]*Skill, error)
}
```

### 3.2 SQL Store 实现

```go
type SQLStore struct {
    db *sql.DB
}

func NewSQLStore(db *sql.DB) *SQLStore {
    return &SQLStore{db: db}
}
```

## 4. Redis 模式

### 4.1 键结构

| 键模式 | 描述 | TTL |
|-------------|-------------|-----|
| `user:{userId}:sessions` | 用户活跃会话 | 1 小时 |
| `conv:{convId}:context` | 对话上下文 | 5 分钟 |
| `memory:{userId}:shortterm` | 短期记忆缓存 | 5 分钟 |
| `rate_limit:{userId}` | 限流计数器 | 1 分钟 |
| `embedding:{hash}` | 嵌入缓存 | 24 小时 |

### 4.2 会话管理

```go
func (r *RedisCache) SetSession(ctx context.Context, userId, sessionId string, data interface{}) error {
    key := fmt.Sprintf("user:%s:sessions:%s", userId, sessionId)
    value, err := json.Marshal(data)
    if err != nil {
        return err
    }
    return r.client.Set(ctx, key, value, time.Hour).Err()
}

func (r *RedisCache) GetSession(ctx context.Context, userId, sessionId string) (interface{}, error) {
    key := fmt.Sprintf("user:%s:sessions:%s", userId, sessionId)
    value, err := r.client.Get(ctx, key).Result()
    if err != nil {
        return nil, err
    }
    var data interface{}
    return data, json.Unmarshal([]byte(value), &data)
}
```

### 4.3 限流

```go
func (r *RedisCache) CheckRateLimit(ctx context.Context, userId string, limit int) (bool, error) {
    key := fmt.Sprintf("rate_limit:%s", userId)
    count, err := r.client.Incr(ctx, key).Result()
    if err != nil {
        return false, err
    }
    if count == 1 {
        r.client.Expire(ctx, key, time.Minute)
    }
    return count <= int64(limit), nil
}
```

## 5. 向量数据库操作

### 5.1 向量存储接口

```go
type VectorStore interface {
    Insert(ctx context.Context, userId, conversationId string, 
           content, summary string, embedding Vector, roundNumber int) error
    Search(ctx context.Context, userId string, queryEmbedding Vector, topK int) ([]MemoryChunk, error)
    Delete(ctx context.Context, userId, conversationId string) error
}
```

### 5.2 PGVector 实现

```go
type PGVectorStore struct {
    db *sql.DB
}

func (p *PGVectorStore) Search(ctx context.Context, userId string, 
                               queryEmbedding Vector, topK int) ([]MemoryChunk, error) {
    query := `
        SELECT id, user_id, conversation_id, content, summary, round_number, created_at
        FROM memory_chunks
        WHERE user_id = $1
        ORDER BY embedding <-> $2
        LIMIT $3
    `
    
    rows, err := p.db.QueryContext(ctx, query, userId, queryEmbedding, topK)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var chunks []MemoryChunk
    for rows.Next() {
        var chunk MemoryChunk
        if err := rows.Scan(&chunk.ID, &chunk.UserID, &chunk.ConversationID,
                           &chunk.Content, &chunk.Summary, &chunk.RoundNumber, &chunk.CreatedAt); err != nil {
            return nil, err
        }
        chunks = append(chunks, chunk)
    }
    
    return chunks, nil
}
```

## 6. 数据访问模式

### 6.1 对话流程

```
Create Conversation
    │
    ├─→ Begin transaction
    │
    ├─→ INSERT INTO conversations
    │
    └─→ Commit

Add Message
    │
    ├─→ Begin transaction
    │
    ├─→ INSERT INTO messages
    │
    ├─→ UPDATE conversations SET updated_at = NOW()
    │
    └─→ Commit

Get Conversation with Messages
    │
    ├─→ SELECT * FROM conversations WHERE id = $1
    │
    └─→ SELECT * FROM messages WHERE conversation_id = $1 ORDER BY created_at
```

### 6.2 记忆流程

```
Save Memory Chunk
    │
    ├─→ Generate summary (LLM)
    │
    ├─→ Generate embedding
    │
    └─→ INSERT INTO memory_chunks

Retrieve Memory
    │
    ├─→ Generate query embedding
    │
    ├─→ SELECT * FROM memory_chunks WHERE user_id = $1 ORDER BY embedding <-> $2 LIMIT $3
    │
    └─→ Rerank results
```

## 7. 数据库配置

### 7.1 连接池

```yaml
database:
  host: localhost
  port: 5432
  user: admin
  password: password
  database: tianniu
  pool_size: 20
  max_idle_conns: 10
  conn_max_lifetime: 30m
```

### 7.2 Redis 配置

```yaml
redis:
  address: localhost:6379
  password: ""
  db: 0
  pool_size: 10
```

## 8. 迁移策略

### 8.1 迁移文件

```
migrations/
├── 001_create_users.sql
├── 002_create_conversations.sql
├── 003_create_messages.sql
├── 004_create_skills.sql
├── 005_create_user_skills.sql
├── 006_create_mcp_plugins.sql
└── 007_create_memory_chunks.sql
```

### 8.2 迁移执行

```go
func RunMigrations(db *sql.DB) error {
    migrator, err := migrate.NewWithDatabaseInstance(
        "file://migrations",
        "postgres",
        migrate.PostgresInstance(db),
    )
    if err != nil {
        return err
    }
    
    return migrator.Up()
}
```

## 9. 备份策略

### 9.1 自动备份

- **每日备份**：凌晨 2 点进行完整数据库备份
- **增量备份**：每小时
- **保留**：本地保留 7 天，云存储保留 30 天

### 9.2 备份命令

```bash
# 完整备份
pg_dump -U admin -d tianniu -f backup_$(date +%Y%m%d).sql

# 恢复
psql -U admin -d tianniu -f backup_20240101.sql
```