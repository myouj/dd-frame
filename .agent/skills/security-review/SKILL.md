---
name: security-review
description: Security-focused review of code changes. Use before merging, after implementing auth/RBAC/input handling, or when the user asks for a security audit. Checks authentication, authorization, tenant isolation, input validation, secrets management, injection risks, and sensitive data exposure. Complements ddd-code-review and go-code-review.
---

# 安全审查

对代码变更做专项安全审查，与 `ddd-code-review`（架构）、`go-code-review`（语言质量）互补。

## 审查原则

1. 只报真实风险，不报理论可能
2. 按严重等级排序：Critical > High > Medium > Low
3. 每个问题给出：文件:行号 + 攻击场景 + 修复方案
4. 区分「本项目约定」与「通用安全实践」

## 审查清单

### 一、认证（Authentication）

- [ ] 所有非公开路由挂载 `middleware.RequireAuth`
- [ ] JWT 密钥来自配置，无硬编码，生产非默认值
- [ ] Token 过期时间来自配置
- [ ] 密码用 bcrypt，无明文 / MD5
- [ ] 登录失败不泄露用户是否存在
- [ ] Token 错误统一返回 40100，无内部细节

### 二、授权（Authorization）

- [ ] 需要权限的路由有 `RequirePermission` / `RequireRole`
- [ ] 权限码格式 `{resource}:{action}`
- [ ] admin 绕过逻辑只在 `middleware/rbac.go`
- [ ] 无「仅前端鉴权」的端点
- [ ] 服务端从 context 取身份，不信任客户端传入的 userID / companyID

### 三、租户隔离 / 越权（IDOR）

- [ ] 所有查询带公司 / 租户隔离条件
- [ ] 按 ID 查询时校验记录归属
- [ ] 批量操作逐条校验归属
- [ ] 更新 / 删除操作校验当前用户是否有权操作该资源

### 四、输入校验

- [ ] 路径参数、query、body、header 都有校验
- [ ] 数值 ID > 0，字符串有长度上限
- [ ] 用户输入未拼入 SQL、命令行、文件路径
- [ ] 上传文件校验类型 / 大小 / 扩展名

### 五、注入与查询安全

- [ ] 无字符串拼接 SQL
- [ ] 所有 GORM 调用使用参数化条件
- [ ] `db.Raw()` / `db.Exec()` 无用户输入拼接
- [ ] 列表查询有分页上限

### 六、敏感数据

- [ ] 日志无密码 / Token / 密钥 / 完整手机号 / 身份证
- [ ] 错误响应不回显内部异常
- [ ] `config/config.yaml` 未被 git 跟踪
- [ ] 无硬编码密钥、AK/SK
- [ ] 响应 DTO 不含敏感字段

### 七、依赖与配置

- [ ] go.mod 无 `@latest` 版本
- [ ] 依赖来自可信来源
- [ ] 生产配置无 debug 模式 / 默认密钥

## 快速检查命令

```bash
# 硬编码密钥
grep -rn "password\|secret\|token\|apikey" --include="*.go" -i | grep -v "os.Getenv\|cfg\."

# 字符串拼接 SQL
grep -rn "db.Raw\|db.Exec\|Sprintf.*SELECT" --include="*.go"

# 空 error 忽略
grep -rn "err := " --include="*.go" | grep -v "if err\|return"

# 调试输出
grep -rn "fmt.Println\|log.Printf" --include="*.go"

# 配置文件跟踪
git ls-files config/config.yaml
```

## 输出格式

```markdown
## 安全审查报告

### 概要
| 等级 | 数量 |
|------|------|
| Critical | N |
| High | N |
| Medium | N |
| Low | N |

### 问题列表

#### [Critical] 越权访问：订单查询未校验归属
- **文件**: `internal/order/model/dao.go:42`
- **攻击场景**: 用户 A 传入用户 B 的订单 ID 即可读取其订单
- **修复**: 查询条件追加 `company_id = ?`，值从 `auth.CurrentUser(c)` 获取

### 通过项
- [x] JWT 密钥来自配置
- [x] 无 SQL 拼接
...
```

## 严重等级定义

| 等级 | 含义 |
|------|------|
| Critical | 可直接导致数据泄露 / 越权 / 系统被控，必须修复才能合并 |
| High | 存在明确攻击路径，合并前必须修复 |
| Medium | 需要特定条件触发，建议修复 |
| Low | 防御性改进，可后续处理 |
