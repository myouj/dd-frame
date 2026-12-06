---
name: e2e-workflow
description: Frontend e2e testing workflow with Playwright. Use when frontend changes under web/ touch authentication, the shared request layer, cross-page flows, or backend DTO contracts. Covers the mock/ci/live test mode matrix, mock fixtures, user-facing selectors, three-layer assertions, commands, and the release gate.
---

# 前端 E2E 测试工作流

在 `web/{project}/` 下编写或运行 Playwright e2e 测试，遵循 `frontend-conventions` 规则。

## 何时使用

命中任意一条即**必须**执行本工作流，未通过不得提交或发布：

| 触发场景 | 典型改动 |
|----------|----------|
| 认证 / 授权链路 | 登录、登出、路由守卫、401/403、权限判断 |
| 公共请求封装 | `src/api/request.ts` 的 Token 注入、错误码、响应解析 |
| 跨页主流程 | 创建 → 提交 → 取消，或任何多步业务闭环 |
| 契约变更 | 后端 DTO / 接口路径 / HTTP 方法变化，前端 `types.ts` 同步 |
| 发布前冒烟 | 每次前端版本发布 |

仅修改样式、文案、独立展示组件且不触碰上述链路时，可跳过 e2e，但仍需通过 `typecheck` 与 `build`。

## 测试模式矩阵（先选模式，再写用例）

每个前端项目必须支持三种标准模式。模式由 `e2e/mode.ts` 的 `resolveE2eMode()` **单一解析**，`playwright.config.ts` 与 `e2e/fixtures.ts` 共用其结果，禁止各自读取 `process.env.E2E_MODE`：

| 模式 | 命令 | 触发时机 | 数据源 | 断言严格度 | 门禁行为 |
|------|------|----------|--------|------------|----------|
| `mock`（默认） | `npm run e2e` | 本地开发、提交前自检 | `fixtures.ts` 拦截 `/api/v1/**`，契约一致的 mock | **三层**：用户可见结果 + 请求契约（Token/Content-Type/body）+ 错误路径 | 提交前必过 |
| `ci` | `npm run e2e:ci` | CI 流水线、合并前 | 同 mock，确定性 fixture | 同三层，且禁止 `test.only`、失败自动重试 2 次、产出 JUnit 报告 | 阻断合并；失败即红灯 |
| `live` | `npm run e2e:live` | 联调验收、发布前冒烟 | 真实后端（`VITE_API_PROXY`），不安装 mock | **冒烟级**：仅用户可见结果 + 真实数据可达；不注入错误码、不校验 mock 请求日志 | 发布前必过；需后端 + `make db-seed` |

关键约定：

- 未显式设置 `E2E_MODE` 时，`CI` 环境解析为 `ci`，本地解析为 `mock`；非法值直接报错，禁止静默降级
- `ci` 与 `mock` 共用全部用例且必须全绿；`live` **只运行** `e2e/smoke.live.spec.ts`（其余 spec 在非 live 模式下运行），不把错误注入类用例打到真实后端
- 新增前端项目时，三种模式的脚本与 `mode.ts` 一并从 `projectx` 复制，禁止只复制 `playwright.config.ts`

## Phase 1：确认契约

1. 读取后端 `service/app_service.go` 的 Input/Output DTO 与 `api/http_handler.go` 的路径、方法
2. 读取前端 `src/api/types.ts`，确认字段名与 json tag 一致
3. 列出需要 mock 的接口清单：

```markdown
| 接口 | 方法 | 请求体 | 响应 data |
|------|------|--------|-----------|
| /auth/login | POST | { username, password } | { token, roles } |
| /order | POST | { customerId, items } | CreateOrderResult |
```

## Phase 2：准备 mock fixture

- 每个项目在 `e2e/fixtures.ts` 集中维护 mock，**默认拦截 `/api/v1/**`**，不依赖后端
- mock 响应必须与真实契约一致：状态码、`code`、`message`、`data` 结构与后端相同
- 用 `page.route('**/api/v1/**', handler)` 统一兜底，再对单个用例注册更具体的路由覆盖错误场景（后注册优先）
- 记录请求日志（method / path / headers / body），用于断言请求契约
- `mock` / `ci` 模式安装 mock；`live` 模式不安装 mock，走真实后端，仅用于联调与发布前冒烟
- 三种模式共用同一套 fixture 文件；模式切换只影响是否安装路由，禁止为不同模式维护多份 mock 数据

