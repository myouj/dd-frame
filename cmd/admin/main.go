package main

import (
	"fmt"
	"os"

	"github.com/example/dd-frame/app"
)

// admin 进程：管理后台 API（JWT + RBAC，仅启用 auth 模块）。
//
// 与 server 的区别由 profile 决定：不加载 order 等面向客户的模块，
// 按需裁剪 API 面。端口、模块等可在 config.yaml 的 profiles.admin 覆盖。
func main() {
	configPath := app.ConfigPath()
	if err := app.RunHTTPProcess(configPath, "admin"); err != nil {
		fmt.Fprintf(os.Stderr, "admin exited with error: %v\n", err)
		os.Exit(1)
	}
}
