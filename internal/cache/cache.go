package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/eko/gocache/v2/cache"
	"github.com/eko/gocache/v2/marshaler"
	"github.com/eko/gocache/v2/store"
	"github.com/go-redis/redis/v8"
	gocache "github.com/patrickmn/go-cache"
)

// CacheType 定义缓存类型
type CacheType string

const (
	// MemoryCache 内存缓存
	MemoryCache CacheType = "memory"
	// RedisCache Redis缓存
	RedisCache CacheType = "redis"
)

// CacheManager 管理缓存实例
type CacheManager struct {
	cacheType CacheType
	marshaler *marshaler.Marshaler
	cache     *cache.Cache
	closer    func() error
}

// CacheConfig 缓存配置项
type CacheConfig struct {
	Type       CacheType     `mapstructure:"type" jsonschema:"enum=memory,enum=redis,default=memory" jsonschema_description:"Cache type"`
	Redis      RedisConfig   `mapstructure:"redis" jsonschema_description:"Redis configuration"`
	DefaultTTL time.Duration `mapstructure:"defaultTTL" jsonschema:"minimum=1s,default=5m" jsonschema_description:"Default TTL for cache items"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host" jsonschema_description:"Redis server host"`
	Port     int    `mapstructure:"port" jsonschema_description:"Redis server port"`
	Password string `mapstructure:"password" jsonschema_description:"Redis server password"`
	DB       int    `mapstructure:"db" jsonschema_description:"Redis database number"`
}

// NewCacheManager 创建新的缓存管理器
func NewCacheManager(config *CacheConfig) (*CacheManager, error) {
	var cacheStore store.StoreInterface
	var closer func() error

	switch config.Type {
	case MemoryCache:
		// 创建内存缓存，使用 patrickmn/go-cache
		client := gocache.New(config.DefaultTTL, 10*time.Minute)
		cacheStore = store.NewGoCache(client, &store.Options{
			Expiration: config.DefaultTTL,
		})
	case RedisCache:
		redisClient := redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%d", config.Redis.Host, config.Redis.Port),
			Password: config.Redis.Password,
			DB:       config.Redis.DB,
		})

		// 测试连接
		if _, err := redisClient.Ping(context.Background()).Result(); err != nil {
			return nil, fmt.Errorf("failed to connect to Redis: %w", err)
		}

		cacheStore = store.NewRedis(redisClient, &store.Options{
			Expiration: config.DefaultTTL,
		})
		closer = redisClient.Close
	default:
		return nil, fmt.Errorf("unsupported cache type: %s", config.Type)
	}

	// 创建缓存实例
	cacheInstance := cache.New(cacheStore)

	// 创建带有序列化功能的缓存
	marshalerInstance := marshaler.New(cacheInstance)

	return &CacheManager{
		cacheType: config.Type,
		marshaler: marshalerInstance,
		cache:     cacheInstance,
		closer:    closer,
	}, nil
}

func (c *CacheManager) Close() error {
	if c.closer != nil {
		return c.closer()
	}
	return nil
}

// Get 从缓存中获取数据
func (c *CacheManager) Get(ctx context.Context, key string, value any) error {
	_, err := c.marshaler.Get(ctx, key, value)
	return err
}

func (c *CacheManager) TryGet(ctx context.Context, key string, ttl time.Duration, getter func(context.Context) (string, error)) (string, error) {
	// 尝试从缓存中获取数据
	var data string
	err := c.Get(ctx, key, &data)
	if err == nil {
		return data, nil
	}

	// 如果缓存中没有数据，则调用getter函数获取数据
	data, err = getter(ctx)
	if err != nil {
		return "", err
	}

	// 将获取到的数据存入缓存
	err = c.SetWithTTL(ctx, key, data, ttl)
	if err != nil {
		return "", err
	}

	return data, nil
}

// Set 设置缓存数据，使用默认TTL
func (c *CacheManager) Set(ctx context.Context, key string, value any) error {
	return c.marshaler.Set(ctx, key, value, nil)
}

// SetWithTTL 设置缓存数据，使用指定TTL
func (c *CacheManager) SetWithTTL(ctx context.Context, key string, value any, ttl time.Duration) error {
	return c.marshaler.Set(ctx, key, value, &store.Options{
		Expiration: ttl,
	})
}

// Delete 删除缓存数据
func (c *CacheManager) Delete(ctx context.Context, key string) error {
	return c.marshaler.Delete(ctx, key)
}

// Clear 清空所有缓存
func (c *CacheManager) Clear(ctx context.Context) error {
	return c.marshaler.Clear(ctx)
}

// GetType 获取缓存类型
func (c *CacheManager) GetType() CacheType {
	return c.cacheType
}
