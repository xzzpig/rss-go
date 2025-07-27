package fetch

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/pkg/cache"
	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

type ContentMode string

const (
	ContentModeReplace ContentMode = "replace"
	ContentModeAppend  ContentMode = "append"
	ContentModePrepend ContentMode = "prepend"
)

type FetchConfig struct {
	CacheTTL  time.Duration
	UserAgent string
	Proxy     *string
	Cookies   map[string]string
	Headers   map[string]string
	Mode      ContentMode
}

var RSSPlugin = &plugin.RSSCommonPlugin{
	TransformersValue: []plugin.RSSFeedTransformerFactory{
		plugin.NewRSSCommonTransformerFactory(new(plugin.RSSCommonTransformerFactoryOptions).
			WithName("fetch").
			WithConfigFunc(func(ctx context.Context) any {
				return &FetchConfig{
					CacheTTL: 0,
					Mode:     ContentModeReplace,
				}
			}).
			WithTransformFunc(transformFetchContent),
		),
	},
}

func transformFetchContent(ctx context.Context, transformer *plugin.RSSCommonTransformer, data plugin.RSSFeedData, generator plugin.RSSFeedGenerator) (rss.Feed, error) {
	config, ok := transformer.Config().(*FetchConfig)
	if !ok {
		return rss.Feed{}, fmt.Errorf("invalid config type, expected *FetchContentConfig")
	}

	feed, err := generator.Generate(ctx, data)
	if err != nil {
		return rss.Feed{}, err
	}

	logger := data.Logger
	cacheManager := cache.GetManager(ctx)

	_, forceRefresh := data.Params["_force"]
	cacheControl := data.GetHeader(ctx, "Cache-Control")
	noCacheHeader := strings.Contains(strings.ToLower(cacheControl), "no-cache")

	useCache := config.CacheTTL > 0 && cacheManager != nil && !forceRefresh && !noCacheHeader

	var wg sync.WaitGroup
	for _, item := range feed.Items {
		if item.Link == nil || item.Link.Href == "" {
			continue
		}
		wg.Add(1)
		go func(item *rss.Item) {
			defer wg.Done()

			description := ""
			if useCache {
				cacheKey := "fetchContent:" + item.Link.Href
				if err := cacheManager.Get(ctx, cacheKey, &description); err == nil {
					logger.Debug().Str("url", item.Link.Href).Msg("Cache hit for content")
				}
			}
			if description == "" {
				logger.Debug().Str("url", item.Link.Href).Msg("Fetching content")

				req := client.NewRequestImpl(ctx).URL(item.Link.Href)
				if config.UserAgent != "" {
					req.Header("User-Agent", config.UserAgent)
				}
				if config.Proxy != nil {
					if *config.Proxy == "" {
						req.Proxy(false)
					} else {
						req.ProxyURL(*config.Proxy)
					}
				}
				for k, v := range config.Cookies {
					req.Cookie(&http.Cookie{Name: k, Value: v})
				}
				for k, v := range config.Headers {
					req.Header(k, v)
				}

				resp, err := req.Do(ctx)
				if err != nil {
					logger.Error().Err(err).Str("url", item.Link.Href).Msg("Failed to fetch content")
					return
				}
				if resp.StatusCode() != http.StatusOK {
					logger.Error().Int("status", resp.StatusCode()).Str("url", item.Link.Href).Msg("Failed to fetch content")
					return
				}
				description = resp.Body()
			}

			switch config.Mode {
			case ContentModeAppend:
				item.Description += description
			case ContentModePrepend:
				item.Description = description + item.Description
			default: // replace
				item.Description = description
			}

			if useCache && description != "" {
				cacheKey := "fetchContent:" + item.Link.Href
				if err := cacheManager.SetWithTTL(ctx, cacheKey, description, config.CacheTTL); err != nil {
					logger.Warn().Err(err).Str("url", item.Link.Href).Msg("Failed to cache content")
				}
			}
		}(item)
	}
	wg.Wait()

	return feed, nil
}
