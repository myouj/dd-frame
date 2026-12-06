# 0002. 版本化迁移：golang-migrate + go:embed

- 状态：已采纳
- 日期：2026-12-06

## 背景

GORM 的 AutoMigrate 无法表达数据回填、不支持回滚、无法审计变更历史；框架需要一个可版本化、可随二进制分发的迁移方案。

## 决策

- 采用 `golang-migrate` v4，SQL 放 `migrations/`，通过 `go:embed` 编入二进制；命令封装在 `app/migrate.go`，CLI 入口为 `cmd/dbinit`。
- 规则：已应用迁移不可修改，只允许前向新增；每份 up 必须有成对 down；守卫 `tests/architecture/migrations_test.go` 检查成对与命名。
- 实现要点（踩坑记录）：MySQL DSN 必须追加 `multiStatements=true`，否则多语句迁移报 1064；打开迁移实例用 `mysql.WithConnection`（从 GORM 池借专用连接），不用 `WithInstance`——后者的 `Close()` 会连带关闭共享 `sql.DB`，导致后续 "database is closed"。

## 备选方案

- GORM AutoMigrate：无法回滚、无序号语义，放弃（仅允许 seed 数据使用）。
- 独立迁移工具（外部 binary）：部署多一个工件，放弃 embed 方案。

## 后果

- 迁移随二进制分发，`make db-init` 即可初始化。
- 新增迁移必须同时写 up/down；down 只做结构性回滚，不承诺恢复被删除的数据。
- DSN 构造集中在 `app/migrate.go`，改动连接串需回归迁移用例。
