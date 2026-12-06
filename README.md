# dd-frame

基于 **DDD + 六边形架构**的 Go 语言**多进程模块化单体**项目框架。

每个业务模块拥有独立的 DDD 分层，通过 Go `internal/` 实现编译器级别的模块隔离。多个进程入口共享同一套基础设施与组合根，但各自按需选择授权模式与业务模块。

> 架构原理与设计详解 → [docs/architecture.md](docs/architecture.md)

> AI 协作规范入口 → [AGENTS.md](AGENTS.md)（rules + skills 全流程索引）

## 快速开始

### 方式一：本地开发

```bash
git clone https://github.com/myouj/dd-frame.git
cd dd-frame

# 复制配置模板，按需修改
cp config/config.example.yaml config/config.yaml
vi config/config.yaml
```

### 方式二：Docker 一键启动（推荐）

```bash
# 启动完整开发环境（app + MySQL + Redis + Jaeger）
make docker-up

# 查看日志
make docker-logs

# 停止
make docker-down
```

启动后访问：

| 服务 | 地址 |
|------|------|
| 应用 API | http://localhost:8080 |
| Swagger UI | http://localhost:8080/swagger/index.html |
| Jaeger UI | http://localhost:16686 |
| Prometheus 指标 | http://localhost:8080/metrics |
| 健康检查 | http://localhost:8080/health |

### 2. 初始化数据库

```bash
make db-init     # 执行 golang-migrate 迁移（内嵌 SQL，建表）
make db-seed     # 初始化 admin 种子数据（可选）
```

### 3. 编译 & 运行多进程

```bash
make build-all   # 编译 server / admin / job 三个进程到 bin/

make run-server  # 主 API：JWT+RBAC，auth+order 模块（:8080）
make run-admin   # 管理后台：JWT+RBAC，仅 auth 模块（:8082）
make run-job     # xxl-job 执行器（需配置 xxljob.enabled=true）
```

每个进程按需装配。`main.go` 保留为 `server` 的兼容入口（`make run` / `go run main.go` 仍可用）。

配置文件路径统一通过 `--config` 参数或 `DD_CONFIG` 环境变量指定（`--config` 优先）：

```bash
go run ./cmd/server --config config/config.yaml
DD_CONFIG=/path/to/config.yaml go run ./cmd/admin
```

### 4. 测试接口（订单示例）

```bash
# 登录获取 Token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.data.token')

# 创建订单
curl -X POST http://localhost:8080/api/v1/order \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"customerId": 1001, "items": [{"productId": 1, "quantity": 2, "unitPrice": 9900}]}'

# 提交订单
curl -X POST http://localhost:8080/api/v1/order/ORD-xxx/submit \
  -H "Authorization: Bearer $TOKEN"

# 取消订单
curl -X POST http://localhost:8080/api/v1/order/ORD-xxx/cancel \
  -H "Authorization: Bearer $TOKEN"
```

## 目录结构

