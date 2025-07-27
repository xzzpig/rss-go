package contexts

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/xzzpig/rss-go/internal/cache"
	"github.com/xzzpig/rss-go/internal/config"
)

// contextKey 是一个不导出的类型，用于在context中存储值，防止外部直接访问
type contextKey int

const (
	appKey contextKey = iota
	cacheKey
	ginContextKey
	loggerKey
)

func WithApp(ctx context.Context, app interface{ GetConfig() *config.Config }) context.Context {
	return context.WithValue(ctx, appKey, app)
}

func GetApp(ctx context.Context) (interface{ GetConfig() *config.Config }, bool) {
	app, ok := ctx.Value(appKey).(interface{ GetConfig() *config.Config })
	return app, ok
}

func GetConfig(ctx context.Context) *config.Config {
	if app, ok := GetApp(ctx); ok {
		return app.GetConfig()
	}
	return nil
}

func WithCache(ctx context.Context, cache *cache.CacheManager) context.Context {
	return context.WithValue(ctx, cacheKey, cache)
}

func GetCache(ctx context.Context) (*cache.CacheManager, bool) {
	cache, ok := ctx.Value(cacheKey).(*cache.CacheManager)
	return cache, ok
}

func WithGinContext(ctx context.Context, ginCtx *gin.Context) context.Context {
	return context.WithValue(ctx, ginContextKey, ginCtx)
}

func GetGinContext(ctx context.Context) (*gin.Context, bool) {
	ginCtx, ok := ctx.Value(ginContextKey).(*gin.Context)
	return ginCtx, ok
}

func WithLogger(ctx context.Context, logger *zerolog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

func GetLogger(ctx context.Context) *zerolog.Logger {
	logger, _ := ctx.Value(loggerKey).(*zerolog.Logger)
	if logger == nil {
		nullLogger := zerolog.Nop()
		logger = &nullLogger
	}
	return logger
}
