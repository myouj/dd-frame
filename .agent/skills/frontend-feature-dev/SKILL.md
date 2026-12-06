---
name: frontend-feature-dev
description: Guide frontend feature development for web/{project} Vue 3 + Vite + TS projects. Use when adding new pages, API integrations, or UI features to any frontend project under web/. Covers API layer alignment with backend DTOs, routing, Pinia state, views/components, build verification, and the mandatory Playwright e2e gate.
---

# 前端功能开发

在 `web/{project}/` 下开发前端功能，遵循 `frontend-conventions` 规则。

## 何时使用

- 新增页面 / 路由
- 对接新的后端接口
- 在已有前端项目中增加功能
- 从 `projectx` 模板创建新的前端项目

## 开发流程

### Phase 1：确认项目与契约

1. 确定目标项目：`web/{project}/`
2. 读取后端对应模块的 `service/app_service.go`，提取 Input/Output DTO
3. 确认接口路径、HTTP 方法、权限要求、错误码

```markdown
## 契约清单
| 接口 | 方法 | 路径 | 权限 | 请求类型 | 响应类型 |
|------|------|------|------|----------|----------|
| 创建订单 | POST | /order | Bearer | CreateOrderRequest | CreateOrderResult |
```

### Phase 2：定义类型（api/types.ts）

- 与后端 DTO 字段一一对应，camelCase
- 金额用 `number`（分）或后端返回的元格式字符串，禁止混用
- 错误码用 `as const` 常量集中定义

### Phase 3：封装接口（api/*.ts）

按业务模块新建接口文件，如 `api/product.ts`：

```ts
import { request } from './request'
import type { CreateProductRequest, ProductResult } from './types'

export function createProduct(data: CreateProductRequest): Promise<ProductResult> {
  return request<ProductResult>('/product', { method: 'POST', body: data })
}
```

- 后端用 `c.PostForm` 的接口必须用 `form` 参数
- 公开接口必须传 `auth: false`
- 禁止在组件内直接调用 `fetch`

### Phase 4：状态（stores/，按需）

- 跨页面共享的状态放 Pinia store
- 权限判断集中在 auth store
- 单一页面内的状态用 `ref` 即可，禁止过度设计 store

### Phase 5：路由（router/index.ts）

```ts
{
  path: '/products',
  name: 'products',
  component: ProductView,
  meta: { requiresAuth: true, permission: 'product:read' },
}
```

- 需要认证加 `requiresAuth`
- 需要权限加 `permission`（在守卫中配合 `hasPermission` 判断）

### Phase 6：页面与组件

- `views/` 放页面，负责编排 API 调用和状态
- `components/` 放可复用 UI，通过 props / emits 通信
- 组件只做展示与事件抛出，禁止在组件中写业务逻辑
- 错误处理统一展示 `ApiError.code` + `message`

```ts
async function handleSubmit() {
  error.value = ''
  try {
    await createProduct(form.value)
  } catch (e) {
    error.value = e instanceof ApiError ? `[${e.code}] ${e.message}` : '操作失败'
  }
}
```

### Phase 7：验证（含 e2e 门禁）

```bash
cd web/{project}
npm run typecheck   # 类型检查（含 e2e 代码）
npm run build       # 生产构建
npm run e2e         # mock 模式，本地自检
npm run e2e:ci      # ci 模式，流水线门禁（禁 only / 重试 / JUnit）
```

**必须执行 e2e 的场景**：认证 / 授权链路、公共请求封装（`request.ts`）、跨页主流程、后端 DTO 或接口契约变更、发布前冒烟。仅样式 / 文案 / 独立展示组件改动可跳过，但 typecheck 与 build 不可跳过。

e2e 编写要点：

- 三种模式 `mock` / `ci` / `live` 由 `e2e/mode.ts` 单一解析，用例与配置共用；矩阵见 `e2e-workflow`
- mock / ci 模式拦截 `**/api/v1/**`，无需后端；mock 必须与真实 DTO 契约一致
- 断言用户可见结果 + 请求契约（Token / Content-Type / body）+ 错误路径
- 未登录跳转、401 清 Token、业务错误码展示至少各有一条用例
- live 模式只做真实后端冒烟，不注入错误码；详细流程加载 `e2e-workflow` 技能

联调前确认 `.env` 中 `VITE_API_PROXY` 指向正确后端地址；发布前运行 `npm run e2e:live` 做真实后端冒烟。

## 新建前端项目

从 `projectx` 复制：

```bash
cp -r web/projectx web/{new-project}
cd web/{new-project}
```

必须修改：
1. `package.json` 的 `name`
2. `.env.example` 的 `VITE_PORT`（避免端口冲突）
3. `playwright.config.ts` 的 `E2E_PORT`（避免与已有项目冲突）
4. `src/api/request.ts` 的 `TOKEN_KEY`（加项目前缀）及 `e2e/fixtures.ts` 的同名常量
5. 保留 `e2e/mode.ts` 与 `package.json` 的 `e2e` / `e2e:ci` / `e2e:ui` / `e2e:live` 脚本，确保三种模式可用
6. 删除不需要的 api / views / components

## 检查清单

- [ ] 后端 DTO 与前端类型同步
- [ ] 接口走统一 request 封装
- [ ] 权限判断在 store 中集中处理
- [ ] 页面组件无业务逻辑
- [ ] 错误展示包含错误码
- [ ] 类型检查、构建与 e2e（触发时）全部通过，本地 mock 与流水线 ci 均覆盖
- [ ] 正常与错误路径均有 e2e 用例覆盖
- [ ] e2e mock 与后端契约一致，模式统一走 `e2e/mode.ts`

## 衔接

- 设计阶段：`api-design` 产出接口定义
- 实现后：`frontend-conventions` 自检 + `npm run build` 验证
- 命中强制场景：加载 `e2e-workflow` 完成测试门禁
