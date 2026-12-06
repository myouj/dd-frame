---
description: 安全编码规范。编写或修改认证、授权、密钥、输入处理、JWT、RBAC 相关代码时自动应用。
globs: ["**/*.go", "config/*.yaml"]
---

# 安全编码规范

## 认证

- 用户密码必须用 bcrypt 哈希，禁止明文存储或 MD5 / SHA1 等快速哈希
- JWT 密钥从配置 `jwt.secret` 读取，禁止硬编码；生产环境禁止使用默认值 `change-me-in-production`
- Token 过期时间从配置读取，禁止写死
- 登录失败禁止透露用户是否存在，统一返回「用户名或密码错误」
- Token 解析失败、过期、签名错误统一返回 40100，禁止返回内部细节

## 授权（RBAC）

- 权限码格式 `{resource}:{action}`，如 `order:create`
- 所有非公开路由必须经过 `middleware.RequireAuth`
- 需要细粒度权限的路由用 `middleware.RequirePermission` / `RequireAllPermissions`
- 角色判断用 `middleware.RequireRole`
- admin 角色绕过权限检查的逻辑只允许在 `middleware/rbac.go` 中存在，禁止在业务代码里写 `if role == "admin"`
- 禁止仅在前端做权限校验，服务端必须二次校验

## 输入校验

- 所有外部输入（路径参数、query、body、header）必须校验类型和边界
- 数值 ID 必须 > 0，字符串长度必须有限制，禁止无边界输入
- 禁止把用户输入直接拼进 SQL、命令行、文件路径、模板
- 文件上传必须校验类型、大小、扩展名，禁止信任 `Content-Type`

## 密钥与配置

- 禁止硬编码密码、密钥、Token、AK/SK，必须从配置或环境变量读取
- `config/config.yaml` 必须被 `.gitignore` 排除，仓库只提交 `config.example.yaml`
- 敏感配置支持 `DD_` 前缀环境变量覆盖（如 `DD_JWT_SECRET`）
- 日志中禁止打印密码、Token、密钥、完整身份证号、手机号
- 错误信息禁止回显内部异常细节给客户端

## 数据访问

- 用户只能访问自己所属公司 / 租户的数据，所有查询必须带租户隔离条件
- 从 context 获取当前用户 ID / 公司 ID，禁止信任客户端传入的身份字段
- 批量操作必须校验每条记录的归属，防止越权（IDOR）
- 删除操作优先考虑软删除，禁止直接物理删除业务数据

## 依赖安全

- 依赖版本固定，禁止使用 `@latest` 提交到 go.mod
- 定期执行 `go vet ./...` 和依赖漏洞检查
- 禁止引入来源不明的第三方包

## 检查清单

- [ ] 密码用 bcrypt，无硬编码密钥
- [ ] JWT 密钥和过期时间来自配置
- [ ] 路由已挂载 RequireAuth / RequirePermission
- [ ] 权限判断集中在 middleware
- [ ] 外部输入有边界校验
- [ ] 查询带租户隔离条件
- [ ] 日志和错误信息不含敏感数据
- [ ] config.yaml 未被提交
