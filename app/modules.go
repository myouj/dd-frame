package app

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/example/dd-frame/example/order"
	authmodule "github.com/example/dd-frame/internal/auth"
	"github.com/example/dd-frame/pkg/auth"
)

// ModuleContext 模块注册所需的共享依赖，由组合根构造。
//
// 模块通过此上下文拿到基础设施，但不感知 app 包本身——
// 依赖方向始终是 app → 模块，模块不反向依赖 app。
type ModuleContext struct {
	DB          *gorm.DB
	JWTMgr      *auth.JWTManager
	SeedEnabled bool
	Checker     auth.PermissionChecker // 由 auth 模块回吐，供其他模块复用（预留）
}

// ModuleRegistrar 模块注册函数
//
// 每个模块把「公开路由」和「受保护路由」分别注册到传入的路由组。
// 返回 PermissionChecker（仅 auth 模块提供，其余返回 nil）。
type ModuleRegistrar func(ctx *ModuleContext, public, protected *gin.RouterGroup) auth.PermissionChecker

// registeredModules 模块注册表。
//
// 新增模块时：
//  1. 在此登记模块名与注册函数
//  2. 在各进程的 Profile.Modules 中按需启用（未启用则不注册任何路由）
var registeredModules = map[string]ModuleRegistrar{
	"auth":  registerAuthModule,
	"order": registerOrderModule,
}

// registerAuthModule 装配并注册认证模块，回吐 PermissionChecker 供其他模块复用。
func registerAuthModule(ctx *ModuleContext, public, protected *gin.RouterGroup) auth.PermissionChecker {
	if ctx.DB == nil {
		return nil
	}
	authAPI, checker := authmodule.Wire(ctx.DB, ctx.JWTMgr, ctx.SeedEnabled)
	authAPI.RegisterPublicRoutes(public)
	authAPI.RegisterRoutes(protected)
	return checker
}

// registerOrderModule 装配并注册订单模块。
func registerOrderModule(ctx *ModuleContext, public, protected *gin.RouterGroup) auth.PermissionChecker {
	orderAPI := order.Wire()
	orderAPI.RegisterRoutes(protected)
	return nil
}
