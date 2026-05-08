# Short URL Service

一个高性能的短链接服务，支持短码生成、访问跳转、点击统计、过期时间和点击次数限制等功能。

## 技术栈

- **语言**: Go 1.21+
- **Web 框架**: Chi Router
- **数据库**: PostgreSQL (使用 pgx 直连，无 ORM)
- **缓存**: Redis
- **容器化**: Docker & Docker Compose

## 功能特性

- 生成短码（支持 Base62 哈希和 Snowflake 两种算法）
- 访问 `/ {短码}` 自动 302 重定向
- 查询短码的点击量和创建时间
- 设置过期时间和点击次数上限
- 批量删除用户创建的所有短链
- 同一个用户的相同长 URL 复用已有短码
- Redis 原子自增统计点击量，异步回写数据库

## 项目结构

```
.
├── cmd/
│   └── short-service/    # 主程序入口
│       └── main.go
├── internal/
│   ├── cache/            # Redis 缓存层
│   │   └── redis.go
│   ├── config/           # 配置管理
│   │   └── config.go
│   ├── database/         # 数据库连接
│   │   └── postgres.go
│   ├── handler/          # HTTP 处理器
│   │   └── handler.go
│   ├── model/            # 数据模型
│   │   ├── model.go
│   │   └── model_test.go
│   ├── repository/       # 数据访问层
│   │   └── short_url_repository.go
│   ├── service/          # 业务逻辑层
│   │   └── short_url_service.go
│   └── shortener/        # 短码生成器
│       ├── shortener.go
│       ├── base62.go
│       ├── base62_test.go
│       ├── snowflake.go
│       └── snowflake_test.go
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── README.md
```

## 快速开始

### 使用 Docker Compose（推荐）

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

### 手动运行

```bash
# 安装依赖
go mod download

# 运行测试
go test -v ./...

# 运行服务
go run cmd/short-service/main.go
```

## 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| SERVER_PORT | 8080 | 服务端口 |
| POSTGRES_URL | postgres://postgres:postgres@localhost:5432/short_service?sslmode=disable | PostgreSQL 连接地址 |
| REDIS_ADDR | localhost:6379 | Redis 地址 |
| REDIS_PASSWORD | (空) | Redis 密码 |
| REDIS_DB | 0 | Redis 数据库编号 |
| SHORT_CODE_LENGTH | 6 | 短码长度 |
| GENERATOR_TYPE | base62 | 短码生成器类型 (base62/snowflake) |
| WORKER_ID | 0 | Snowflake 生成器的 Worker ID (0-1023) |
| CLICK_SYNC_INTERVAL | 10s | 点击量同步到数据库的时间间隔 |

## API 接口

| 方法 | 路径 | 入参 | 出参 | 鉴权要求 |
|------|------|------|------|----------|
| POST | `/api/shorten` | **Headers**: `X-User-ID: string`<br>**Body**: `{ original_url: string, max_clicks?: int64, expires_at?: string (RFC3339) }` | `{ short_code: string, original_url: string, created_at: time }` | 需要 `X-User-ID` 请求头 |
| GET | `/{shortCode}` | **Path**: `shortCode: string` | 302 重定向到原始 URL | 无需鉴权 |
| GET | `/api/stats/{shortCode}` | **Path**: `shortCode: string` | `{ short_code: string, original_url: string, clicks: int64, created_at: time, max_clicks?: int64, expires_at?: time }` | 无需鉴权 |
| PUT | `/api/shorten/{shortCode}/limits` | **Headers**: `X-User-ID: string`<br>**Path**: `shortCode: string`<br>**Body**: `{ max_clicks?: int64, expires_at?: string (RFC3339) }` | 204 No Content | 需要 `X-User-ID` 请求头 |
| DELETE | `/api/user/urls` | **Headers**: `X-User-ID: string` | `{ deleted_count: int64 }` | 需要 `X-User-ID` 请求头 |

## 接口详细说明

### 1. 生成短码

**请求**:
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user123" \
  -d '{
    "original_url": "https://example.com",
    "max_clicks": 100,
    "expires_at": "2026-12-31T23:59:59Z"
  }'
```

**响应** (201 Created):
```json
{
  "short_code": "abc123",
  "original_url": "https://example.com",
  "created_at": "2026-05-08T10:30:00Z"
}
```

### 2. 访问短码

**请求**:
```bash
curl -L http://localhost:8080/abc123
```

**响应**:
- 302 重定向到原始 URL
- 404 Not Found（短码不存在）
- 410 Gone（已过期或达到点击上限）

### 3. 查询短码统计

**请求**:
```bash
curl http://localhost:8080/api/stats/abc123
```

**响应** (200 OK):
```json
{
  "short_code": "abc123",
  "original_url": "https://example.com",
  "clicks": 42,
  "created_at": "2026-05-08T10:30:00Z",
  "max_clicks": 100,
  "expires_at": "2026-12-31T23:59:59Z"
}
```

### 4. 更新短码限制

**请求**:
```bash
curl -X PUT http://localhost:8080/api/shorten/abc123/limits \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user123" \
  -d '{
    "max_clicks": 200,
    "expires_at": "2027-01-01T00:00:00Z"
  }'
```

**响应**:
- 204 No Content（成功）
- 401 Unauthorized（无权限）

### 5. 批量删除用户短链

**请求**:
```bash
curl -X DELETE http://localhost:8080/api/user/urls \
  -H "X-User-ID: user123"
```

**响应** (200 OK):
```json
{
  "deleted_count": 15
}
```

## 短码生成器

### Base62 哈希生成器
- 对输入（URL + 用户ID + 时间戳）进行 SHA-256 哈希
- 取前 8 字节转换为 Base62 编码
- 确定性：相同输入生成相同短码

### Snowflake 生成器
- 分布式唯一 ID 生成算法
- 结构：时间戳(41位) + Worker ID(10位) + 序列号(12位)
- 保证按时间有序，适合大规模部署

## 性能优化

- **点击量统计**: 使用 Redis 原子自增 (`INCR`)，避免频繁写数据库
- **异步同步**: 定时任务将 Redis 中的点击量批量回写到 PostgreSQL
- **连接池**: pgxpool 和 Redis 连接池复用连接
- **并发安全**: Snowflake 生成器使用互斥锁保证线程安全

## 测试

运行核心单元测试：

```bash
go test -v ./internal/shortener/ ./internal/model/
```

运行所有测试：

```bash
go test -v ./...
```

## 注意事项

1. **鉴权**: 目前使用简单的 `X-User-ID` 请求头进行鉴权，生产环境建议使用 JWT 或其他认证方式
2. **短码长度**: 默认 6 位，可根据需要调整。6 位 Base62 可提供约 568 亿个唯一短码
3. **点击量同步**: 服务重启时可能存在数据丢失风险，建议在关闭前同步所有数据
4. **数据库索引**: 已创建 `short_code` 和 `user_id` 索引，确保查询性能
