package plugin

import (
	"context"

	"github.com/xzzpig/rss-go/internal/feeds"
)

type RSSFeedTransformerFactory interface {
	Name() string
	Config() func(context.Context) any
	Load(ctx context.Context, config any) (RSSFeedTransformer, error)
}

type RSSFeedTransformerFactoryMetadata struct {
	NameValue  string
	ConfigFunc func(context.Context) any
}

type RSSFeedTransformer interface {
	Transform(ctx context.Context, data RSSFeedData, generator RSSFeedGenerator) (feeds.Feed, error)
}

func (f *RSSFeedTransformerFactoryMetadata) Name() string {
	return f.NameValue
}
func (f *RSSFeedTransformerFactoryMetadata) Config() func(context.Context) any {
	return f.ConfigFunc
}

// RSSFeedTransformerWrapper 用洋葱模型将多个转换器包裹在 RSSFeedGenerator 执行前后
func RSSFeedTransformerWrapper(transformers []RSSFeedTransformer, generator RSSFeedGenerator) RSSFeedGenerator {
	if len(transformers) == 0 {
		return generator
	}

	return &rssFeedTransformerWrapper{
		transformers: transformers,
		generator:    generator,
	}
}

type rssFeedTransformerWrapper struct {
	transformers []RSSFeedTransformer
	generator    RSSFeedGenerator
}

func (w *rssFeedTransformerWrapper) Generate(ctx context.Context, data RSSFeedData) (feeds.Feed, error) {
	return w.buildChain(ctx, data, 0)
}

// buildChain 递归构建生成器链，确保按照1-2-3的顺序执行转换器
func (w *rssFeedTransformerWrapper) buildChain(ctx context.Context, data RSSFeedData, index int) (feeds.Feed, error) {
	// 当处理完所有转换器时，执行原始生成器
	if index >= len(w.transformers) {
		return w.generator.Generate(ctx, data)
	}

	transformer := w.transformers[index]

	// 创建下一个链的生成器，当Transform调用这个生成器时，会继续处理下一个转换器
	nextGenerator := RSSFeedGeneratorFunc(func(nextCtx context.Context, nextData RSSFeedData) (feeds.Feed, error) {
		return w.buildChain(nextCtx, nextData, index+1)
	})

	// 应用当前转换器，它会在需要时调用下一个转换器
	return transformer.Transform(ctx, data, nextGenerator)
}

type RSSFeedGeneratorFunc func(ctx context.Context, data RSSFeedData) (feeds.Feed, error)

func (f RSSFeedGeneratorFunc) Generate(ctx context.Context, data RSSFeedData) (feeds.Feed, error) {
	return f(ctx, data)
}
