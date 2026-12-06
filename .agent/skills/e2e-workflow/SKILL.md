---
name: e2e-workflow
description: Frontend e2e testing workflow with Playwright. Use when frontend changes under web/ touch authentication, the shared request layer, cross-page flows, or backend DTO contracts. Covers mock fixtures, user-facing selectors, three-layer assertions, commands, and the release gate.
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
- `E2E_MODE=live` 时不安装 mock，走真实后端；该模式只用于发布前冒烟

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
npm run e2e          # 默认 mock，自动拉起独立端口的 Vite
npm run e2e:ui       # 交互调试（trace / 步骤回放）
npm run e2e:live     # 真实后端冒烟，需先启动后端并执行 make db-seed
```

- e2e 使用独立端口 `E2E_PORT`（默认 5188），禁止复用开发中的 5173 服务
- 失败时查看 `test-results/` 下的截图与 `error-context.md`，优先判断是页面缺陷还是 mock 失真

## Phase 5：门禁

提交前按顺序全部通过：

```bash
npm run typecheck
npm run build
npm run e2e
```

发布前额外运行 `npm run e2e:live`。任一失败即阻断提交 / 发布，禁止以「本地手动验证过」替代。

## 反模式

- mock 返回与后端不符的字段或状态值，导致测试通过但联调失败
- 只测「点了按钮」不测结果，断言粒度不足
- 用 CSS 路径定位频繁变动的 DOM
- 把后端缺陷用 mock 掩盖（mock 必须反映真实契约）
- 在 e2e 里重复写单元测试已覆盖的纯函数逻辑

## 检查清单

- [ ] 命中触发场景已全部列出
- [ ] mock 与后端 DTO / 接口路径一致
- [ ] 覆盖正常路径 + 错误路径 + 请求契约
- [ ] 使用可访问性选择器，无固定 sleep
- [ ] `typecheck` / `build` / `e2e` 全部通过
- [ ] 发布前已跑 `e2e:live`

## 衔接

- 前置：`frontend-feature-dev` 完成实现，`api-design` 确定契约
- 后续：`git-workflow` 提交前检查、`release-checklist` 发布门禁
