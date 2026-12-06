---
description: 数据库与 GORM 使用规范。编写或修改 model/ 层、数据库迁移、SQL 查询、事务时自动应用。
globs: ["**/model/**/*.go", "cmd/dbinit/**/*.go", "migrations/**", "app/database.go", "app/migrate.go"]
---

# 数据库使用规范

## 分层边界

- `model/repo.go`：仓储接口，参数和返回值必须是领域对象，禁止暴露 DB 模型
- `model/dao.go`：GORM 实现 + converter，禁止把 GORM 类型泄漏到领域层
- 领域层禁止出现 GORM tag、`gorm.Model`、表名等持久化细节
- 每个 DAO 必须有编译期接口校验：`var _ XxxRepo = (*XxxDAO)(nil)`

## GORM 使用

- 所有查询必须通过 `WithContext(ctx)` 传入 context，禁止使用 `db.Raw()` 不传 context
- 所有写操作必须检查 GORM 返回的 `Error`，禁止忽略
- 记录不存在用 `errors.Is(err, gorm.ErrRecordNotFound)` 判断，转换为领域错误
- 禁止在 model 层以外拼接 SQL，禁止字符串拼接构造查询条件
- 列表查询必须显式指定排序，禁止依赖数据库默认顺序

## 模型定义

```go
type OrderModel struct {
    ID        int64     `gorm:"primaryKey;autoIncrement"`
    OrderNo   string    `gorm:"size:64;not null;uniqueIndex"`
    CreatedAt time.Time `gorm:"autoCreateTime"`
    UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (OrderModel) TableName() string { return "t_order" }
```

- 表名统一前缀 `t_`， snake_case 命名
- 主键用 `int64`，自增，禁止用 UUID 作数据库主键（业务编号另行定义）
- 金额、数量用 `int64`，禁止用 float
- 必须定义 `TableName()`，禁止依赖 GORM 默认复数推导
- 字段必须有明确的 `size` / `not null` / `index` 约束

## Converter

- 领域对象 ↔ DB 模型转换在 `model/dao.go` 内用独立函数完成
- converter 函数命名：`entityToModel` / `modelToEntity`
- 禁止在 biz / service / api 层出现 DB 模型

## 事务

- 跨仓储的一致性操作必须在 biz 层编排事务，通过端口接口注入事务能力
- 禁止在多个 biz 方法之间隐式共享事务
- GORM 事务写法：

```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    // 所有操作使用 tx
    return nil
})
```

- 事务内禁止远程调用（HTTP / RPC / 消息发送），避免长事务

## 迁移（golang-migrate）

- 表结构变更**必须**通过 `migrations/{version}_{name}.up.sql` / `.down.sql` 管理，由 `cmd/dbinit` 执行
- 禁止在生产流程使用 `AutoMigrate` 改表；种子数据初始化（`--seed`）只写数据，不建表
- SQL 通过 `go:embed` 编译进二进制（`migrations/embed.go`），运行时不依赖外部目录
- 迁移文件版本号递增追加，**禁止修改已应用的旧迁移**
- 每个迁移必须有对应 down 脚本；破坏性变更（删列 / 改类型）必须附数据迁移方案
- 新增字段必须允许 NULL 或提供默认值，保证向后兼容
- 迁移专用连接从 GORM 池借出（`WithConnection`），禁止关闭主连接池；DSN 含 `multiStatements=true`

## 并发与锁

- 涉及库存、余额等并发敏感操作，使用 Redis 分布式锁，禁止依赖数据库行锁做业务互斥
- 锁必须有超时时间和唯一持有标识，释放时校验持有者
- 唯一性约束必须在数据库层加唯一索引，禁止只在代码层校验

## 检查清单

- [ ] 仓储接口使用领域对象，实现有 `var _` 校验
- [ ] 所有 GORM 调用带 `WithContext(ctx)`
- [ ] 所有写操作检查 Error
- [ ] DB 模型不外泄到 model 层以外
- [ ] 表名有 `t_` 前缀并定义 `TableName()`
- [ ] 列表查询有显式排序和分页上限
- [ ] 金额 / 数量用整数
- [ ] 新增迁移有 up/down 脚本，版本号递增，未改动旧迁移
- [ ] 破坏性变更有数据迁移方案
- [ ] 唯一性由数据库索引保证
