package plugin

import (
	"context"

	"github.com/rs/zerolog"
	"github.com/xzzpig/rss-go/internal/contexts"
	"github.com/xzzpig/rss-go/internal/feeds"
)

type RSSFeedFactory interface {
	Name() string
	Path() string
	Config() func(context.Context) any
	Load(ctx context.Context, config any) (RSSFeedGenerator, error)
}

type RSSFeedFactoryMetadata struct {
	NameValue  string
	PathValue  string
	ConfigFunc func(context.Context) any
}

type RSSFeedGenerator interface {
	Generate(ctx context.Context, data RSSFeedData) (feeds.Feed, error)
}

type RSSFeedData struct {
	Logger   *zerolog.Logger
	Params   map[string]string
	MaxCount int // 最大条目数, 默认30
	Format   string
	FeedPath string
}

// GetHeader 从上下文获取HTTP头信息，如果Context不包含gin.Context则返回空字符串
func (d *RSSFeedData) GetHeader(ctx context.Context, key string) string {
	if ctx == nil {
		return ""
	}

	if ginCtx, exists := contexts.GetGinContext(ctx); exists && ginCtx != nil {
		return ginCtx.GetHeader(key)
	}

	return ""
}

// SetHeader 设置HTTP响应头信息，如果Context不包含gin.Context则不执行任何操作
func (d *RSSFeedData) SetHeader(ctx context.Context, key, value string) {
	if ctx == nil {
		return
	}

	if ginCtx, exists := contexts.GetGinContext(ctx); exists && ginCtx != nil {
		ginCtx.Header(key, value)
	}
}

func (f *RSSFeedFactoryMetadata) Name() string {
	return f.NameValue
}

func (f *RSSFeedFactoryMetadata) Path() string {
	return f.PathValue
}

func (f *RSSFeedFactoryMetadata) Config() func(context.Context) any {
	if f.ConfigFunc == nil {
		return nullConfigFunc
	}
	return f.ConfigFunc
}

func nullConfigFunc(ctx context.Context) any {
	return nil
}
