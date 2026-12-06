# dd-frame AI 协作入口

本文件是 AI 编码助手在本项目中工作的**唯一入口**。开始任何任务前先读本文件，按任务阶段加载对应规则与技能。

> 架构原理见 [docs/architecture.md](docs/architecture.md)，项目概览见 [README.md](README.md)。

## 一、项目身份（必读）

- **定位**：基于 DDD + 六边形架构的 Go **多进程模块化单体**框架
- **模块位置**：业务模块在 `internal/{module}/`（编译器级隔离），`example/order/` 为完整示例
- **依赖方向**：`api → service → biz → domain ← model`，领域层零外部依赖
- **装配点**：每个模块有 `wire.go`；`app/wire.go` 是唯一 Composition Root，按 `ProcessProfile` 决定授权模式与模块集合
- **进程入口**：`cmd/server`（主 API）、`cmd/admin`（管理后台）、`cmd/job`（xxl-job）、`cmd/dbinit`（迁移/种子）；根 `main.go` 为 server 兼容入口
- **授权模式**：`none` / `jwt` / `jwt+rbac`，由进程画像声明；`jwt+rbac` 必须启用 auth 模块
- **迁移**：`golang-migrate` + `go:embed` SQL（`migrations/`），命令见 `cmd/dbinit`
- **技术栈**：Go 1.26 / Gin / GORM+MySQL / Redis / Viper / Zap / JWT / golang-migrate / xxl-job / Connect RPC（预留）
- **前端**：`web/{project}/` 多项目并存，每个子目录是独立前端工程（示例：`web/projectx/`，Vue 3 + Vite + TS + Pinia + Playwright e2e）
- **决策记忆**：业务口径沉淀在根 `CONTEXT.md`（追加式，新条目覆盖旧条目），架构选型在 `docs/adr/`；探索代码前先读这两处
- **机器门禁**：`make ci`（编译 + vet + 全量测试）包含 `tests/architecture/` 架构守卫——分层依赖、模块隔离、迁移成对、画像校验违规会直接失败
- **MR AI 审查**：PR 触发 `.github/workflows/ai-review.yml`（backend/frontend 双 job），产出 P0/P1/P2 评论；continue-on-error，不替代人工审查与 make ci

## 二、规范体系

规范分两层：

| 层 | 目录 | 加载方式 | 作用 |
|----|------|----------|------|
| **Rules** | `.agent/rules/` | 按 `globs` 匹配文件类型自动生效 | 编码时的硬约束 |
| **Skills** | `.agent/skills/` | 按任务阶段按需加载 | 工作流与产出模板 |

### Rules 索引（10 份）

| 文件 | 生效范围 | 核心约束 |
|------|----------|----------|
| `ddd-architecture.md` | `internal/**`, `example/**` | 分层依赖、领域模型、端口、模块隔离 |
| `go-coding-standards.md` | `**/*.go` | 错误处理、命名、并发、性能、安全 |
| `module-conventions.md` | 模块结构、`wire.go` | 目录职责、新建模块流程、文件命名 |
| `api-conventions.md` | `api/**`, 响应/分页包 | 路由、响应结构、错误码、Swagger |
| `database-conventions.md` | `model/**`, 迁移 | GORM、DAO、事务、迁移、并发锁 |
| `testing-conventions.md` | `**/*_test.go` | 表驱动、mock、覆盖率、断言 |
| `security-conventions.md` | 全局 | 认证授权、租户隔离、输入校验、密钥 |
| `logging-conventions.md` | 全局 | 结构化日志、级别、敏感信息 |
| `git-commit-conventions.md` | 全局 | 分支命名、Conventional Commits |
| `frontend-conventions.md` | `web/**` | TypeScript / Vue / API 层 / Pinia / 构建 / e2e 门禁 |

### Skills 索引（12 份）

| 文件 | 何时加载 | 产出 |
|------|----------|------|
| `requirement-clarify` | 需求模糊、编码前对齐 | 需求规格（用例、领域模型、验收标准） |
| `ddd-feature-dev` | 实现新业务功能 | 分 10 阶段生成 DDD 分层代码 |
| `api-design` | 设计新接口 | 端点、DTO、错误码、Swagger 注释 |
| `defect-prevention` | 实现前 / 提交前（所有业务变更） | 命中失误模式清单 + 防线 + 回归证据 |
| `tdd-workflow` | 写测试、修 bug、补覆盖 | 红-绿-重构的测试代码 |
| `ddd-code-review` | 合并前架构审查 | P0/P1/P2 架构问题报告 |
| `go-code-review` | 合并前代码质量审查 | Critical/Major/Minor 问题报告 |
| `security-review` | 合并前安全审查 | 安全风险与修复方案 |
| `git-workflow` | 建分支、提交、合并 | 合规分支与提交、审查流程 |
| `release-checklist` | 发布上线前 | 8 阶段发布门禁报告 |
| `frontend-feature-dev` | 前端加页面 / 对接接口 | Vue 分层代码与类型校验 |
| `e2e-workflow` | 前端认证 / 请求封装 / 主流程 / 契约变更 | Playwright 用例、mock/ci/live 模式选择与 e2e 门禁报告 |

