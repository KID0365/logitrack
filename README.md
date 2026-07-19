# LogiTrack

## 1. 项目简介

LogiTrack 是一个基于 Go、Gin、GORM 和 MySQL 的物流订单与轨迹管理 RESTful 服务。当前版本聚焦单体基础能力，核心流程如下：

```text
创建仓库
→ 创建物流订单
→ 自动生成首条轨迹
→ 按状态机更新订单
→ 同步写入物流轨迹
→ 查询订单和完整轨迹
```

## 2. 已实现功能

- 健康检查
- 仓库创建、列表和详情查询
- 查询指定仓库下的订单
- 物流订单创建
- 按 ID 或物流单号查询订单
- 订单分页以及状态、仓库筛选
- 订单状态机校验
- 状态更新与轨迹写入事务
- 完整物流轨迹查询
- 统一响应和业务错误码
- Request ID
- JSON 结构化日志
- Panic Recovery
- Model、Service 和 Handler 单元测试

## 3. 技术栈

- Go 1.26.5
- Gin
- GORM
- MySQL
- `log/slog`
- Go testing

## 4. 项目结构

```text
logitrack/
├── cmd/server/       # 程序入口与依赖组装
├── config/           # 环境变量读取与配置校验
├── database/         # MySQL 连接
├── model/            # GORM 数据模型与订单状态机
├── dto/              # HTTP 请求和响应 DTO
├── repository/       # 数据访问、事务、分页与排序
├── service/          # 业务校验与用例编排
├── handler/          # HTTP 参数解析和错误映射
├── middleware/       # Request ID、请求日志、Panic Recovery
├── router/           # 路由注册
├── response/         # 统一响应结构
├── logging/          # slog JSON Logger
├── utils/            # 物流单号生成
├── docs/             # API 文档
├── scripts/          # PowerShell API 验收脚本
├── .env.example      # 环境变量示例
├── go.mod
└── go.sum
```

## 5. 分层架构

```text
Router → Handler → Service → Repository → MySQL
```

- Router：注册路由与全局中间件。
- Handler：绑定并校验 HTTP 参数，将业务错误映射为 HTTP 状态码和业务错误码。
- Service：负责仓库校验、状态机、字段规范化和业务流程编排。
- Repository：通过 GORM 执行参数化查询、分页、稳定排序和事务。
- MySQL：持久化仓库、订单和物流轨迹。

`cmd/server/main.go` 负责读取配置、连接数据库、执行 AutoMigrate，并完成 Repository、Service、Handler 和 Router 的依赖组装。

## 6. 数据模型

- `Warehouse`：仓库名称、地址、城市及时间字段。
- `Order`：物流单号、所属仓库、状态、寄件人和收件信息。
- `TrackingEvent`：订单状态、地点、描述和发生时间。
- 一张 `Order` 对应多条 `TrackingEvent`，通过 `tracking_events.order_id` 关联。

当前 Model 定义的索引：

- `orders.tracking_no`：唯一索引
- `orders.status`：普通索引
- `orders.warehouse_id`：普通索引
- `tracking_events.order_id`：普通索引
- `warehouses.city`：普通索引

## 7. 状态机

```text
CREATED
├── PICKED_UP
│   ├── IN_TRANSIT
│   │   └── AT_STATION
│   │       └── OUT_FOR_DELIVERY
│   │           └── DELIVERED
│   └── CANCELLED
└── CANCELLED
```

`DELIVERED` 和 `CANCELLED` 是终止状态；不允许跳级、回退或重复更新为相同状态。

## 8. 事务与并发保护

- 创建订单和写入首条 `CREATED` 轨迹在同一数据库事务内完成。
- 更新订单状态和写入对应轨迹在同一数据库事务内完成。
- 状态更新条件同时包含订单 ID 和读取到的旧状态。
- `RowsAffected == 0` 被识别为并发状态冲突，并返回业务码 `1004`。

这是单体服务内的基础并发保护，不代表完整的分布式并发方案。

## 9. 环境要求

