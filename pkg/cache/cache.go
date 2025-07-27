package cache

import (
	"context"
	"reflect"

	"github.com/xzzpig/rss-go/internal/cache"
	"github.com/xzzpig/rss-go/internal/contexts"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

func GetManager(ctx context.Context) *cache.CacheManager {
	cache, ok := contexts.GetCache(ctx)
	if !ok {
		return nil
	}
	return cache
}

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/xzzpig/rss-go/pkg/cache/cache": {
			"GetManager": reflect.ValueOf(GetManager),
		},
	})
}
