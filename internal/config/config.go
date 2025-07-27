package config

import (
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"github.com/xzzpig/rss-go/internal/cache"
	"github.com/xzzpig/rss-go/internal/log"
)

type Config struct {
	Environment string `jsonschema:"enum=development,enum=production,default=production" jsonschema_description:"Application environment"`
	Server      struct {
		Port int `jsonschema:"minimum=1,maximum=65535,default=8080" jsonschema_description:"Server port"`
	} `jsonschema_description:"Server configuration"`
	Log  log.LogConfig `jsonschema_description:"Logging configuration"`
	Http struct {
		Timeout time.Duration `jsonschema:"minimum=1,default=30s" jsonschema_description:"Timeout for http requests"`
		Proxy   struct {
			URL string `jsonschema_description:"Proxy URL format: [scheme://][user:password@]host[:port] - supported schemes: http, https, socks5"`
		} `jsonschema_description:"Proxy configuration"`
		CFScraper struct {
			APIURL  string        `jsonschema_description:"API URL of the cf-clearance-scraper service"`
			Timeout time.Duration `jsonschema:"minimum=1s,default=60s" jsonschema_description:"Timeout for cf-clearance-scraper requests"`
		} `jsonschema_description:"Cloudflare clearance scraper configuration"`
		CycleTLS struct {
			JA3       string `jsonschema_description:"Default JA3 fingerprint (empty for Chrome default)"`
			UserAgent string `jsonschema_description:"Default User-Agent string (empty for Chrome default)"`
		} `jsonschema_description:"CycleTLS backend configuration"`
	} `jsonschema_description:"HTTP client configuration"`

	Cache cache.CacheConfig `jsonschema_description:"Cache configuration"`
	RSS   struct {
		Feeds        []RSSFeedConfig                   `jsonschema_description:"Feed configuration"`
		Transformers map[string]RSSFeedTransformConfig `jsonschema_description:"Feed Transformer configuration"`
		MaxCount     int                               `jsonschema:"minimum=1,default=30" jsonschema_description:"Maximum items to return in feeds"`
		Format       string                            `jsonschema:"enum=rss,enum=atom,enum=json,default=atom" jsonschema_description:"Output format (rss, atom, json)"`
	} `jsonschema_description:"RSS configuration"`
	Plugin struct {
		Local struct {
			StoreDir string   `jsonschema_description:"Local plugin storage directory" jsonschema:"default=./plugins-local" mapstructure:"storeDir"`
			Plugins  []string `jsonschema_description:"Local plugins to load (e.g. example.com/example/example.ExamplePlugin)"`
			Scan     bool     `jsonschema:"default=false" jsonschema_description:"Scan for .rss-plugin.yaml files in local directory"`
			Zips     []string `jsonschema_description:"Plugin zip files to load (e.g. ./plugins-zip/example.zip)"`
		} `jsonschema_description:"Local plugin configuration"`
		Remote struct {
			StoreDir string               `jsonschema_description:"Remote plugin storage directory" jsonschema:"default=./plugins-remote" mapstructure:"storeDir"`
			Zips     []RSSRemoteZipConfig `jsonschema_description:"Remote plugin zip files to load"`
		} `jsonschema_description:"Remote plugin configuration"`
	} `jsonschema_description:"Plugin configuration" jsonschema:"required"`
}

type RSSFeedTransformConfig struct {
	Plugin      string `jsonschema_description:"Plugin name" jsonschema:"required"`
	Transformer string `jsonschema_description:"Transformer name" jsonschema:"required"`
	Config      any    `jsonschema_description:"Transformer configuration" mapstructure:"-"`
}

type RSSFeedConfig struct {
	Plugin       string   `jsonschema_description:"Plugin name" jsonschema:"required"`
	Feed         string   `jsonschema_description:"Feed name" jsonschema:"required"`
	Path         string   `jsonschema_description:"Path to the feed" jsonschema:"required"`
	MaxCount     int      `jsonschema:"minimum=1" jsonschema_description:"Maximum items to return"`
	Transformers []string `jsonschema_description:"Transformers to apply"`
	Config       any      `jsonschema_description:"Feed configuration" mapstructure:"-"`
}

type RSSRemoteZipConfig struct {
	URL     string `jsonschema_description:"URL of the remote zip file" jsonschema:"required"`
	Name    string `jsonschema_description:"Name of the remote zip file, should be unique globally (e.g. xzzpig.rss-plugins)" jsonschema:"required"`
	MD5     string `jsonschema_description:"MD5 checksum of the remote zip file"`
	NoProxy bool   `jsonschema_description:"Do not use proxy when downloading this zip file"`
}

func setupDefault(v *viper.Viper) {
	v.SetDefault("environment", "production")

	v.SetDefault("server.port", 8080)

	v.SetDefault("log.level", "INFO")
	v.SetDefault("log.output", "stdout")

	v.SetDefault("http.timeout", "30s")
	v.SetDefault("http.cfscraper.timeout", "60s")
	v.SetDefault("http.cycletls.ja3", "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,18-35-65281-45-17513-27-65037-16-10-11-5-13-0-43-23-51,29-23-24,0")
	v.SetDefault("http.cycletls.useragent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36")

	v.SetDefault("cache.type", "memory")
	v.SetDefault("cache.defaultTTL", "5m") // 默认5分钟
	v.SetDefault("cache.redis.host", "localhost")
	v.SetDefault("cache.redis.port", 6379)
	v.SetDefault("cache.redis.db", 0)

	v.SetDefault("rss.maxcount", 30)
	v.SetDefault("rss.format", "atom")

	v.SetDefault("plugin.localDir", "./plugins-local")
	v.SetDefault("plugin.scanLocal", false)
	v.SetDefault("plugin.remote.storeDir", "./plugins-remote")
}

const (
	APP_NAME   = "rss-go"
	ENV_PREFIX = "RSS"
)

func LoadConfig(v *viper.Viper) (*Config, error) {
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("$HOME/.config/" + APP_NAME)
	v.AddConfigPath("/etc/" + APP_NAME)

	v.SetConfigType("yaml")
	v.SetConfigName("config")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	v.SetConfigName("config.dev")
	v.MergeInConfig()

	v.SetEnvPrefix(ENV_PREFIX)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setupDefault(v)

	var cfg Config
	if err := v.Unmarshal(
		&cfg,
		viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToSliceHookFunc(","),
		))); err != nil {
		return nil, err
	}

	return &cfg, nil
}
