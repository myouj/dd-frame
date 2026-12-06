package main

import (
	"fmt"
	"os"

	"github.com/example/dd-frame/app"
)

//	@title		dd-frame API
//	@version	1.0
//	@description	DDD 模块化单体项目 API 文档（server 进程）
//	@BasePath	/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description			Bearer JWT Token

// server 进程：面向客户端的主 API 服务（JWT + RBAC，启用 auth + order 模块）。
func main() {
	configPath := app.ConfigPath()
	if err := app.RunHTTPProcess(configPath, "server"); err != nil {
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}
