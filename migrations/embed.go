// Package migrations 内嵌 GORM/golang-migrate 迁移脚本。
//
// SQL 文件通过 go:embed 编译进二进制，运行时无需携带 migrations 目录，
// 也避免迁移文件被误改。新增迁移时按 {version}_{name}.up.sql / .down.sql 命名。
package migrations

import "embed"

// FS 内嵌全部迁移脚本
//
//go:embed *.sql
var FS embed.FS
