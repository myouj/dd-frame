# 0001. 多进程入口与进程画像

- 状态：已采纳
- 日期：2026-12-06

## 背景

框架最初只有单一入口，所有路由与中间件耦合在一起：管理后台与业务 API 共用同一授权面，任务进程也要连上全套 HTTP 依赖。需要对「不同入口选择不同授权与 API」提供框架级支持。

## 决策

- 进程入口拆分为 `cmd/server`（主 API）、`cmd/admin`（管理后台）、`cmd/job`（xxl-job 执行器）、`cmd/dbinit`（迁移/种子）；根 `main.go` 降级为 server 兼容入口。
- 每个进程由 `ProcessProfile`（`app/profile.go`）声明：授权模式 `none/jwt/jwt+rbac`、NeedDB/NeedRedis、启用的业务模块、Swagger 与端口。
- `app/wire.go` 是唯一 Composition Root，按画像装配中间件与模块路由；未启用的模块不注册路由、不初始化依赖。
- `config.yaml` 的 `profiles` 段可按字段覆盖内置画像；解析时统一校验（`jwt+rbac` 必须启用 auth、模块必须已注册）。

## 备选方案

- 每个进程各自独立二进制 + 复制装配代码：灵活但装配逻辑漂移，放弃。
- 单进程 + 路由前缀区分：无法隔离授权面与依赖面，放弃。

## 后果

- 新增进程入口只需声明画像，不写装配代码。
- 新增业务模块必须在 `app/modules.go` 注册并加入目标画像，否则运行时静默不生效（守卫：`tests/architecture/profile_test.go`）。
- 覆盖配置可能与内置画像冲突，校验失败即启动失败（fail fast）。
