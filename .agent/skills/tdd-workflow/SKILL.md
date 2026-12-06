---
name: tdd-workflow
description: Test-driven development workflow for this Go DDD project. Use when implementing new business logic, fixing bugs, or when asked to write tests first. Drives red-green-refactor across domain, biz, service, and api layers with table-driven tests and mocked ports.
---

# 测试驱动开发工作流

在 DDD 分层中实践红-绿-重构，保证业务逻辑先有测试再实现。

## 何时使用

- 实现新的领域行为 / 用例编排
- 修复 bug（先写复现测试）
- 用户要求「先写测试」或补齐测试覆盖

## 核心循环

```
RED   → 写一个失败的测试，明确期望行为
GREEN → 写最少的代码让测试通过
REFACTOR → 重构保持测试通过
```

每个循环只聚焦一个行为点，禁止一次写多个失败测试。

## 分层 TDD 顺序

### 1. Domain 层（优先）

领域逻辑是最核心的业务规则，必须先测试：

```go
func TestOrder_Submit_InvalidStatus(t *testing.T) {
    o := &Order{Status: OrderStatusCancelled}
    err := o.Submit()
    if !errors.Is(err, ErrOrderStatusInvalid) {
        t.Errorf("Submit() error = %v, want %v", err, ErrOrderStatusInvalid)
    }
}
```

- 纯内存，无外部依赖
- 覆盖状态流转、值对象不可变、枚举校验、边界条件

### 2. Biz 层（用例编排）

先定义 mock 端口，再测试编排逻辑：

```go
type mockInventoryClient struct {
    stock int
    err   error
}

var _ biz.ExternalInventoryClient = (*mockInventoryClient)(nil)

func (m *mockInventoryClient) QueryStock(ctx context.Context, id int64) (int, error) {
    return m.stock, m.err
}
```

测试关注：
- 端口调用顺序和次数
- 错误是否正确传播
- 领域对象是否正确持久化

### 3. Service 层（DTO 转换）

验证 Input DTO → 领域请求、领域对象 → Output DTO 的字段映射。

### 4. API 层（集成，少量）

用 `httptest` 验证路由、绑定、状态码、中间件：

```go
req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", body)
w := httptest.NewRecorder()
router.ServeHTTP(w, req)
```

## RED 阶段要求

- 测试必须因「期望行为未实现」而失败，禁止因编译错误失败
- 失败信息必须清晰描述期望与实际
- 一次只引入一个失败场景

## GREEN 阶段要求

- 写最少代码让测试通过，禁止提前过度设计
- 禁止为了通过测试而修改测试断言
- 领域逻辑放在聚合根，biz 层只做编排

## REFACTOR 阶段要求

- 重构后必须 `go test ./...` 全绿
- 消除重复、改善命名、提取领域概念
- 禁止引入新功能

## Bug 修复流程

1. 写一个复现 bug 的失败测试
2. 确认测试失败原因正确
3. 修复代码使测试通过
4. 检查同类场景是否需要补测试

## 验证命令

```bash
go test ./...           # 全部测试
go test -race ./...     # 竞态检测
go test -cover ./...    # 覆盖率
make test               # 等价于 -race -cover
```

## 完成标准

- [ ] 新增逻辑有对应测试
- [ ] 正常路径 + 错误路径都覆盖
- [ ] 表驱动 + `t.Run`
- [ ] 错误用 `errors.Is` / `errors.As` 断言
- [ ] `go test -race ./...` 通过
- [ ] 关键分支覆盖率达标（domain ≥ 80%）

## 衔接

- 实现前：`requirement-clarify` → `ddd-feature-dev` → `api-design`
- 实现后：`ddd-code-review` + `go-code-review` + `security-review`
