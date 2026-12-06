---
description: 日志与可观测性规范。编写或修改日志调用、错误上报、链路追踪相关代码时自动应用。
globs: ["**/*.go", "app/logger.go", "pkg/log/**/*.go", "middleware/logger.go"]
---

# 日志与可观测性规范

## 日志 API

- 统一使用 `pkg/log` 的 `Info` / `Warn` / `Error` / `Debug`，禁止在项目中使用 `fmt.Println` / `log.Printf`
- 结构化日志用 key-value 对，禁止拼接字符串：`applog.Info("order created", "orderNo", no, "customerID", id)`
- key 用 snake_case 或 camelCase 保持一致，禁止中文 key
- 日志消息用小写英文短语，禁止把动态值写进消息模板

## 日志级别

| 级别 | 使用场景 |
|------|----------|
| Debug | 开发环境调试细节，生产默认关闭 |
| Info | 正常业务事件（服务启动、订单创建、任务完成） |
| Warn | 可恢复的异常（重试成功、降级、配置缺失） |
| Error | 影响请求结果的错误（DB 失败、外部调用失败） |

- 禁止用 Error 记录正常流程，禁止用 Info 记录错误
- 业务校验失败（如参数错误）用 Warn 或不记录，禁止刷 Error 日志

## 错误记录

- 错误在「最靠近发生处」记录一次，向上层传播时禁止重复记录
- 记录错误时必须带上下文：`applog.Error("create order failed", "orderNo", no, "err", err)`
- 返回错误时用 `%w` 包装，禁止把 error 转成字符串再传递

## 上下文关联

- 每个请求由 `middleware.RequestID()` 注入 request_id，日志必须携带该 ID
- 从 `gin.Context` 取 request_id 传入日志，禁止自行生成
- 跨服务调用必须透传 request_id

## 敏感信息

- 禁止记录：密码、Token、密钥、完整手机号 / 身份证、银行卡号
- 必须脱敏展示时只保留前 3 后 4 位，如 `138****5678`
- 禁止记录完整的请求 body（可能含敏感字段），只记录必要字段

## 性能

- 禁止在循环中打日志
- 高频路径用 Debug 级别并做条件判断
- 禁止把大对象整体打入日志，只取关键字段

## 检查清单

- [ ] 未使用 `fmt.Println` / `log.Printf`
- [ ] 日志为结构化 key-value
- [ ] 级别使用正确
- [ ] 错误只记录一次且带上下文
- [ ] 携带 request_id
- [ ] 无敏感信息
- [ ] 无循环内日志
