package cache

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/samber/lo"
	"github.com/xzzpig/rss-go/pkg/cache"
	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

// CacheTransformerConfig 缓存转换器配置
type CacheTransformerConfig struct {
	KeyPrefix string
	TTL       time.Duration
}

var CachePlugin = &plugin.RSSCommonPlugin{
	TransformersValue: []plugin.RSSFeedTransformerFactory{
		plugin.NewRSSCommonTransformerFactory(new(plugin.RSSCommonTransformerFactoryOptions).
			WithName("cache").
			WithConfigFunc(func(ctx context.Context) any {
				return &CacheTransformerConfig{
					KeyPrefix: "rss-cache:",
					TTL:       5 * time.Minute,
				}
			}).
			WithTransformFunc(transformCache)),
	},
}

// transformCache 缓存转换器实现
func transformCache(ctx context.Context, transformer *plugin.RSSCommonTransformer, data plugin.RSSFeedData, generator plugin.RSSFeedGenerator) (rss.Feed, error) {
	config, ok := transformer.Config().(*CacheTransformerConfig)
	if !ok {
		return rss.Feed{}, fmt.Errorf("invalid config type, expected *CacheTransformerConfig")
	}

	logger := data.Logger

	cacheManager := cache.GetManager(ctx)
	if cacheManager == nil {
		logger.Warn().Msg("Cache manager not configured, cache transformer will be skipped")
		return generator.Generate(ctx, data)
	}

	// 检查是否需要忽略缓存
	_, forceRefresh := data.Params["_force"]
	cacheControl := data.GetHeader(ctx, "Cache-Control")
	noCacheHeader := strings.Contains(strings.ToLower(cacheControl), "no-cache")
	skipCache := forceRefresh || noCacheHeader

	cacheKey := generateCacheKey(config.KeyPrefix, data)
	logger.Debug().Str("cacheKey", cacheKey).Msg("Using cache key")

	if skipCache {
		logger.Debug().Msg("Skipping cache, calling next generator directly")
	} else {
		var cachedFeed rss.Feed
		err := cacheManager.Get(ctx, cacheKey, &cachedFeed)
		if err == nil {
			logger.Debug().Msg("Cache hit, using cached feed")
			data.SetHeader(ctx, "X-RSS-Cache", "HIT")
			return cachedFeed, nil
		}
		logger.Debug().Err(err).Msg("Cache miss, calling next generator")
	}

	feed, err := generator.Generate(ctx, data)
	if err != nil {
		return rss.Feed{}, err
	}

	if err := cacheManager.SetWithTTL(ctx, cacheKey, feed, config.TTL); err != nil {
		logger.Warn().Err(err).Msg("Failed to store feed in cache")
	} else {
		logger.Debug().Dur("ttl", config.TTL).Msg("Feed stored in cache")
	}

	return feed, nil
}

func generateCacheKey(prefix string, data plugin.RSSFeedData) string {
	baseKey := prefix + data.FeedPath

	keys := lo.Filter(lo.Keys(data.Params), func(key string, _ int) bool {
		return len(key) > 0 && key[0] != '_'
	})

	if len(keys) > 0 {
		sort.Strings(keys)

		params := make(map[string]string)
		for _, key := range keys {
			params[key] = data.Params[key]
		}

		paramsBytes, _ := json.Marshal(params)
		paramsMD5 := fmt.Sprintf("%x", md5.Sum(paramsBytes))

		baseKey += ":" + paramsMD5
	}

	return baseKey
}
