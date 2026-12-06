package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	applog "github.com/example/dd-frame/pkg/log"
)

// RunServer 启动 Gin HTTP 服务器，直到 ctx 被取消后优雅关闭。
//
// ctx 通常由 App.SignalContext() 提供（SIGINT/SIGTERM 取消）。
func RunServer(ctx context.Context, port int, router *gin.Engine) error {
	httpAddr := fmt.Sprintf(":%d", port)

	srv := &http.Server{
		Addr:    httpAddr,
		Handler: router,
	}

	// 监听服务启动
	errCh := make(chan error, 1)
	go func() {
		applog.Info("HTTP server starting", "addr", httpAddr, "process", "http")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server error: %w", err)
	case <-ctx.Done():
		applog.Info("shutting down http server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server forced to shutdown: %w", err)
		}
		applog.Info("http server exited")
		return nil
	}
}
