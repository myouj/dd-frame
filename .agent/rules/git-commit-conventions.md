---
description: Git 分支命名与提交信息规范。提交代码、创建分支、编写 commit message 时自动应用。
globs: ["**/*"]
---

# Git 提交规范

## 提交信息格式

采用 Conventional Commits：

```
<type>(<scope>): <subject>

<body>

<footer>
```

### type（必填）

| type | 用途 |
|------|------|
| `feat` | 新功能 |
| `fix` | 修复 bug |
| `docs` | 文档变更 |
| `style` | 格式调整，不影响逻辑 |
| `refactor` | 重构，既不新增功能也不修复 bug |
| `perf` | 性能优化 |
| `test` | 新增或修改测试 |
| `build` | 构建系统 / 依赖变更 |
| `ci` | CI 配置变更 |
| `chore` | 其他杂项 |

### scope（可选）

模块名或目录名，如 `auth`、`order`、`middleware`、`deps`。

### subject（必填）

- 不超过 50 字符
- 用祈使句，动词开头：`add` / `fix` / `remove`，禁止 `added` / `adds`
- 首字母小写，结尾不加句号
- 用中文或英文，同一仓库保持一致

### body / footer

- body 说明「为什么」而非「做了什么」，每行不超过 72 字符
- 破坏性变更用 `BREAKING CHANGE:` 开头
- 关联 issue 用 `Refs: #123` / `Closes: #123`

### 示例

```
feat(auth): add RBAC permission checker

权限检查需要在 middleware 层统一处理，避免在
各业务模块中重复实现 admin 绕过逻辑。

Closes: #42
```

```
fix(order): correct total amount calculation

BREAKING CHANGE: Money 类型改为 int64（分）
```

## 分支命名

| 类型 | 格式 | 示例 |
|------|------|------|
| 功能 | `feature/{简述}` | `feature/product-module` |
| 修复 | `fix/{简述}` | `fix/order-amount-overflow` |
| 文档 | `docs/{简述}` | `docs/api-conventions` |
| 重构 | `refactor/{简述}` | `refactor/acl-adapter` |
| 热修复 | `hotfix/{简述}` | `hotfix/jwt-expiry` |

- 用小写英文 + 连字符，禁止中文、下划线、空格
- 分支名不超过 30 字符
- 一个分支只做一件事

## 提交粒度

- 一个 commit 只做一件事，禁止混杂多个不相关变更
- 禁止提交调试代码、临时文件、`.env`、`config.yaml`
- 提交前必须执行：`go build ./... && go vet ./... && go test ./...`
- 禁止 `git commit --amend` 已 push 的提交，禁止强推 main 分支
- 合并到 main 前必须通过代码审查（ddd-code-review + go-code-review）

## 检查清单

- [ ] commit message 符合 `<type>(<scope>): <subject>`
- [ ] subject 使用祈使句、≤50 字符
- [ ] 一个 commit 一件事
- [ ] 无敏感文件 / 调试代码
- [ ] 编译 / vet / 测试通过
- [ ] 已通过必要审查
