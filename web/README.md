# web/ — 前端项目目录

本目录用于存放基于 dd-frame 后端的前端项目，支持多项目并存。

## 目录约定

```
web/
├── README.md           # 本说明
└── {project}/          # 每个前端项目一个独立子目录
    ├── package.json    # 独立依赖，互不影响
    ├── vite.config.ts  # 独立端口与代理配置
    ├── playwright.config.ts  # 独立 e2e 端口（默认 5188）
    ├── e2e/            # Playwright 用例与 mock fixture
    └── src/
```

- 每个子目录是一个**独立前端工程**，拥有自己的 `package.json`、依赖和构建产物
- 项目名用小写英文 + 连字符（如 `projectx`、`admin-console`），禁止中文和大写
- 项目之间禁止交叉 import；公共代码如需复用，应发布为独立 npm 包
- 每个项目必须包含 `.gitignore`（排除 `node_modules/`、`dist/`、`.env`）
- 每个项目必须提供 `.env.example` 作为配置模板

## 当前项目

| 目录 | 技术栈 | 说明 | 端口 |
|------|--------|------|------|
| [`projectx/`](projectx/) | Vue 3 + Vite + TypeScript + Pinia + Playwright | 完整示例：登录 + 订单创建/提交/取消 + e2e | 5173（e2e 独立 5188） |

## 快速启动（以 projectx 为例）

```bash
# 1. 启动后端（另一个终端）
cd ../..                  # 回到 dd-frame 根目录
cp config/config.example.yaml config/config.yaml
make run                  # HTTP :8080，首次需 make db-seed 初始化 admin 用户

# 2. 启动前端
cd web/projectx
cp .env.example .env
npm install
npm run dev               # http://localhost:5173
```

默认账号：`admin` / `admin123`

## 新增前端项目

```bash
cd web
cp -r projectx {new-project}
cd {new-project}
# 1. 修改 package.json 的 name
# 2. 修改 .env 中的 VITE_PORT（避免与已有项目冲突）
# 3. 修改 playwright.config.ts 的 E2E_PORT（避免与已有项目冲突）
# 4. 保留 e2e/mode.ts 与 package.json 的 e2e / e2e:ci / e2e:ui / e2e:live 脚本
# 5. 按需删除不需要的 api / views / components
npm install
npm run dev
```

命名示例：`web/admin-console/`、`web/mobile-h5/`。

## 前后端契约

前端 API 层严格对齐后端 DTO：

| 前端文件 | 对应后端 |
|----------|----------|
| `src/api/types.ts` | 各模块 `service/app_service.go` 的 Input/Output |
| `src/api/request.ts` | `pkg/response.Response` + JWT Bearer 鉴权 |
| `src/api/auth.ts` | `internal/auth/api/http_handler.go` |
| `src/api/order.ts` | `example/order/api/http_handler.go` |

后端变更 DTO 时，前端类型定义与 `e2e/fixtures.ts` 中的 mock 必须同步更新。

## E2E 测试（前端变更门禁）

```bash
cd web/projectx
npm run e2e          # mock（默认）：本地自检，自动拉起 5188 端口的 Vite，无需后端
npm run e2e:ci       # ci：流水线门禁，禁 test.only + 重试 2 次 + JUnit 报告
npm run e2e:ui       # mock 交互调试，可回放 trace
npm run e2e:live     # live：真实后端冒烟（需先启动后端 + make db-seed）
```

三种标准模式由 `e2e/mode.ts` 的 `resolveE2eMode()` 单一解析，`playwright.config.ts` 与 `e2e/fixtures.ts` 共用结果；未设置 `E2E_MODE` 时 `CI` 环境默认 `ci`、本地默认 `mock`，非法值直接报错。

| 模式 | 命令 | 触发时机 | 数据源 | 断言严格度 | 门禁行为 |
|------|------|----------|--------|------------|----------|
| `mock`（默认） | `npm run e2e` | 本地开发、提交前 | mock 拦截 `/api/v1/**` | 三层全量：可见结果 + 请求契约 + 错误路径 | 提交前必过 |
| `ci` | `npm run e2e:ci` | CI 流水线、合并前 | 同 mock | 三层 + 禁 only + 重试 + JUnit | 阻断合并 |
| `live` | `npm run e2e:live` | 联调、发布前 | 真实后端 | 冒烟级，仅用户可见结果 | 发布前必过 |

**强制触发**：认证 / 授权链路（登录、401、路由守卫）、公共请求封装 `request.ts`、跨页主流程、后端 DTO 或接口契约变更、发布前冒烟。仅样式 / 文案 / 独立展示组件改动可跳过。

- 现有 6 条用例：未登录跳转、登录成功、登录失败错误码、401 清 Token、创建→提交→取消主流程、业务错误码展示（另 1 条 live 冒烟默认跳过）
- mock 严格对齐后端契约，并断言 `Authorization`、form-urlencoded 等请求细节
- `live` 只运行 `smoke.live.spec.ts`，不向真实后端注入错误码、不校验 mock 请求日志
- e2e 使用独立端口 `E2E_PORT`（默认 5188），避免占用开发中的 5173；失败截图与上下文在 `test-results/`，ci 另有 `test-results/junit.xml`
- 提交前顺序：`npm run typecheck` → `npm run build` → `npm run e2e`；流水线追加 `npm run e2e:ci`；发布前追加 `npm run e2e:live`

新增前端项目时，需连同 `e2e/mode.ts` 与三种模式脚本一并复制；`playwright.config.ts` 的 `E2E_PORT` 必须避开已有项目。

## 规范

编写前端代码前请加载：

- `.agent/rules/frontend-conventions.md` — 前端编码规范（自动生效）
- `.agent/skills/frontend-feature-dev/SKILL.md` — 前端功能开发工作流
- `.agent/skills/e2e-workflow/SKILL.md` — e2e 门禁工作流（命中强制场景时必读）