```
dd-frame/
├── main.go                      # 兼容入口（等价于 cmd/server）
├── Makefile                     # 构建管理
├── Dockerfile                   # 多阶段构建
├── docker-compose.yaml          # 开发环境编排
│
├── cmd/                         # 多进程入口
│   ├── server/main.go           #   主 API（JWT+RBAC，auth+order）
│   ├── admin/main.go            #   管理后台（JWT+RBAC，仅 auth）
│   ├── job/main.go              #   xxl-job 执行器 + 任务注册
│   └── dbinit/main.go           #   数据库迁移 / 种子命令
│
├── app/                         # 基础设施 & 全局装配
│   ├── config.go                #   配置加载（Viper）
│   ├── profile.go               #   进程画像（授权模式 + 模块集合）
│   ├── modules.go               #   模块注册表
│   ├── bootstrap.go             #   共享引导 & 生命周期
│   ├── server.go                #   HTTP 服务器（Gin + 优雅关闭）
│   ├── database.go              #   数据库（GORM + MySQL，未配置时跳过）
│   ├── cache.go                 #   缓存（Redis，未配置时跳过）
│   ├── logger.go                #   日志（Zap）
│   ├── health.go                #   健康检查（/health + /ready）
│   ├── tracing.go               #   分布式追踪（OpenTelemetry）
│   ├── metrics.go               #   Prometheus 指标端点
│   ├── migrate.go               #   golang-migrate 封装
│   ├── job.go                   #   xxl-job 执行器封装 + 任务注册表
│   └── wire.go                  #   Composition Root（按 profile 装配）
│
├── migrations/                  # 内嵌 SQL 迁移（go:embed）
│   ├── embed.go
│   └── 000001_create_auth_tables.{up,down}.sql
│
├── config/
│   └── config.example.yaml      # 配置模板
│
├── middleware/                   # 中间件
│   ├── recovery.go              #   panic 恢复
│   ├── cors.go                  #   跨域
│   ├── request_id.go            #   请求 ID
│   ├── logger.go                #   请求日志（含 traceID + userID + context logger）
│   ├── auth.go                  #   JWT 认证
│   ├── rbac.go                  #   RBAC 权限
│   ├── ratelimit.go             #   请求限流（memory + Redis）
│   ├── upload.go                #   文件上传中间件
│   └── metrics.go               #   Prometheus 指标采集
│
├── internal/
│   ├── _template/               #   模块骨架模板
│   └── auth/                    #   RBAC 权限模块（用户→角色→权限）
│
├── example/order/               # 订单完整示例（DDD 六边形架构）
│
├── pkg/                         # 共享工具包
│   ├── auth/                    #   JWT + AuthUser + PermissionChecker
│   ├── cron/                    #   定时任务调度器 + 分布式锁
│   ├── errors/                  #   统一错误结构
│   ├── excel/                   #   Excel 解析 & 生成（泛型 + struct tag）
│   ├── log/                     #   Zap 日志封装 + 上下文注入 + 敏感数据脱敏
│   ├── pagination/              #   分页工具
│   ├── response/                #   统一响应格式
│   └── storage/                 #   文件存储抽象（本地 + 阿里云 OSS）
│
├── proto/                       # Protobuf 定义（Connect RPC）
│
├── web/                         # 前端项目（多项目并存）
│   ├── README.md                #   多项目管理说明
│   └── projectx/                #   Vue 3 + Vite + TS 示例前端
│       ├── src/api/             #     请求封装 + 接口 + 类型
│       ├── src/views/           #     页面（登录 / 订单）
│       └── src/stores/          #     Pinia 状态
│
├── docs/
│   ├── architecture.md          # 架构原理详解
│   └── feature-gap-analysis.md  # 功能差距分析
│
├── .agent/                      # AI 协作规范（rules + skills）
└── AGENTS.md                    # AI 协作统一入口
```

## 可观测性

框架内置三项可观测性能力，通过配置开关控制：

### 健康检查

| 端点 | 用途 | 说明 |
|------|------|------|
| `GET /health` | K8s livenessProbe | 始终返回 200，表示进程存活 |
| `GET /ready` | K8s readinessProbe | 检测 DB + Redis 连通性，降级时返回 503 |

### Prometheus 指标

配置 `metrics.enabled: true` 后暴露 `/metrics` 端点，自动采集：

| 指标 | 类型 | 标签 |
|------|------|------|
| `http_requests_total` | Counter | method, path, status |
| `http_request_duration_seconds` | Histogram | method, path |
| `http_requests_in_flight` | Gauge | — |

### 分布式追踪

配置 `tracing.enabled: true` 后启用 OpenTelemetry，支持 OTLP 导出（Jaeger / Tempo）：

- 自动为每个 HTTP 请求创建 Span
- W3C TraceContext 头传播
- traceID 自动注入请求日志

## 多进程与进程画像

三个进程共享 `app/` 的引导、装配与生命周期，但通过**画像（Profile）**独立决定授权模式与启用的模块。未启用的模块不会注册任何路由，也不需要其基础设施。

| 进程 | 入口 | 授权模式 | 启用模块 | 默认端口 |
|------|------|----------|----------|----------|
| server | `cmd/server` | `jwt+rbac` | auth, order | 8080 |
| admin | `cmd/admin` | `jwt+rbac` | auth（可裁剪） | 8082 |
| job | `cmd/job` | `none` | 无（仅执行任务） | — |

授权模式三档：

- `none` — 不挂认证中间件（任务进程、内部进程）
- `jwt` — 仅 JWT 认证
- `jwt+rbac` — JWT + 权限校验（要求启用 auth 模块提供 `PermissionChecker`）

