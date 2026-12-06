package main

import (
	"fmt"
	"os"

	"github.com/example/dd-frame/app"
)

// main 是向后兼容的默认入口，等价于 cmd/server。
//
// 多进程改造后，推荐按进程分别构建：
//
//	go run ./cmd/server   # 主 API（JWT+RBAC，auth+order）
//	go run ./cmd/admin    # 管理后台（JWT+RBAC，仅 auth）
//	go run ./cmd/job      # xxl-job 执行器
//
// 保留根 main 是为了兼容 `go run main.go` / `make run` 的旧用法。
func main() {
	configPath := app.ConfigPath()
	if err := app.RunHTTPProcess(configPath, "server"); err != nil {
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}
