package distinct

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/xzzpig/rss-go/internal/feeds"
	"github.com/xzzpig/rss-go/pkg/cache"
	"github.com/xzzpig/rss-go/pkg/plugin"
)

// DistinctTransformerConfig 去重转换器配置
type DistinctTransformerConfig struct {
	KeyPrefix string
	TTL       time.Duration
}

// FeedIdentifier 存储在缓存中的Feed标识符
type FeedIdentifier struct {
	FeedPath   string
	ParamsHash string
}

var DistinctPlugin = &plugin.RSSCommonPlugin{
	TransformersValue: []plugin.RSSFeedTransformerFactory{
		plugin.NewRSSCommonTransformerFactory(new(plugin.RSSCommonTransformerFactoryOptions).
			WithName("distinct").
			WithConfigFunc(func(ctx context.Context) any {
				return &DistinctTransformerConfig{
					KeyPrefix: "rss-distinct:",
					TTL:       1 * time.Hour,
				}
			}).
			WithTransformFunc(transformDistinct)),
	},
}

// transformDistinct 实现去重转换器逻辑
func transformDistinct(ctx context.Context, transformer *plugin.RSSCommonTransformer, data plugin.RSSFeedData, generator plugin.RSSFeedGenerator) (feeds.Feed, error) {
	config, ok := transformer.Config().(*DistinctTransformerConfig)
	if !ok {
		return feeds.Feed{}, fmt.Errorf("invalid config type, expected *DistinctTransformerConfig")
	}

	logger := data.Logger
	cacheManager := cache.GetManager(ctx)
	if cacheManager == nil {
		logger.Warn().Msg("Cache manager not configured, distinct transformer will be skipped")
		return generator.Generate(ctx, data)
	}

	feed, err := generator.Generate(ctx, data)
	if err != nil {
		return feeds.Feed{}, err
	}

	if len(feed.Items) == 0 {
		return feed, nil
	}

	currentFeed := generateFeedIdentifier(data)

	var filteredItems []*feeds.Item
	for _, item := range feed.Items {
		if item.Id == "" {
			filteredItems = append(filteredItems, item)
			continue
		}

		itemCacheKey := fmt.Sprintf("%sitem:%s", config.KeyPrefix, item.Id)
		var storedFeed FeedIdentifier
		err := cacheManager.Get(ctx, itemCacheKey, &storedFeed)

		if err != nil {
			logger.Debug().Str("id", item.Id).Msg("Item first appearance, adding to results")
			if err := cacheManager.SetWithTTL(ctx, itemCacheKey, currentFeed, config.TTL); err != nil {
				logger.Warn().Err(err).Str("id", item.Id).Msg("Failed to store item in cache")
			}
			filteredItems = append(filteredItems, item)
		} else {
			if storedFeed.FeedPath == currentFeed.FeedPath && storedFeed.ParamsHash == currentFeed.ParamsHash {
				logger.Debug().Str("id", item.Id).Msg("Item from same feed, keeping and extending expiration")
				if err := cacheManager.SetWithTTL(ctx, itemCacheKey, currentFeed, config.TTL); err != nil {
					logger.Warn().Err(err).Str("id", item.Id).Msg("Failed to update item cache")
				}
				filteredItems = append(filteredItems, item)
			} else {
				logger.Debug().
					Str("id", item.Id).
					Str("storedFeedPath", storedFeed.FeedPath).
					Str("storedParamsHash", storedFeed.ParamsHash).
					Str("currentFeedPath", currentFeed.FeedPath).
					Str("currentParamsHash", currentFeed.ParamsHash).
					Msg("Item already appeared in another feed, filtering")
			}
		}
	}

	logger.Info().Int("before", len(feed.Items)).Int("after", len(filteredItems)).Msg("Items count after deduplication")
	feed.Items = filteredItems

	return feed, nil
}

func generateFeedIdentifier(data plugin.RSSFeedData) FeedIdentifier {
	identifier := FeedIdentifier{
		FeedPath: data.FeedPath,
	}

	if len(data.Params) > 0 {
		var keys []string
		for key := range data.Params {
			if len(key) > 0 && key[0] != '_' {
				keys = append(keys, key)
			}
		}

		sort.Strings(keys)

		params := make(map[string]string)
		for _, key := range keys {
			params[key] = data.Params[key]
		}

		paramsBytes, _ := json.Marshal(params)
		identifier.ParamsHash = fmt.Sprintf("%x", md5.Sum(paramsBytes))
	}

	return identifier
}
