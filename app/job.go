package app

import (
	"context"
	"fmt"
	"strings"

	xxl "github.com/xxl-job/xxl-job-executor-go"

	applog "github.com/example/dd-frame/pkg/log"
)

// TaskFunc 与 xxl-job 的任务函数签名一致。
// 任务通过 context 获取取消信号，通过 param 拿到调度参数，返回的字符串作为执行日志。
type TaskFunc = xxl.TaskFunc

// JobRegistry 任务注册表
//
// 新增定时任务：定义 func(ctx, *xxl.RunReq) string，调用 Register 注册，
// 或者在各模块中提供 RegisterJobs(r *JobRegistry)，由 cmd/job 统一收集。
type JobRegistry struct {
	tasks map[string]TaskFunc
}

func NewJobRegistry() *JobRegistry {
	return &JobRegistry{tasks: make(map[string]TaskFunc)}
}

// Register 注册一个任务处理器（同名覆盖）
func (r *JobRegistry) Register(name string, fn TaskFunc) {
	r.tasks[name] = fn
}

// Names 返回已注册任务名（排序后便于日志输出）
func (r *JobRegistry) Names() []string {
	names := make([]string, 0, len(r.tasks))
	for name := range r.tasks {
		names = append(names, name)
	}
	return names
}

// NewExecutor 按配置构造 xxl-job 执行器，并注册所有任务。
func NewExecutor(cfg *XXLJobConfig, registry *JobRegistry) xxl.Executor {
	opts := []xxl.Option{
		xxl.ServerAddr(cfg.ServerAddr),
		xxl.AccessToken(cfg.AccessToken),
		xxl.RegistryKey(orDefault(cfg.RegistryKey, "dd-frame-executor")),
		xxl.SetLogger(&zapJobLogger{}),
	}
	if cfg.ExecutorIP != "" {
		opts = append(opts, xxl.ExecutorIp(cfg.ExecutorIP))
	}
	if cfg.ExecutorPort != "" {
		opts = append(opts, xxl.ExecutorPort(cfg.ExecutorPort))
	}

	exec := xxl.NewExecutor(opts...)
	exec.Init()

	for name, fn := range registry.tasks {
		task := fn
		exec.RegTask(name, task)
	}

	applog.Info("xxl-job executor configured",
		"server_addr", cfg.ServerAddr,
		"registry_key", orDefault(cfg.RegistryKey, "dd-frame-executor"),
		"tasks", strings.Join(registry.Names(), ","),
	)
	return exec
}

// RunJobProcess 运行 xxl-job 进程入口。
//
// xxl-job-executor-go 的 Run() 内部监听 SIGINT/SIGTERM 并在返回前注销注册，
// 因此这里在 Run() 返回后再释放基础设施（逆序）。
func RunJobProcess(configPath string, register func(*JobRegistry)) error {
	app, err := Bootstrap(configPath, "job")
	if err != nil {
		return err
	}
	defer app.Close()

	registry := NewJobRegistry()
	register(registry)

	if !app.Cfg.XXLJob.Enabled {
		return fmt.Errorf("xxljob.enabled is false; enable it in config to run the job process")
	}

	exec := NewExecutor(&app.Cfg.XXLJob, registry)
	applog.Info("xxl-job executor running")
	if err := exec.Run(); err != nil {
		return fmt.Errorf("xxl-job executor error: %w", err)
	}
	applog.Info("xxl-job executor stopped")
	return nil
}

// zapJobLogger 把 xxl-job 内部日志接入项目 zap logger
type zapJobLogger struct{}

func (l *zapJobLogger) Info(format string, a ...interface{}) {
	applog.Info(fmt.Sprintf(format, a...))
}

func (l *zapJobLogger) Error(format string, a ...interface{}) {
	applog.Error(fmt.Sprintf(format, a...))
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// TaskContextValue 预留：把进程依赖（如 DB）放进任务 context 的键
type contextKey string

const depsKey contextKey = "job-deps"

// WithTaskDeps 向任务 context 注入依赖
func WithTaskDeps(ctx context.Context, deps interface{}) context.Context {
	return context.WithValue(ctx, depsKey, deps)
}

// TaskDepsFrom 从任务 context 取回依赖
func TaskDepsFrom(ctx context.Context) interface{} {
	return ctx.Value(depsKey)
}
