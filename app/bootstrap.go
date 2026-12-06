package app

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	appcron "github.com/example/dd-frame/pkg/cron"
	applog "github.com/example/dd-frame/pkg/log"
)

// App 封装一个进程运行所需的全部资源与生命周期。
//
// 所有进程入口（server / admin / job）共享此结构：
//   - 按 profile 初始化基础设施（DB / Redis）
//   - 逆序优雅关闭
//   - 统一信号监听
type App struct {
	Cfg     *Config
	Profile ProcessProfile

	closers []func() // 按注册顺序保存，关闭时逆序执行
}

// Bootstrap 加载配置并按 profile 初始化基础设施。
//
// 注意：日志在此初始化，且必须在任何Applog调用之前。
func Bootstrap(configPath, processName string) (*App, error) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	// 日志最先初始化
	InitLogger(&cfg.Log)
	InitMetrics(&cfg.Metrics)
	shutdownTracing := InitTracing(&cfg.Tracing)

	profile, err := ResolveProfile(cfg, processName)
	if err != nil {
		return nil, err
	}

	app := &App{Cfg: cfg, Profile: profile}

	// tracing 先注册，逆序关闭时最后释放，保证其他组件关闭时仍可追踪
	app.closers = append(app.closers, func() {
		if err := shutdownTracing(context.Background()); err != nil {
			applog.Error("tracing shutdown error", "err", err)
		}
	})

	// 按 profile 需要初始化基础设施
	if profile.NeedDB {
		if _, err := InitDatabase(&cfg.Database); err != nil {
			app.Close()
			return nil, err
		}
		app.closers = append(app.closers, closeDatabase)
	}

	if profile.NeedRedis {
		if _, err := InitRedis(&cfg.Redis); err != nil {
			app.Close()
			return nil, err
		}
		app.closers = append(app.closers, closeRedis)
	}

	applog.Info("bootstrap done", "process", processName)
	return app, nil
}

// SignalContext 返回一个在收到 SIGINT/SIGTERM 时取消的 context。
func (a *App) SignalContext() context.Context {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	// 在关闭链中注册 stop，确保资源释放
	a.closers = append(a.closers, stop)
	return ctx
}

// Close 逆序释放所有资源（后初始化先关闭）。
func (a *App) Close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}
	applog.Sync()
}

// HTTPPort 返回进程实际监听端口：profile 优先，否则用全局配置。
func (a *App) HTTPPort() int {
	if a.Profile.HTTPPort > 0 {
		return a.Profile.HTTPPort
	}
	return a.Cfg.Server.HTTPPort
}

// RunHTTPProcess 运行一个完整的 HTTP 进程入口（server / admin 共用）。
//
// 流程：引导 → 装配路由 → 启动服务 → 等待信号 → 优雅关闭。
func RunHTTPProcess(configPath, processName string) error {
	a, err := Bootstrap(configPath, processName)
	if err != nil {
		return err
	}
	defer a.Close()

	ctx := a.SignalContext()
	router := Wire(a.Cfg, a.Profile)
	scheduler := initCron(&a.Cfg.Cron)
	if scheduler != nil {
		defer scheduler.Stop()
	}
	return RunServer(ctx, a.HTTPPort(), router)
}

// initCron 初始化定时任务调度器；未启用时返回 nil。
// 示例任务在此集中注册，业务任务应按模块归属拆分。
func initCron(cfg *CronConfig) *appcron.Scheduler {
	if !cfg.Enabled {
		return nil
	}

	s := appcron.NewScheduler(appcron.Config{
		Enabled:   cfg.Enabled,
		Locker:    cfg.Locker,
		KeyPrefix: cfg.KeyPrefix,
	}, GlobalRedis)

	if err := s.AddJob("example:cleanup", "0 */5 * * * *", 2*time.Minute, func(ctx context.Context) {
		applog.Info("example cleanup job running")
	}); err != nil {
		applog.Error("cron: failed to register job", "job", "example:cleanup", "err", err)
	}

	s.Start()
	return s
}

func closeDatabase() {
	if GlobalDB != nil {
		if sqlDB, err := GlobalDB.DB(); err == nil {
			_ = sqlDB.Close()
			applog.Info("database closed")
		}
	}
}

func closeRedis() {
	if GlobalRedis != nil {
		_ = GlobalRedis.Close()
		applog.Info("redis closed")
	}
}

// MustGetenv 读取环境变量，缺失时返回默认值。
func MustGetenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ConfigPath 解析配置文件路径，优先级：--config 命令行参数 > DD_CONFIG 环境变量 > 默认值。
//
// 所有进程入口统一使用此函数，保持配置方式一致。
func ConfigPath() string {
	def := MustGetenv("DD_CONFIG", "config/config.yaml")
	configPath := flag.String("config", def, "配置文件路径")
	flag.Parse()
	return *configPath
}