覆盖默认画像（在 `config.yaml` 的 `profiles` 段）：

```yaml
profiles:
  admin:
    auth_mode: jwt+rbac
    modules: [auth]      # 不列出 order，则 admin 不暴露订单 API
    http_port: 8082
    need_db: true
    need_redis: false
```

新增模块后：在 `app/modules.go` 的 `registeredModules` 注册，再按需加入某些进程的 `modules` 列表即可。校验会在启动时拒绝未知模块，以及「`jwt+rbac` 但未启用 auth」的非法组合。

## 数据库迁移

使用 `golang-migrate`，SQL 脚本通过 `go:embed` 编译进二进制，运行时无需携带 `migrations/` 目录。

```bash
make db-init     # up：执行全部未应用迁移
make db-down     # down：回滚全部迁移（危险）
make db-step     # 前进一步（STEP=-1 回滚一步）
make db-status   # 查看当前版本与 dirty 状态
make db-seed     # 写入 admin 种子数据（幂等）
```

迁移文件命名 `{version}_{name}.up.sql` / `.down.sql`。新增迁移时按版本号递增追加，**不要修改已应用的旧迁移**。连接 DSN 已包含 `multiStatements=true`（golang-migrate 执行多语句所需），迁移使用 GORM 池中的专用连接，不关闭主连接池。

## xxl-job 定时任务

`cmd/job` 是独立的 xxl-job 执行器进程，不暴露业务 HTTP 路由。配置 `xxljob` 段后启动：

```yaml
xxljob:
  enabled: true
  server_addr: "http://127.0.0.1:8080/xxl-job-admin"
  executor_port: "9999"
  registry_key: "dd-frame-executor"
```

新增任务：实现 `func(ctx, *xxl.RunReq) string`，在 `cmd/job/main.go` 的 `registerJobs()` 中 `registry.Register("任务名", fn)` 即可。执行器内部监听 SIGTERM/SIGINT，退出时自动向调度中心注销。

## 前端项目

`web/` 支持多项目并存，每个子目录是独立前端工程。详见 [web/README.md](web/README.md)。

```bash
cd web/projectx
cp .env.example .env
npm install
npm run dev          # http://localhost:5173，已配置 /api 代理到后端 :8080
```

默认账号 `admin / admin123`（需先执行 `make db-seed`）。示例演示登录、创建订单、提交、取消，API 层与后端 DTO 严格对齐。

新增前端项目：`cp -r web/projectx web/{new-project}`，然后修改 `package.json` 的 name、`VITE_PORT` 和 Token key。

## 新增业务模块

### 从模板创建（推荐）

```bash
# 1. 复制模板
cp -r internal/_template internal/product

# 2. 替换占位名
find internal/product -type f -name "*.go" \
  -exec sed -i '' 's/EntityName/Product/g' {} +

# 3. 修改 import 路径
find internal/product -type f -name "*.go" \
  -exec sed -i '' 's|internal/_template|internal/product|g' {} +

# 4. 在 app/wire.go 中注册
#    import "github.com/example/dd-frame/internal/product"
#    productAPI := product.Wire()
#    productAPI.RegisterRoutes(v1)
```

### 关键约束

- 模块目录必须在 `internal/` 下（编译器级别隔离）
- 模块间不直接引用（通过端口接口 + ACL 防腐层）
- 所有模块在 `app/wire.go` 统一注册

## Makefile 命令

```bash
make help           # 查看所有可用命令

# 开发
make build          # 编译 server 进程（兼容旧用法）
make build-all      # 编译 server / admin / job 三个进程
make run            # 运行主 API（含端口检查）
make run-server     # 运行主 API（等价于 make run）
make run-admin      # 运行管理后台
make run-job        # 运行 xxl-job 执行器
make test           # 运行测试
make vet            # 静态分析
make tidy           # 整理依赖
make clean          # 清理构建产物

# 数据库迁移
make db-init        # 执行迁移
make db-status      # 查看迁移版本
make db-step        # 迁移一步（STEP=-1 回滚）
make db-down        # 回滚全部迁移
make db-seed        # 初始化种子数据

# Proto 相关
make proto-deps     # 安装 proto 工具（protoc-gen-go, connect-go, buf）
make proto-gen      # 生成 Go 代码
make proto-buf      # 使用 buf 生成代码
make proto-lint     # 检查 proto 规范

# Swagger
make swagger        # 生成 API 文档
make swagger-deps   # 安装 swag CLI

# Docker
make docker-build   # 构建镜像
make docker-up      # 启动开发环境
make docker-down    # 停止开发环境
make docker-logs    # 查看容器日志

# 组合
make check          # vet + test
make all            # tidy + proto-gen + build-all + test
```

