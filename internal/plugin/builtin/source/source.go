package source

import (
	"context"
	"fmt"

	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

var RSSPlugin = &plugin.RSSCommonPlugin{
	FeedsValue: []plugin.RSSFeedFactory{
		plugin.NewRSSCommonFeedFactory(new(plugin.RSSCommonFeedFactoryOptions).
			WithName("rss").
			WithConfigFunc(func(ctx context.Context) any {
				return &RssConfig{}
			}).
			WithConfigValid(func(ctx context.Context, config any) error {
				rssConfig, ok := config.(*RssConfig)
				if !ok {
					return fmt.Errorf("invalid config type, expected *RssConfig")
				}
				if rssConfig.Url == "" {
					return fmt.Errorf("url is required")
				}
				return nil
			}).
			WithGenerateFunc(func(ctx context.Context, generator *plugin.RSSCommonFeedGenerator, data plugin.RSSFeedData) (rss.Feed, error) {
				rssConfig, ok := generator.Config().(*RssConfig)
				if !ok {
					return rss.Feed{}, fmt.Errorf("invalid config type, expected *RssConfig")
				}
				return generateRssFeed(ctx, rssConfig, data)
			}),
		),
	},
}
