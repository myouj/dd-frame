---
name: api-design
description: Design RESTful HTTP APIs for this Gin-based project, including URL paths, HTTP methods, request/response DTOs, error codes, permission codes, pagination, and Swagger annotations. Use when designing new endpoints or adding interfaces to an existing module, after requirement-clarify / before ddd-feature-dev coding.
---

# API 接口设计

为业务用例设计符合项目约定的 HTTP 接口。

## 何时使用

- 需求已明确，需要定义对外接口
- 给现有模块新增 endpoint
- 需要统一多个接口的命名和响应格式

## 设计流程

### Step 1：用例 → 端点映射

从需求规格的用例清单推导端点：

| 用例 | 方法 | 路径 | 权限码 |
|------|------|------|--------|
| 创建订单 | POST | `/api/v1/orders` | `order:create` |
| 查询订单 | GET | `/api/v1/orders/:id` | `order:read` |
| 提交订单 | POST | `/api/v1/orders/:id/submit` | `order:submit` |
| 取消订单 | POST | `/api/v1/orders/:id/cancel` | `order:cancel` |
| 订单列表 | GET | `/api/v1/orders` | `order:read` |

规则：
- 资源用复数名词，动作型用例用子路径（`:id/submit`）
- 一个用例一个端点，禁止一个端点承载多个不相关操作
- 权限码与端点一一对应，格式 `{resource}:{action}`

### Step 2：定义请求 DTO

```go
type CreateOrderInput struct {
    CustomerID int64         `json:"customerId" binding:"required,gt=0"`
    Items      []OrderItemDTO `json:"items" binding:"required,min=1,dive"`
}
```

- 字段用 camelCase JSON tag
- 使用 Gin binding tag 做基础校验（required / gt=0 / min / max / oneof）
- 业务规则校验不放在 binding tag，留给领域层
- 金额用 int64（分），时间用 RFC3339 字符串

### Step 3：定义响应 DTO

```go
type CreateOrderOutput struct {
    OrderNo     string `json:"orderNo"`
    OrderID     int64  `json:"orderId"`
    Status      string `json:"status"`
    TotalAmount int64  `json:"totalAmount"`
}
```

- 只返回客户端需要的字段，禁止直接返回领域对象
- 列表响应包含 `items` + `total` + 分页信息
- 敏感字段（密码、密钥）永不出现在响应中

### Step 4：分配错误码

为每个失败场景分配错误码，并在 `domain/errors.go` 定义对应领域错误：

| 场景 | 错误码 | HTTP |
|------|--------|------|
| 参数非法 | 40000 | 400 |
| 未登录 | 40100 | 401 |
| 无权限 | 40300 | 403 |
| 订单不存在 | 40400 | 404 |
| 状态不允许操作 | 40900 | 409 |
| 内部错误 | 50000 | 500 |

### Step 5：编写 Swagger 注释

```go
// CreateOrder 创建订单
// @Summary 创建订单
// @Description 创建一个新的草稿订单
// @Tags order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body service.CreateOrderInput true "订单信息"
// @Success 200 {object} response.Response{data=service.CreateOrderOutput}
// @Failure 400 {object} response.Response
// @Router /orders [post]
```

### Step 6：输出接口文档

```markdown
## [模块] 接口清单

### POST /api/v1/orders
- 权限：order:create
- 请求：CreateOrderInput
- 响应：CreateOrderOutput
- 错误码：40000 / 40100 / 40300 / 50000
- 幂等性：否
- 备注：...
```

## 关键原则

- 响应结构统一走 `pkg/response`，禁止裸 JSON
- handler 只做解析和转发，禁止业务逻辑
- context 用 `c.Request.Context()` 传播
- 设计完成后交由 `ddd-feature-dev` 实现分层代码
- 实现完成后用 `ddd-code-review` + `go-code-review` 校验

## 检查清单

- [ ] 端点符合 RESTful 语义，资源用复数
- [ ] 每个端点有对应权限码
- [ ] DTO 有 binding tag 和 json tag
- [ ] 错误码落在正确区间且领域错误已定义
- [ ] Swagger 注释完整
- [ ] 响应走 pkg/response