## Phase 3：编写用例

每个主流程至少覆盖三层断言：

1. **用户可见结果**：页面文案、状态徽标、跳转目标
2. **请求契约**：`Authorization: Bearer`、Content-Type、关键请求体字段
3. **错误路径**：业务错误码展示、401 清 Token 并跳登录

选择器优先级（从高到低）：

```text
getByRole > getByLabel > getByText > data-testid > CSS 选择器
```

禁止：
- `page.waitForTimeout` / 固定 sleep，改用 `expect` 自动轮询
- `test.only` / `test.skip` 提交到仓库（live 冒烟的 skip 除外）
- 断言写死 URL 编码，改用 `toHaveURL((url) => url.searchParams.get('redirect') === '/orders')`

示例：

```ts
test('创建订单携带 Token', async ({ page, mockApi }) => {
  await login(page)
  await page.getByRole('button', { name: '创建订单' }).click()

  await expect(page.locator('.badge')).toHaveText('Draft')
  const created = mockApi.requests.find((r) => r.path === '/order')
  expect(created?.headers.authorization).toBe('Bearer e2e-token')
})
```

## Phase 4：运行

```bash
cd web/{project}
npm run e2e          # mock 模式：本地自检，自动拉起独立端口的 Vite
npm run e2e:ci       # ci 模式：流水线门禁，禁 only + 重试 + JUnit 报告
npm run e2e:ui       # mock 模式交互调试（trace / 步骤回放）
npm run e2e:live     # live 模式：真实后端冒烟，需先启动后端并执行 make db-seed
```

- 可显式用 `E2E_MODE=mock|ci|live` 覆盖脚本默认值；值非法时 `resolveE2eMode()` 直接报错
- e2e 使用独立端口 `E2E_PORT`（默认 5188），禁止复用开发中的 5173 服务
- 失败时查看 `test-results/` 下的截图与 `error-context.md`；ci 模式额外看 `test-results/junit.xml`，优先判断是页面缺陷还是 mock 失真

## Phase 5：门禁

按阶段选模式，任一失败即阻断，禁止以「本地手动验证过」替代：

```bash
# 本地提交前
npm run typecheck && npm run build && npm run e2e        # mock 模式

# CI / 合并前（流水线自动执行）
npm run typecheck && npm run build && npm run e2e:ci     # ci 模式

# 发布前（需后端 + make db-seed）
npm run e2e:live                                         # live 模式
```

`mock` 与 `ci` 必须全绿；`live` 只在发布前跑冒烟，不用它替代功能用例。

## 反模式

- mock 返回与后端不符的字段或状态值，导致测试通过但联调失败
- 只测「点了按钮」不测结果，断言粒度不足
- 用 CSS 路径定位频繁变动的 DOM
- 把后端缺陷用 mock 掩盖（mock 必须反映真实契约）
- 在 e2e 里重复写单元测试已覆盖的纯函数逻辑
- 在配置或用例里各自读 `process.env.E2E_MODE` 判断模式，绕过 `mode.ts` 单一事实来源
- 用 `live` 模式跑错误注入 / 请求日志断言，污染真实后端数据
- 用 `mock` 模式结果代替发布前 `live` 冒烟

## 检查清单

- [ ] 命中触发场景已全部列出，并已按阶段选定 mock / ci / live 模式
- [ ] mock 与后端 DTO / 接口路径一致
- [ ] 覆盖正常路径 + 错误路径 + 请求契约（mock / ci 三层断言）
- [ ] 使用可访问性选择器，无固定 sleep
- [ ] 模式解析统一走 `e2e/mode.ts`，未在多处硬编码 `process.env.E2E_MODE`
- [ ] `typecheck` / `build` / `e2e`（mock）/ `e2e:ci`（流水线）全部通过
- [ ] 发布前已跑 `e2e:live`

## 衔接

- 前置：`frontend-feature-dev` 完成实现，`api-design` 确定契约
- 后续：`git-workflow` 提交前检查、`release-checklist` 发布门禁
