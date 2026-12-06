package main

import (
	"context"
	"fmt"
	"os"

	xxl "github.com/xxl-job/xxl-job-executor-go"

	"github.com/example/dd-frame/app"
)

// job 进程：xxl-job 执行器，承载定时任务。
//
// 不注册任何 HTTP 业务路由（profile.job.auth = none），
// 仅通过 xxl-job 调度中心触发任务。
func main() {
	configPath := app.ConfigPath()
	if err := app.RunJobProcess(configPath, registerJobs); err != nil {
		fmt.Fprintf(os.Stderr, "job exited with error: %v\n", err)
		os.Exit(1)
	}
}

// registerJobs 集中注册本进程的所有定时任务。
//
// 新增任务：编写一个 func(ctx context.Context, param *xxl.RunReq) string，
// 然后 registry.Register("任务名", fn) 即可。
func registerJobs(r *app.JobRegistry) {
	r.Register("demoTask", demoTask)
	r.Register("healthCheck", healthCheck)
}

// demoTask 示例任务：回显调度参数
func demoTask(ctx context.Context, param *xxl.RunReq) string {
	select {
	case <-ctx.Done():
		return "task cancelled"
	default:
	}
	return fmt.Sprintf("demo task executed, jobId=%d, params=%s", param.JobID, param.ExecutorParams)
}

// healthCheck 示例任务：简单的健康检查占位
func healthCheck(ctx context.Context, param *xxl.RunReq) string {
	return "ok"
}
