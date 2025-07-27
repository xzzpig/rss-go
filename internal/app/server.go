package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/internal/contexts"
)

func (app *App) createGinEngine() *gin.Engine {
	cfg := app.GetConfig()
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	r.Use(func(c *gin.Context) {
		ctx := contexts.WithApp(c.Request.Context(), app)
		ctx = contexts.WithCache(ctx, app.CacheManager)
		ctx = client.WithWAFSessionMap(ctx, app.WAFSessionMap)
		ctx = contexts.WithGinContext(ctx, c)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	})

	app.registerRSSRoutes(r.Group("/rss"))

	return r
}

func (app *App) serve() chan error {
	r := app.createGinEngine()

	errChain := make(chan error, 1)

	logger := app.GetLogger("http")

	addr := fmt.Sprintf(":%d", app.GetConfig().Server.Port)
	app.httpServer = &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		logger.Info().Str("addr", addr).Msg("Starting HTTP server")

		if err := app.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChain <- err
		}
	}()

	logger.Info().Msg("Server initialization completed")

	return errChain
}

func (app *App) stopServer() error {
	if app.httpServer == nil {
		return nil
	}

	logger := app.GetLogger("http")
	logger.Info().Msg("Shutting down HTTP server gracefully")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return app.httpServer.Shutdown(ctx)
}

func (app *App) Serve() {
	if app.httpServer != nil {
		logger := app.GetLogger("http")
		logger.Warn().Msg("HTTP server is already running")
		return
	}

	errChan := app.serve()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 设置信号处理，等待重载信号
	reload := make(chan os.Signal, 1)
	signal.Notify(reload, syscall.SIGHUP)

	logger := app.GetLogger("http")

	for {
		select {
		case sig := <-quit: // 收到中断信号后记录日志并关闭应用
			logger.Info().Str("signal", sig.String()).Msg("Received shutdown signal")
			// 关闭HTTP服务器
			if err := app.stopServer(); err != nil {
				logger.Error().Err(err).Msg("Error during HTTP server shutdown")
			} else {
				logger.Info().Msg("HTTP server shutdown gracefully")
			}
			if err := app.Close(); err != nil {
				logger.Error().Err(err).Msg("Error during application shutdown")
			} else {
				logger.Info().Msg("Application shutdown gracefully")
			}
			return
		case sig := <-reload: // 收到重载信号后调用Reload方法重新加载应用
			logger.Info().Str("signal", sig.String()).Msg("Received reload signal")
			if err := app.Reload(); err != nil {
				logger.Error().Err(err).Msg("Error during application reload")
			} else {
				logger.Info().Msg("Application reloaded successfully")
			}
		case err := <-errChan: // 收到错误信号后记录日志并关闭应用
			logger.Panic().Err(err).Msg("Error in HTTP server")
		}
	}
}
