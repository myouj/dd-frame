# CONTEXT.md — 领域口径与决策日志

本文件是 dd-frame 的**单上下文决策记忆**，供 AI 助手与开发者跨会话对齐口径。借鉴自生产项目的实践：追加式记录、新条目覆盖旧条目、永不重写历史。

## 使用规则（AI 必读）

1. **探索代码、编写规格前先读本文件**；命名与口径以这里的最新条目为准。
2. **何时追加条目**：
   - 用户确认了新的业务口径、术语或边界（标注 `（用户确认）`）
   - 某条新决策**覆盖**了旧条目（末尾写明 `此条覆盖 决策ID`，旧条目不删不改）
   - 确定了影响多个模块的技术选型（同步在 `docs/adr/` 建 ADR）
3. **何时不写**：实现细节、临时方案、过程记录 → 写进对应 PR/文档；架构选型的「为什么」→ 写 ADR。
4. 条目格式：`日期 决策ID（来源）：口径描述。依据/实现文件链接。` 决策ID 用大写蛇形（如 `E2E-THREE-MODES`）。
5. 纯架构决策放 `docs/adr/`（为什么这样设计）；本文件放「口径与边界」（什么是当前约定）。两者冲突时，以时间更新的为准并补充缺失的另一方。

## 日志

2026-12-06 MULTI-PROCESS-PROFILE（用户确认）。框架为多进程模块化单体：`cmd/server`（主 API）、`cmd/admin`（管理后台）、`cmd/job`（xxl-job 执行器）、`cmd/dbinit`（迁移/种子）。每个进程由 `ProcessProfile` 声明授权模式（none/jwt/jwt+rbac）、DB/Redis 依赖与启用的业务模块；未启用的模块禁止在该进程注册路由或初始化依赖；`jwt+rbac` 必须启用 auth。config.yaml `profiles` 段可按字段覆盖内置画像。守卫：`tests/architecture/profile_test.go`。

2026-12-06 MIGRATION-VERSIONED（用户确认）。数据库结构变更一律走 `migrations/` 下 golang-migrate + `go:embed` 的版本化迁移，禁止用 GORM AutoMigrate 代替已发布迁移。已应用迁移不可修改，只允许前向新增；每份 up 必须有成对 down。实现注意：DSN 需 `multiStatements=true`；使用 `mysql.WithConnection` 借专用连接而非 `WithInstance`（其 Close 会关闭共享连接池）。守卫：`tests/architecture/migrations_test.go`。

2026-12-06 E2E-THREE-MODES（用户确认）。前端 e2e 固定三种模式，由 `web/{project}/e2e/mode.ts` 单一解析 `E2E_MODE`：`mock`（本地/提交门禁，契约 mock，三层断言）、`ci`（流水线门禁，mock + 禁 only/重试/JUnit）、`live`（发布前冒烟，真实后端，仅用户可见结果，禁止注入错误码）。未设置时 CI 环境默认 ci、本地默认 mock。强制场景（认证/请求封装/跨页主流程/契约变更/发布冒烟）e2e 门禁不可跳过。

2026-12-06 AI-CONTEXT（用户确认）。规范体系三层：`.agent/rules/`（按文件类型自动生效的硬约束，10 份）、`.agent/skills/`（按阶段加载的工作流）、`AGENTS.md`（任务路由与红线）；架构红线由 `tests/architecture/` 守卫测试机器强制，不依赖自觉；领域口径沉淀于本文件，架构选型沉淀于 `docs/adr/`。
