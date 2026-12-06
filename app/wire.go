package app

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/example/dd-frame/middleware"
	"github.com/example/dd-frame/pkg/auth"
	"github.com/example/dd-frame/pkg/storage"

	applog "github.com/example/dd-frame/pkg/log"
)

// GlobalStore 全局存储实例（启动时初始化）
var GlobalStore storage.Store

// Wire 全局 Composition Root
//
// 根据传入的 ProcessProfile 装配：
//   - 授权模式（none / jwt / jwt+rbac）
//   - 启用的业务模块及其路由
//
// 这是唯一知道所有模块的地方。每个进程入口声明自己的 profile，
// 未启用的模块不会注册任何路由，也不需要其基础设施。
func Wire(cfg *Config, profile ProcessProfile) *gin.Engine {
	r := gin.New()

	// 全局中间件（与授权无关，所有进程一致）
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// 分布式追踪中间件（在 RequestID 前，traceID 优先）
	if cfg.Tracing.Enabled {
		r.Use(otelgin.Middleware(cfg.Tracing.ServiceName))
	}

	r.Use(middleware.RequestID())

	// 请求限流中间件
	r.Use(middleware.RateLimiter(
		cfg.RateLimit.Enabled,
		cfg.RateLimit.Backend,
		cfg.RateLimit.Rate,
		cfg.RateLimit.Burst,
		GlobalRedis,
		cfg.RateLimit.KeyPrefix,
	))

	// Prometheus 指标中间件
	if cfg.Metrics.Enabled {
		r.Use(middleware.Metrics())
	}

	r.Use(middleware.Logger())

	// 基础设施路由（无需认证）
	RegisterHealthRoutes(r)
	RegisterMetricsRoute(r, &cfg.Metrics)

	// 初始化存储
	initStore(&cfg.Storage)

	// 按授权模式构造 JWT 管理器（none 模式不构造）
	var jwtMgr *auth.JWTManager
	if profile.AuthMode != AuthNone {
		jwtMgr = auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn)
	}

	// 公开路由组（无认证）
	public := r.Group("/api/v1")

	// 受保护路由组（按模式挂载认证中间件）
	protected := r.Group("/api/v1")
	switch profile.AuthMode {
	case AuthJWT, AuthJWTAndRBAC:
		protected.Use(middleware.RequireAuth(jwtMgr))
	case AuthNone:
		// 不挂载认证；protected 组与 public 行为一致
	}

	// 文件上传路由示例（受保护组，按 profile 决定是否启用认证）
	if GlobalStore != nil {
		protected.POST("/upload", middleware.FileUpload(GlobalStore, 10<<20, nil), func(c *gin.Context) {
			result := middleware.GetUploadResult(c)
			c.JSON(200, gin.H{
				"code": 0,
				"data": result,
			})
		})
	}

	// 装配模块上下文
	mctx := &ModuleContext{
		DB:          GlobalDB,
		JWTMgr:      jwtMgr,
		SeedEnabled: cfg.RBAC.SeedEnabled,
	}

	// 按 profile 顺序注册模块；收集 auth 模块回吐的 checker 供后续模块使用。
	// 按依赖顺序：auth 优先（提供 checker），其余模块随后。
	ordered := orderModules(profile.Modules)
	for _, name := range ordered {
		registrar, ok := registeredModules[name]
		if !ok {
			continue // validateProfile 已校验，这里仅做防御
		}
		checker := registrar(mctx, public, protected)
		if checker != nil {
			mctx.Checker = checker
		}
	}

	// Swagger UI（非 release 模式且 profile 开启）
	if profile.EnableSwagger && cfg.Server.Mode != "release" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	return r
}

// initStore 根据配置初始化存储后端
func initStore(cfg *StorageConfig) {
	if cfg.Driver == "" {
		return
	}

	switch cfg.Driver {
	case "local":
		store, err := storage.NewLocalStore(cfg.Local.BaseDir, cfg.Local.BaseURL)
		if err != nil {
			applog.Error("init local storage failed", "err", err)
			return
		}
		GlobalStore = store
		applog.Info("storage: local", "base_dir", cfg.Local.BaseDir)

	case "oss":
		store, err := storage.NewOSSStore(storage.OSSConfig{
			Endpoint:        cfg.OSS.Endpoint,
			AccessKeyID:     cfg.OSS.AccessKeyID,
			AccessKeySecret: cfg.OSS.AccessKeySecret,
			Bucket:          cfg.OSS.Bucket,
			Prefix:          cfg.OSS.Prefix,
			CDNURL:          cfg.OSS.CDNURL,
		})
		if err != nil {
			applog.Error("init oss storage failed", "err", err)
			return
		}
		GlobalStore = store
		applog.Info("storage: oss", "bucket", cfg.OSS.Bucket)

	default:
		applog.Warn("unknown storage driver", "driver", cfg.Driver)
	}
}

// orderModules 保证 auth 模块排在首位——它提供 RBAC 需要的 PermissionChecker。
func orderModules(modules []string) []string {
	result := make([]string, 0, len(modules))
	if contains(modules, "auth") {
		result = append(result, "auth")
	}
	for _, m := range modules {
		if m == "auth" {
			continue
		}
		result = append(result, m)
	}
	return result
}

func contains(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