- Go 1.26.5 或与 `go.mod` 兼容的更高版本
- MySQL 8.x（使用标准 MySQL Driver 和 utf8mb4）
- Windows PowerShell 5.1 或 PowerShell 7，用于运行 API 验收脚本

## 10. 本地启动

进入项目目录：

```bash
cd logitrack
```

复制环境变量示例。Windows Command Prompt：

```bat
copy .env.example .env
```

PowerShell：

```powershell
Copy-Item .env.example .env
```

修改 `.env` 中的 `DB_PASSWORD` 等数据库连接信息，不要提交 `.env`。

创建数据库：

```sql
CREATE DATABASE logitrack
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;
```

下载依赖并启动：

```bash
go mod download
go run ./cmd/server
```

启动时程序会对三个 Model 执行 GORM AutoMigrate。健康检查地址：

```text
GET http://localhost:8080/health
```

## 11. 配置说明

| 环境变量 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `DB_USER` | 是 | 无 | MySQL 用户名 |
| `DB_PASSWORD` | 否 | 空 | MySQL 密码；按本地数据库配置填写 |
| `DB_HOST` | 否 | `127.0.0.1` | MySQL 主机 |
| `DB_PORT` | 否 | `3306` | MySQL 端口 |
| `DB_NAME` | 是 | 无 | MySQL 数据库名 |
| `SERVER_PORT` | 否 | `8080` | HTTP 服务端口 |

## 12. API 文档

接口总览：

| 方法 | 路径 | 功能 |
| --- | --- | --- |
| GET | `/health` | 健康检查 |
| POST | `/api/v1/warehouses` | 创建仓库 |
| GET | `/api/v1/warehouses` | 查询仓库列表 |
| GET | `/api/v1/warehouses/:id` | 查询仓库详情 |
| GET | `/api/v1/warehouses/:id/orders` | 查询仓库下订单 |
| POST | `/api/v1/orders` | 创建订单 |
| GET | `/api/v1/orders` | 分页查询订单 |
| GET | `/api/v1/orders/:id` | 按 ID 查询订单 |
| GET | `/api/v1/orders/tracking/:tracking_no` | 按物流单号查询订单 |
| PUT | `/api/v1/orders/:id/status` | 更新订单状态 |
| GET | `/api/v1/orders/:id/tracking-events` | 查询完整物流轨迹 |

完整参数、响应和错误码见 [docs/API.md](docs/API.md)。

## 13. 测试

```bash
go test ./... -v
go test ./... -cover
go vet ./...
go build ./cmd/server
```

现有单元测试使用内置 fake，不连接真实 MySQL。

## 14. API 验收脚本

先启动服务，再在项目根目录执行：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\api_acceptance.ps1
```

指定服务地址：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\api_acceptance.ps1 `
  -BaseUrl "http://localhost:8080"
```

脚本每次会创建带时间戳和随机后缀的测试仓库、订单，能够重复运行。基础版没有删除接口，因此验收数据会保留在数据库中。

## 15. 日志和 Request ID

- 每个响应都包含 `X-Request-ID`；合法且不超过 64 字符的客户端 Request ID 会被沿用。
- 服务日志使用 `log/slog` 输出 JSON。
- 请求完成日志中 4xx 使用 Warn，5xx 使用 Error，其余使用 Info。
- 内部错误日志和请求完成日志可通过相同 Request ID 关联。
- 不记录请求体、数据库密码、DSN、电话或地址；Panic 堆栈只写服务端日志。

## 16. 当前限制

- 没有身份认证和角色权限
- 没有 Redis
- 没有 Idempotency-Key
- 没有完整的 Version 乐观锁字段
- 没有消息队列
- 没有真实物流公司接口
- 没有删除和修改仓库接口
- API 验收数据不会自动清理
- 当前为单体基础版本

## 17. 后续可选优化

以下均为规划项，当前未实现：

- Redis 查询缓存
- Idempotency-Key
- Version 乐观锁
- Swagger/OpenAPI
- Docker Compose
- 数据库集成测试
- CI
- 消息队列
