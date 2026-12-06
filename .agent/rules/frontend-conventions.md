---
description: 前端编码规范。编写或修改 web/ 下任意前端项目的 Vue/TS/JS/CSS 代码时自动应用。
globs: ["web/**/*.ts", "web/**/*.vue", "web/**/*.js", "web/**/*.css", "web/**/package.json", "web/**/vite.config.ts", "web/**/playwright.config.ts", "web/**/e2e/**"]
---

# 前端编码规范

适用于 `web/{project}/` 下所有前端项目（当前技术栈：Vue 3 + Vite + TypeScript + Pinia）。

## 项目边界

- 每个 `web/{project}/` 是独立工程，禁止跨项目直接 import 源码
- 依赖写在各自 `package.json`，禁止在根目录安装前端依赖
- 每个项目必须有 `.gitignore`（`node_modules/`、`dist/`、`.env`）和 `.env.example`
- 端口由 `VITE_PORT` 配置，新增项目禁止与现有项目端口冲突

## TypeScript

- 开启 `strict: true`，禁止使用 `any`（第三方库类型缺失时用 `unknown` + 类型守卫）
- 禁止用 `@ts-ignore` / `@ts-expect-error` 绕过类型检查
- 接口名不加 `I` 前缀，类型用 `type`，需要扩展时用 `interface`
- 后端 DTO 类型统一定义在 `src/api/types.ts`，字段与 Go 的 json tag 保持一致（camelCase）
- 后端字段变更时，前端类型必须同步更新
- 常量用 `as const` 定义，禁止硬编码散落的字符串

## 目录结构

```
web/{project}/
├── src/
│   ├── api/          # 接口层：request 封装 + 各业务模块接口 + 类型定义
│   ├── router/       # 路由定义与守卫
│   ├── stores/       # Pinia 状态
│   ├── views/        # 页面级组件（对应路由）
│   ├── components/   # 可复用组件
│   └── styles.css    # 全局样式
├── e2e/              # Playwright 用例与 mock fixture
└── playwright.config.ts
```

- `views/` 只放路由页面，`components/` 只放可复用组件，禁止混放
- 组件用 `<script setup lang="ts">` 单文件组件格式
- 组件名用 PascalCase，文件名与组件名一致

## API 层

- 所有请求走 `src/api/request.ts` 统一封装，禁止在组件中直接调用 `fetch` / `axios`
- 统一处理 `{ code, message, data }` 响应结构，`code !== 0` 必须抛出 `ApiError`
- 认证接口的 Token 自动注入 `Authorization: Bearer <token>`
- 401 响应必须清除本地 Token，由路由守卫跳转登录页
- 后端用 `c.PostForm` 读取的接口（如取消订单）必须用 `application/x-www-form-urlencoded`
- 金额字段：后端返回元格式字符串，前端展示时禁止再做单位换算
- 错误提示展示 `ApiError.code` + `message`，禁止只显示「操作失败」

## 状态管理

- 全局状态用 Pinia，组件内部状态用 `ref` / `reactive`
- 权限判断集中在 auth store 的 `hasRole` / `hasPermission`，禁止在组件内散落判断
- admin 角色绕过权限的逻辑只允许在 auth store 中存在
- Token 存储 key 用 `{project}_token` 前缀，避免多个前端项目在同一域名下冲突

## 路由

- 需要认证的路由加 `meta: { requiresAuth: true }`，由 `beforeEach` 守卫统一拦截
- 登录页加 `meta: { public: true }`
- 路由跳转禁止硬编码 URL，用 `{ name: 'xxx' }`

## 样式

- 颜色、间距等设计变量定义在 `:root`，禁止在组件中硬编码魔法值
- 组件私有样式用 `<style scoped>`
- 禁止使用 `!important`（除非覆盖第三方库）
- 类名用 kebab-case，语义化命名

## 安全

- 禁止在前端硬编码密钥、Token、密码
- 敏感操作（删除、支付）二次确认
- 用户输入必须做基本校验，不依赖后端兜底
- 禁止 `v-html` 渲染用户输入（XSS 风险）
- 环境变量用 `VITE_` 前缀，`.env` 禁止提交

## E2E 测试（强制门禁）

命中以下任一场景，**必须**新增或更新 e2e 用例并通过后方可提交：

- 认证 / 授权链路：登录、登出、路由守卫、401/403、权限判断
- 公共请求封装：`request.ts` 的 Token 注入、统一错误码、响应解析
- 跨页主流程：多步业务闭环（如创建 → 提交 → 取消）
- 契约变更：后端 DTO / 接口路径 / HTTP 方法变化
- 发布前冒烟

仅样式、文案或独立展示组件改动可跳过 e2e，但 typecheck 与 build 不可跳过。

工程约定：

- 使用 Playwright，用例放 `e2e/`，配置放 `playwright.config.ts`，禁止散落在 `src/`
- 必须支持三种标准模式，由 `e2e/mode.ts` 的 `resolveE2eMode()` 单一解析，禁止在别处读 `process.env.E2E_MODE` 判断模式：

| 模式 | 命令 | 触发时机 | 数据源 | 断言严格度 | 门禁行为 |
|------|------|----------|--------|------------|----------|
| `mock`（默认） | `npm run e2e` | 本地开发、提交前 | mock 拦截 `/api/v1/**` | 三层全量 | 提交前必过 |
| `ci` | `npm run e2e:ci` | 流水线、合并前 | 同 mock | 三层 + 禁 only + 重试 + JUnit | 阻断合并 |
| `live` | `npm run e2e:live` | 联调、发布前 | 真实后端 | 冒烟级，仅用户可见结果 | 发布前必过 |

- 未设置 `E2E_MODE` 时，`CI` 环境解析为 `ci`、本地解析为 `mock`；非法值直接报错
- mock 响应必须与后端契约一致，禁止伪造字段或状态值来「骗过」测试
- e2e 使用独立端口 `E2E_PORT`（默认 5188），禁止复用开发中的 dev server
- 选择器优先级：`getByRole` > `getByLabel` > `getByText` > `data-testid` > CSS
- 禁止固定 sleep（用 `expect` 轮询），禁止提交 `test.only`
- mock / ci 模式每个主流程至少断言三层：用户可见结果、请求契约（Token / Content-Type / body）、错误路径
- 401 必须验证「清除 Token + 跳回登录页」，登录接口自身失败不得触发清 Token
- live 模式只跑 `smoke.live.spec.ts`，禁止向真实后端注入错误码或断言 mock 请求日志

详见 `.agent/skills/e2e-workflow/SKILL.md`。

## 构建验证

每次修改后必须通过：

```bash
npm run typecheck   # vue-tsc 类型检查（含 e2e 代码）
npm run build       # 类型检查 + 生产构建
npm run e2e         # mock 模式（触发强制场景时不可跳过）
npm run e2e:ci      # ci 模式（流水线门禁）
```

发布前额外执行 `npm run e2e:live`（需先启动后端并执行 `make db-seed`）。

## 检查清单

- [ ] 类型检查、构建与 e2e（触发时）全部通过
- [ ] 无 `any` / `@ts-ignore`
- [ ] 请求走统一 request 封装
- [ ] 后端 DTO 与前端类型同步
- [ ] 401 清除 Token 并跳转登录，登录失败不误清除
- [ ] 权限判断集中在 store
- [ ] e2e mock 与后端契约一致，覆盖正常与错误路径
- [ ] 无硬编码密钥 / 敏感信息
- [ ] `.env` 未被提交
