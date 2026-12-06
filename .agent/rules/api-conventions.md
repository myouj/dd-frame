---
description: API 设计规范。编写或修改 api/ 层、路由注册、请求响应结构、错误码、分页时自动应用。
globs: ["**/api/**/*.go", "app/wire.go", "pkg/response/**/*.go", "pkg/pagination/**/*.go"]
---

# API 设计规范

本项目使用 Gin 作为 HTTP 框架，统一路由前缀 `/api/v1`，统一响应结构 `pkg/response.Response`。

## 路由约定

- 所有业务路由注册在 `app/wire.go` 的 `v1` 路由组下，禁止在模块内自行创建顶级路由组
- 无需认证的路由（登录、注册）注册到 `public` 路由组
- 需要权限的路由使用 `middleware.RequirePermission(checker, "resource:action")` 包裹，权限码格式 `{资源}:{动作}`
- 路由路径用小写复数名词：`/api/v1/orders`，禁止大写、下划线、动词开头
- RESTful 语义：

| 操作 | 方法 | 路径示例 |
|------|------|----------|
| 创建 | POST | `/orders` |
| 列表 | GET | `/orders` |
| 详情 | GET | `/orders/:id` |
| 更新 | PUT/PATCH | `/orders/:id` |
| 删除 | DELETE | `/orders/:id` |
| 状态动作 | POST | `/orders/:id/submit` |

## 统一响应

- 成功必须用 `response.Success(c, data)`，失败必须用 `response.Error(c, status, code, msg)` 或 `response.FromError(c, err)`
- 禁止在 API 层直接 `c.JSON()` / `c.String()` 返回裸结构
- HTTP 状态码表达协议层语义，业务码 `code` 表达业务语义，两者不能互相替代
- 业务码分配区间（与 `response.mapCodeToHTTP` 对齐）：

| 区间 | 含义 | HTTP 映射 |
|------|------|-----------|
| 0 | 成功 | 200 |
| 40000-40099 | 参数校验失败 | 400 |
| 40100-40199 | 未认证 | 401 |
| 40300-40399 | 无权限 | 403 |
| 40400-40499 | 资源不存在 | 404 |
| 40900-40999 | 状态冲突 | 409 |
| 50000+ | 内部错误 | 500 |

- 新增业务码必须在 `domain/errors.go` 定义对应错误，并确认落在正确区间

## 请求处理

- 请求参数用 `ShouldBindJSON` 绑定，绑定失败立即返回 `40000` 错误，禁止忽略绑定错误
- API 层只做三件事：解析请求 → 调用 service → 返回响应
- 禁止在 handler 中写业务判断、DB 查询、跨模块调用
- 从 context 取当前用户用 `auth.CurrentUser(c)`，禁止自行解析 Token
- 涉及 I/O 时用 `c.Request.Context()` 作为 context 传入下层，禁止使用 `context.Background()`

## DTO 约定

- 请求/响应 DTO 定义在 `service/` 层，带 `json` tag，命名 `XxxInput` / `XxxOutput`
- DTO 禁止直接暴露领域对象或 DB 模型，必须显式转换
- 时间字段统一用 RFC3339 格式
- 金额字段用整数（分），禁止用 float

## 分页

- 列表接口用 `pkg/pagination` 的 `Pagination` 参数，接收 `page` 和 `page_size`
- `page_size` 必须限制上限（默认 20，最大 100），禁止无限制分页
- 响应中必须返回 `total` 总数

## Swagger 注释

- 每个 handler 必须有 `@Summary`、`@Description`、`@Tags`、`@Router` 注释
- 需要认证的 handler 必须标注 `@Security BearerAuth`
- 敏感接口（创建/更新/删除）标注响应码 400 / 401 / 403

## 检查清单

- [ ] 路由注册在 `app/wire.go` 的 `v1` / `public` 组
- [ ] 响应统一走 `pkg/response`
- [ ] 错误码落在正确区间且有领域错误定义
- [ ] handler 无业务逻辑、无 DB 操作
- [ ] 使用 `c.Request.Context()` 传播
- [ ] DTO 不暴露领域对象 / DB 模型
- [ ] 分页有上限
- [ ] Swagger 注释完整
