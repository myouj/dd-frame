---
description: 测试编写规范。编写或修改任何 _test.go 文件、mock、测试辅助代码时自动应用。
globs: ["**/*_test.go", "**/mock/**/*.go"]
---

# 测试规范

> 本项目当前测试覆盖率为 0，新增代码必须为新增逻辑补充测试。

## 测试分层与策略

| 层 | 测试类型 | 依赖处理 | 重点 |
|----|----------|----------|------|
| `domain/` | 单元测试 | 无外部依赖，纯内存 | 聚合状态流转、值对象不可变、枚举校验、领域错误 |
| `biz/` | 单元测试 | mock 仓储 + mock 端口 | 用例编排顺序、端口调用、错误传播 |
| `service/` | 单元测试 | mock biz 接口 | DTO 转换正确性 |
| `api/` | 集成测试 | httptest + mock service | 路由、绑定、响应码、中间件 |
| `model/` | 集成测试 | 测试数据库 / sqlmock | converter、SQL 正确性 |

- 越靠近 domain 的测试越快越多，越靠近 api 的测试越少
- 领域层测试禁止引入任何外部依赖（DB、Redis、HTTP）

## 表驱动测试

多场景必须用表驱动 + `t.Run`：

```go
func TestOrder_Submit(t *testing.T) {
    tests := []struct {
        name    string
        status  OrderStatus
        wantErr error
    }{
        {"draft can submit", OrderStatusDraft, nil},
        {"submitted cannot resubmit", OrderStatusSubmitted, ErrOrderStatusInvalid},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            o := &Order{Status: tt.status}
            err := o.Submit()
            if !errors.Is(err, tt.wantErr) {
                t.Errorf("Submit() error = %v, want %v", err, tt.wantErr)
            }
        })
    }
}
```

## 断言规则

- 正常路径和错误路径都必须覆盖，禁止只测 happy path
- 错误断言用 `errors.Is()` / `errors.As()`，禁止比较错误字符串
- 子测试中失败用 `t.Error` + `return`，禁止 `t.Fatal`（会终止整个测试函数）
- 断言失败信息必须包含期望值和实际值
- 禁止用 `assert` 类第三方库，使用标准库 `testing`

## Mock 规范

- mock 通过接口实现，禁止 monkey patch
- 端口 mock 放在 `biz/` 测试文件内或 `mock/` 子目录，命名 `mockXxxClient`
- mock 必须实现编译期校验：`var _ biz.ExternalXxxClient = (*mockXxxClient)(nil)`
- mock 的行为要在测试名或注释中说明，禁止隐式默认行为
- 禁止 mock 标准库或领域对象方法

## 测试命名

- 测试函数：`Test{类型}_{方法}_{场景}`，如 `TestOrderService_SubmitOrder_InvalidStatus`
- 子测试名用场景描述，小写英文 + 空格，如 `"invalid status returns error"`
- 辅助函数以 `new` / `setup` 开头

## 覆盖率

- 新增领域逻辑覆盖率目标 ≥ 80%
- 新增用例编排覆盖率目标 ≥ 70%
- 运行：`go test -race -cover ./...`（`make test`）
- 覆盖率数字不是目标，关键分支（状态流转、错误处理、边界条件）必须覆盖

## 测试禁忌

- 测试中禁止 `time.Sleep` 等待异步结果，用 channel / context 同步
- 禁止依赖测试执行顺序，每个测试必须独立
- 禁止在测试中连接生产数据库或真实外部服务
- 禁止用随机数作为断言依据
- 禁止为了覆盖率写没有断言的测试

## 检查清单

- [ ] 领域逻辑有纯内存单元测试
- [ ] 表驱动 + `t.Run` 覆盖多场景
- [ ] 正常路径 + 错误路径都有测试
- [ ] 错误用 `errors.Is` / `errors.As` 断言
- [ ] mock 有编译期接口校验
- [ ] 无 `time.Sleep`、无真实外部依赖
- [ ] `go test -race -cover ./...` 通过
