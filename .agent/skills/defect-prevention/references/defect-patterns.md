# 开发失误模式与防线

每条模式：**失误描述 → 防线（落在拥有规则的层）→ 最小回归**。新增条目注明来源日期；与现行契约冲突时以契约为准。

| ID | 失误模式 | 防线 | 最小回归 |
|----|----------|------|----------|
| P01 | 租户查询漏 `organization_id`，跨租户读到他人数据 | service 层授权 + model 层查询强制租户条件；DAO 禁止无租户上下文的全表查询 | 越权访问用例：用户 A 的 token 读用户 B 的资源 → 404/403 |
| P02 | 授权判断散落在 handler/前端，服务端不二次校验 | 授权只写在 service 层；前端权限只控制显示 | 直接 curl 带 Bearer 调被隐藏的接口 → 服务端拒绝 |
| P03 | 后端 DTO 变更未同步前端 `types.ts` 与 e2e mock | 契约变更同一 MR 内同步三层（DTO/types/mock）；e2e mock 与 DTO 逐字段对齐 | 命中契约变更场景时 `e2e`（mock 模式）必须更新并通过 |
| P04 | 401 处理不一致：清 Token 不跳转、登录失败误清 Token | 统一在 `request.ts`：仅 `auth: true` 请求触发清 Token 并派发事件，路由守卫跳转 | e2e：接口 401 → Token 清除 + 跳登录带 redirect；登录失败码不误清 |
| P05 | 取消类接口 Content-Type 误用（后端 `PostForm` 却发 JSON） | api 层按后端读取方式选择 body 编码；mock 断言 Content-Type | e2e 请求契约断言 `application/x-www-form-urlencoded` |
| P06 | 迁移只写 up 不写 down，或修改已应用迁移 | 守卫 `tests/architecture/migrations_test.go` 检查成对；红线禁止改已应用迁移 | 守卫测试自身（注入缺失 down 即失败） |
| P07 | 模块未在画像注册却期待路由生效，或未启用模块注册了路由 | 新模块先在 `app/modules.go` 注册、再加入目标画像；守卫校验 jwt+rbac 必含 auth | `tests/architecture/profile_test.go`；进程冒烟：未启用模块路由 404 |
| P08 | e2e mock 伪造字段/状态值骗过测试（mock 失真） | mock 响应结构与后端契约一致，来源以 `app_service.go` DTO 为准；评审核对 mock 与 DTO diff | code review 逐字段核对；联调前 `e2e:live` 冒烟 |
| P09 | 错误码越出规定区间或复用他人区间 | 错误码集中在错误码定义文件，按模块分区间；response 包校验 | 新错误码需落在模块区间，越界时 review P1 |
| P10 | 响应不走 `pkg/response` 统一结构（自拼 map） | handler 返回一律 `response.XXX(c, ...)`；评审 grep `c.JSON` 直调 | grep 检查：handler 中除 response 包外无裸 `c.JSON` |
| P11 | 热路径 N+1 / 大表全量扫描 | 分页内存与响应体积与页大小成比例；大事实表单次扫描；查询改动提供前后 `EXPLAIN ANALYZE` | 列表接口 SQL 条数固定，不随行数增长 |
| P12 | 领域层引入框架依赖 / 跨模块 import | 守卫 `tests/architecture/layering_test.go`、`module_isolation_test.go` 机器拦截 | 守卫测试自身（注入违规 import 即失败） |

## 追加规则

- 新模式的来源必须是真实缺陷（测试打回、线上问题、评审 P0/P1），不接受纯假设。
- 每条必须有「防线 + 回归」两列；只有口号没有回归的条目不收录。