## 技术栈

| 组件 | 用途 | 包 |
|------|------|----|
| Go 1.26 | 编程语言 | — |
| Gin | HTTP 路由框架 | `github.com/gin-gonic/gin` |
| GORM | ORM 框架 | `gorm.io/gorm` + `gorm.io/driver/mysql` |
| Redis | 分布式锁 & 缓存 | `github.com/redis/go-redis/v9` |
| Viper | 配置解析 | `github.com/spf13/viper` |
| Zap | 结构化日志 | `go.uber.org/zap` |
| OpenTelemetry | 分布式追踪 | `go.opentelemetry.io/otel` + `otelgin` |
| Prometheus | 指标采集 | `github.com/prometheus/client_golang` |
| JWT | 认证鉴权 | `github.com/golang-jwt/jwt/v5` |
| Swagger | API 文档 | `swaggo/swag` + `gin-swagger` |
| golang-migrate | 版本化数据库迁移 | `github.com/golang-migrate/migrate/v4` |
| xxl-job | 分布式定时任务 | `github.com/xxl-job/xxl-job-executor-go` |
| Connect RPC | gRPC 兼容（预留） | `connectrpc.com/connect-go` |
| Buf | Proto 管理 | `github.com/bufbuild/buf` |
| excelize | Excel 解析 & 生成 | `github.com/xuri/excelize/v2` |
| robfig/cron | 定时任务 | `github.com/robfig/cron/v3` |
| aliyun-oss-go-sdk | 阿里云 OSS | `github.com/aliyun/aliyun-oss-go-sdk/oss` |

## AI 协作规范

项目内置一套全流程研发规范，供 AI 编码助手与团队共同遵循：

```
AGENTS.md                  # 统一入口：任务路由 + 红线 + 必检清单
├── .agent/rules/          # 10 份自动生效约束
│   ├── ddd-architecture.md      # DDD 分层与模块隔离
│   ├── go-coding-standards.md   # Go 编码规范
│   ├── module-conventions.md    # 模块结构与文件组织
│   ├── api-conventions.md       # API / 响应 / 错误码
│   ├── database-conventions.md  # GORM / 事务 / 迁移
│   ├── testing-conventions.md   # 测试规范
│   ├── security-conventions.md  # 认证授权 / 租户隔离
│   ├── logging-conventions.md   # 日志与可观测性
│   ├── git-commit-conventions.md # 分支与提交规范
│   └── frontend-conventions.md  # 前端 Vue / TS / API 层
└── .agent/skills/         # 12 份按需加载工作流
    ├── requirement-clarify   # 需求澄清
    ├── ddd-feature-dev       # DDD 功能开发
    ├── api-design            # API 设计
    ├── tdd-workflow          # 测试驱动开发
    ├── ddd-code-review       # 架构审查
    ├── go-code-review        # 代码质量审查
    ├── security-review       # 安全审查
    ├── git-workflow          # 分支 / 提交 / 合并
    ├── release-checklist     # 发布前检查
    ├── frontend-feature-dev  # 前端功能开发
    ├── e2e-workflow          # 前端 e2e 门禁（mock / ci / live 三模式）
    └── defect-prevention     # 缺陷反推防线（实现前 + 提交前）
```

全流程路由：需求 → 设计 → 实现 → 测试 → 审查 → 提交 → 发布，详见 [AGENTS.md](AGENTS.md)。

## 文档

| 文档 | 说明 |
|------|------|
| [架构原理](docs/architecture.md) | DDD 分层设计、模块隔离、中间件链、启动流程 |
| [CONTEXT.md](CONTEXT.md) | 领域口径与决策日志（追加式，AI 跨会话记忆） |
| [ADR](docs/adr/) | 架构决策记录（为什么这样设计） |
| [功能差距分析](docs/feature-gap-analysis.md) | 框架已实现 vs 待实现功能清单 |
| [Swagger API](http://localhost:8080/swagger/index.html) | 在线 API 文档（启动后访问） |
