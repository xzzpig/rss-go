package plugin

import (
	"context"

	"github.com/xzzpig/rss-go/internal/feeds"
	"github.com/xzzpig/rss-go/internal/plugin"
)

var (
	_ RSSPluginBody             = (*RSSCommonPlugin)(nil)
	_ RSSFeedFactory            = (*rssCommonFeedFactory)(nil)
	_ RSSFeedTransformerFactory = (*rssCommonTransformerFactory)(nil)
)

type RSSCommonPlugin struct {
	FeedsValue        []RSSFeedFactory
	TransformersValue []RSSFeedTransformerFactory
}

func (p *RSSCommonPlugin) Feeds() []RSSFeedFactory {
	return p.FeedsValue
}
func (p *RSSCommonPlugin) Transformers() []RSSFeedTransformerFactory {
	return p.TransformersValue
}

type rssConfigValidFunc func(ctx context.Context, config any) error

type rssCommonFeedFactoryFunc func(ctx context.Context, params any) (*RSSCommonFeedGenerator, error)
type rssCommonFeedGenerateFunc func(ctx context.Context, generator *RSSCommonFeedGenerator, data RSSFeedData) (feeds.Feed, error)

type rssCommonFeedFactory struct {
	*RSSFeedFactoryMetadata
	LoadFunc rssCommonFeedFactoryFunc
}

type RSSCommonFeedGenerator struct {
	factory      *rssCommonFeedFactory
	config       any
	GenerateFunc rssCommonFeedGenerateFunc
}

func (f *rssCommonFeedFactory) Load(ctx context.Context, config any) (RSSFeedGenerator, error) {
	generator, err := f.LoadFunc(ctx, config)
	if err != nil {
		return nil, err
	}
	if generator == nil {
		return nil, nil
	}
	generator.config = config
	generator.factory = f
	return generator, nil
}

func (r *RSSCommonFeedGenerator) Config() any {
	return r.config
}

func (r *RSSCommonFeedGenerator) Generate(ctx context.Context, data plugin.RSSFeedData) (feeds.Feed, error) {
	return r.GenerateFunc(ctx, r, data)
}

func (r *RSSCommonFeedGenerator) Factory() *rssCommonFeedFactory {
	return r.factory
}

type RSSCommonFeedFactoryOptions struct {
	Meta         RSSFeedFactoryMetadata
	GenerateFunc rssCommonFeedGenerateFunc
	ValidFunc    rssConfigValidFunc
}

func (f *RSSCommonFeedFactoryOptions) WithName(name string) *RSSCommonFeedFactoryOptions {
	f.Meta.NameValue = name
	return f
}
func (f *RSSCommonFeedFactoryOptions) WithPath(path string) *RSSCommonFeedFactoryOptions {
	f.Meta.PathValue = path
	return f
}
func (f *RSSCommonFeedFactoryOptions) WithConfigFunc(configFunc func(context.Context) any) *RSSCommonFeedFactoryOptions {
	f.Meta.ConfigFunc = configFunc
	return f
}
func (f *RSSCommonFeedFactoryOptions) WithGenerateFunc(generateFunc rssCommonFeedGenerateFunc) *RSSCommonFeedFactoryOptions {
	f.GenerateFunc = generateFunc
	return f
}
func (f *RSSCommonFeedFactoryOptions) WithConfigValid(validFunc rssConfigValidFunc) *RSSCommonFeedFactoryOptions {
	f.ValidFunc = validFunc
	return f
}

func NewRSSCommonFeedFactory(options *RSSCommonFeedFactoryOptions) plugin.RSSFeedFactory {
	return &rssCommonFeedFactory{
		RSSFeedFactoryMetadata: &options.Meta,
		LoadFunc: func(ctx context.Context, params any) (*RSSCommonFeedGenerator, error) {
			if options.ValidFunc != nil {
				if err := options.ValidFunc(ctx, params); err != nil {
					return nil, err
				}
			}
			return &RSSCommonFeedGenerator{
				GenerateFunc: options.GenerateFunc,
			}, nil
		},
	}
}

type rssCommonTransformerFactoryFunc func(ctx context.Context, config any) (*RSSCommonTransformer, error)
type rssCommonTransformerFunc func(ctx context.Context, transformer *RSSCommonTransformer, data RSSFeedData, generator RSSFeedGenerator) (feeds.Feed, error)

type rssCommonTransformerFactory struct {
	*RSSFeedTransformerFactoryMetadata
	LoadFunc rssCommonTransformerFactoryFunc
}

type RSSCommonTransformer struct {
	factory       *rssCommonTransformerFactory
	config        any
	TransformFunc rssCommonTransformerFunc
}

func (f *rssCommonTransformerFactory) Load(ctx context.Context, config any) (RSSFeedTransformer, error) {
	transformer, err := f.LoadFunc(ctx, config)
	if err != nil {
		return nil, err
	}
	if transformer == nil {
		return nil, nil
	}
	transformer.config = config
	transformer.factory = f
	return transformer, nil
}

func (t *RSSCommonTransformer) Config() any {
	return t.config
}

func (t *RSSCommonTransformer) Transform(ctx context.Context, data RSSFeedData, generator RSSFeedGenerator) (feeds.Feed, error) {
	return t.TransformFunc(ctx, t, data, generator)
}

func (t *RSSCommonTransformer) Factory() *rssCommonTransformerFactory {
	return t.factory
}

type RSSCommonTransformerFactoryOptions struct {
	Meta          RSSFeedTransformerFactoryMetadata
	TransformFunc rssCommonTransformerFunc
	ValidFunc     rssConfigValidFunc
}

func (f *RSSCommonTransformerFactoryOptions) WithName(name string) *RSSCommonTransformerFactoryOptions {
	f.Meta.NameValue = name
	return f
}
func (f *RSSCommonTransformerFactoryOptions) WithConfigFunc(configFunc func(context.Context) any) *RSSCommonTransformerFactoryOptions {
	f.Meta.ConfigFunc = configFunc
	return f
}
func (f *RSSCommonTransformerFactoryOptions) WithTransformFunc(transformFunc rssCommonTransformerFunc) *RSSCommonTransformerFactoryOptions {
	f.TransformFunc = transformFunc
	return f
}
func (f *RSSCommonTransformerFactoryOptions) WithConfigValid(validFunc rssConfigValidFunc) *RSSCommonTransformerFactoryOptions {
	f.ValidFunc = validFunc
	return f
}

func NewRSSCommonTransformerFactory(options *RSSCommonTransformerFactoryOptions) RSSFeedTransformerFactory {
	return &rssCommonTransformerFactory{
		RSSFeedTransformerFactoryMetadata: &options.Meta,
		LoadFunc: func(ctx context.Context, config any) (*RSSCommonTransformer, error) {
			if options.ValidFunc != nil {
				if err := options.ValidFunc(ctx, config); err != nil {
					return nil, err
				}
			}
			return &RSSCommonTransformer{
				TransformFunc: options.TransformFunc,
			}, nil
		},
	}
}
