---
name: release-checklist
description: Pre-release verification and deployment checklist for this Go HTTP service. Use before cutting a release, deploying to production, or when the user asks for a release gate / go-live check. Covers code freeze, quality gates, config/secrets, database migration, rollback plan, and post-release verification.
---

# 发布检查清单

生产发布前的门禁与部署核对，确保可发布、可回滚、可验证。

## 何时使用

- 准备发布新版本 / 上线生产
- 用户要求发布前检查 / 上线清单
- 重大变更后评估是否可发布

## Phase 1：代码冻结

- [ ] 本次发布范围（commit / MR 列表）已确认
- [ ] 无未合并的 P0 / Critical 问题
- [ ] 所有 feature 分支已合并或明确延期
- [ ] 变更日志已整理（新功能 / 修复 / 破坏性变更）

## Phase 2：质量门禁

```bash
make check         # go vet + go test -race -cover
go build ./...     # 完整编译
```

- [ ] `go vet ./...` 零错误
- [ ] `go test -race ./...` 全绿
- [ ] 关键路径覆盖率达标（domain ≥ 80%）
- [ ] 三项代码审查通过（ddd / go / security）
- [ ] 无已知阻塞性 bug

## Phase 3：配置与密钥

- [ ] 生产配置从 `config.example.yaml` 派生，字段完整
- [ ] JWT secret 为生产强随机值，非 `change-me-in-production`
- [ ] 数据库账号权限最小化（非 root）
- [ ] 所有 `DD_` 环境变量已设置
- [ ] `config/config.yaml` 未被 git 跟踪
- [ ] `server.mode` = `release`（关闭 Swagger UI）
- [ ] 日志级别 = info，格式 = json

## Phase 4：数据库

- [ ] 迁移脚本已在预发验证
- [ ] 不可逆变更有数据备份和回滚脚本
- [ ] 新增字段有默认值或允许 NULL
- [ ] 新增索引不会锁表阻塞线上（大表用在线 DDL）
- [ ] 种子数据开关 `rbac.seed_enabled` 在 production 为 false

## Phase 5：依赖与基础设施

- [ ] MySQL 连接可用，连接池参数合理
- [ ] Redis 连接可用，无单点风险
- [ ] 端口 `http_port` 未被占用（`make port-check`）
- [ ] 外部依赖（支付 / 库存 / 通知）地址指向生产

## Phase 6：回滚预案

- [ ] 回滚版本号 / commit 已记录
- [ ] 数据库回滚脚本已准备
- [ ] 回滚决策人已确认
- [ ] 回滚耗时预估可接受
- [ ] 回滚后数据一致性方案明确

## Phase 7：发布执行

```bash
make build                    # 编译
# 部署 bin/dd-frame 到目标环境
# 启动并观察
```

- [ ] 产物版本与预期 commit 一致
- [ ] 健康检查通过
- [ ] 无启动错误日志

## Phase 8：发布后验证

- [ ] 冒烟测试：登录、核心用例、列表查询
- [ ] 错误率 / 延迟无明显异常
- [ ] 日志无新增 Error
- [ ] 监控告警规则正常
- [ ] 观察期（建议 30 分钟）无异常

## 输出格式

```markdown
# 发布检查报告 — v1.x.x

## 概要
| 阶段 | 状态 |
|------|------|
| 代码冻结 | ✅ / ❌ |
| 质量门禁 | ✅ / ❌ |
| ... | ... |

## 阻塞项
1. ...

## 变更清单
- feat: ...
- fix: ...

## 回滚方案
- 版本：...
- 步骤：...
```

## 判定规则

- 任一 Phase 1-5 存在 ❌ → 禁止发布
- Phase 6 未完成 → 禁止发布
- Phase 7-8 异常 → 立即评估回滚