## 三、全流程任务路由

根据任务所处阶段，加载对应技能：

```
1. 需求  → requirement-clarify       （模糊需求 → 结构化规格；新口径沉淀 CONTEXT.md / docs/adr）
2. 设计  → api-design + ddd-architecture 规则
3. 实现  → defect-prevention（反推防线）+ ddd-feature-dev / frontend-feature-dev
4. 测试  → tdd-workflow（后端）/ e2e-workflow（前端强制门禁）
5. 审查  → ddd-code-review → go-code-review → security-review（MR 上另有 AI 审查评论）
6. 提交  → git-workflow + git-commit-conventions 规则
7. 发布  → release-checklist
```

- 简单任务可跳过需求阶段，但**审查与测试不可跳过**
- 新增模块必须先读 `module-conventions.md`，并在 `app/modules.go` 的 `registeredModules` 注册、在相关进程画像的 `modules` 中启用
- 改动进程画像 / 授权模式时，必须同步核对 `app/profile.go` 校验规则与各进程入口
- 修改数据库结构必须新增 `migrations/` 下的 up/down SQL（`golang-migrate`），不要改已应用旧迁移
- 新增定时任务在 `cmd/job/main.go` 的 `registerJobs()` 注册
- 涉及 auth / RBAC / 密钥的改动必须加载 `security-conventions.md` + `security-review`
- 涉及 `web/` 的改动必须加载 `frontend-conventions.md` + `frontend-feature-dev`
- 前端改动命中认证链路、公共请求封装、跨页主流程、契约变更或发布冒烟时，必须追加加载 `e2e-workflow`
- 后端 DTO 变更时，必须同步更新前端 `web/{project}/src/api/types.ts` 及对应 e2e mock

## 四、编码前必检

每次编写或修改代码前，确认：

1. 已加载任务阶段对应的 skill
2. 已了解相关 rules 的硬约束
3. 已浏览 `CONTEXT.md` 最新口径与相关 `docs/adr/`；新提案与 ADR 冲突时显式指出，禁止静默覆盖
4. 新模块在 `internal/` 下，且知晓 `app/wire.go` 注册要求
5. 领域层不引入第三方依赖，biz 层不写业务规则（守卫测试会拦截）

## 五、提交前必检

```bash
make ci              # 聚合门禁：全进程编译 + vet + 全量测试（含 tests/architecture 架构守卫）

# 涉及 web/ 且命中强制场景时追加：
cd web/{project}
npm run typecheck     # 类型检查
npm run build         # 生产构建
npm run e2e           # mock 模式：本地门禁
npm run e2e:ci        # ci 模式：流水线门禁（禁 only / 重试 / JUnit）
```

- `make ci` 未通过时禁止提交（架构守卫违规即失败，不依赖自觉）；发布前需追加 `npm run e2e:live`（live 模式，仅冒烟）
- 三项代码审查通过（架构 / 质量 / 安全）
- 提交信息符合 Conventional Commits
- 无敏感文件、调试代码、临时文件

## 六、关键约束（红线）

- 模块间禁止直接 import，跨模块协作走端口 + ACL + `app/wire.go` 装配
- 领域层零外部依赖，聚合根必须有业务行为方法（禁止贫血模型）
- 未在某进程画像中启用的模块，禁止在该进程注册路由或初始化其依赖
- 所有响应走 `pkg/response`，错误码落在规定区间
- 所有 GORM 调用带 `WithContext(ctx)`，禁止 SQL 拼接
- 数据库变更走版本化迁移（`migrations/`），禁止用 `AutoMigrate` 代替已发布的迁移脚本
- 禁止硬编码密钥、忽略 error、循环内 defer、业务逻辑 panic
- 用户只能访问自己租户的数据，服务端二次校验权限
- 前端请求走统一 request 封装，禁止组件内直接 fetch
- `web/` 下每个项目独立，禁止跨项目 import 源码
- 前端命中强制场景时 e2e 门禁不可跳过，mock 必须与后端契约一致
- 架构红线由 `tests/architecture/` 守卫机器强制：修改红线必须同步更新守卫测试
- 用户确认的新口径/术语/边界必须沉淀到 `CONTEXT.md`（追加式）；架构选型变更必须建 `docs/adr/`，禁止静默覆盖既有 ADR
- e2e 模式统一由 `web/{project}/e2e/mode.ts` 解析，禁止在多处硬编码 `process.env.E2E_MODE`；live 模式只跑冒烟，不替代 mock / ci 全量门禁

## 七、任务执行协议

1. **定位阶段**：判断任务属于上述哪个阶段
2. **加载规范**：读取对应 skill + 相关 rules
3. **执行并自检**：按 skill 的检查清单逐项核对
4. **验证**：运行编译 / vet / 测试命令
5. **报告**：说明改了什么、验证了什么、遗留什么问题
