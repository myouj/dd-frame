---
name: git-workflow
description: Guide the complete Git workflow from branch creation through commit, review, and merge. Use when starting a new feature, committing changes, preparing a pull request, or when the user asks about branch naming, commit messages, or merge readiness. Enforces Conventional Commits and project quality gates.
---

# Git 工作流

管理从分支创建到合并的完整流程，遵循 `git-commit-conventions` 规则。

## 何时使用

- 开始新功能 / 修复，需要创建分支
- 准备提交代码
- 准备合并请求 / 发起审查
- 检查是否可以合并

## 流程总览

```
创建分支 → 开发 + 本地验证 → 提交 → 推送 → 代码审查 → 合并
```

## Step 1：创建分支

```bash
git checkout main
git pull origin main
git checkout -b feature/{简述}
```

- 基于最新的 main 创建
- 分支类型：`feature/` / `fix/` / `docs/` / `refactor/` / `hotfix/`
- 分支名小写英文 + 连字符，一个分支一件事

## Step 2：开发 + 本地验证

提交前必须通过所有质量门禁：

```bash
go build ./...        # 编译
go vet ./...          # 静态分析
go test -race ./...   # 测试 + 竞态检测
```

可选：`make check`（vet + test）、`make lint`（golangci-lint）

禁止提交：
- 调试代码、`fmt.Println`、临时文件
- 敏感文件：`.env`、`config/config.yaml`、密钥
- 生成物：`bin/`、`proto/gen/`（按 .gitignore）
- 无关变更

## Step 3：暂存与提交

```bash
git add <具体文件>     # 禁止 git add . 盲加
git commit -m "feat(auth): add RBAC permission checker"
```

- 一个 commit 一件事
- 提交信息格式见 `git-commit-conventions` 规则
- 提交前复查 diff：`git diff --staged`

## Step 4：推送

```bash
git push -u origin feature/{简述}
```

- 禁止强推 main
- 已 push 的提交禁止 amend
- 需要更新分支时用新 commit，禁止 rewrite 历史

## Step 5：代码审查

依次运行三项审查：

| 审查 | 关注点 |
|------|--------|
| `ddd-code-review` | 分层依赖、贫血模型、端口、模块隔离 |
| `go-code-review` | 错误处理、并发、性能、命名、测试 |
| `security-review` | 认证授权、租户隔离、敏感数据 |

审查不通过时：
- P0 / Critical 问题必须修复
- P1 / High 问题建议修复
- 修复后用新 commit 追加，禁止 amend

## Step 6：合并

- 所有审查通过 + CI 通过
- 无冲突（如有冲突先 rebase main 并解决）
- 合并后删除源分支

## 提交信息速查

```
feat(module): add new feature
fix(module): correct bug
docs: update architecture doc
refactor(module): simplify wire
test(module): add unit tests
chore: update dependencies
```

## 完成标准

- [ ] 分支命名符合约定
- [ ] `make ci` 通过（编译 + vet + 全量测试，含 tests/architecture 架构守卫）
- [ ] 提交信息符合 Conventional Commits
- [ ] 无敏感文件 / 调试代码
- [ ] 三项审查通过；实现前有 defect-prevention 防线记录
- [ ] 新口径已沉淀到 `CONTEXT.md` / 架构决策已建 ADR
- [ ] 无冲突
