package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/samber/lo"
	"github.com/xzzpig/rss-go/internal/contexts"
	"github.com/xzzpig/rss-go/internal/plugin"
)

func (a *App) registerRSSRoutes(routerGroup *gin.RouterGroup) {
	ctx := contexts.WithApp(context.Background(), a)
	logger := a.GetLogger("rss")

	a.loadPlugins(ctx)

	cfg := a.GetConfig()
	feedConfigs := cfg.RSS.Feeds
	transformerConfigs := cfg.RSS.Transformers

	transformerMap := make(map[string]plugin.RSSFeedTransformer)
	for name, config := range transformerConfigs {
		transformer, err := a.loadTransformer(ctx, name, config)
		if err != nil {
			logger.Error().Err(err).Str("transformer_id", name).Msg("Failed to load transformer")
			continue
		}
		transformerMap[strings.ToLower(name)] = transformer
		logger.Info().Str("transformer_id", name).Msg("Successfully loaded transformer")
	}

	for i, feedConfig := range feedConfigs {
		pluginName := feedConfig.Plugin
		feedName := feedConfig.Feed
		basePath := feedConfig.Path
		maxCount := feedConfig.MaxCount

		p, err := a.GetPlugin(ctx, pluginName)
		if err != nil {
			logger.Warn().Err(err).Str("plugin", pluginName).Msg("Plugin not found, skipping route registration")
			continue
		}

		factory, _ := lo.Find(p.Feeds(), func(f plugin.RSSFeedFactory) bool {
			return f.Name() == feedName
		})

		if factory == nil {
			logger.Warn().Str("plugin", pluginName).Str("feed", feedName).Msg("Feed not found, skipping route registration")
			continue
		}

		if !strings.HasPrefix(basePath, "/") {
			basePath = "/" + basePath
		}

		paramPath := factory.Path()

		fullPath := basePath
		if paramPath != "" {
			if strings.HasSuffix(basePath, "/") && strings.HasPrefix(paramPath, "/") {
				fullPath = basePath + paramPath[1:]
			} else if !strings.HasSuffix(basePath, "/") && !strings.HasPrefix(paramPath, "/") {
				fullPath = basePath + "/" + paramPath
			} else {
				fullPath = basePath + paramPath
			}
		}

		feedLogger := a.GetLogger(fmt.Sprintf("rss.%s.%s", pluginName, feedName))

		_feedConfig := factory.Config()(ctx)
		if _feedConfig != nil {
			if err := a.UnmarshalConfig(fmt.Sprintf("rss.feeds.%d.config", i), _feedConfig); err != nil {
				feedLogger.Error().Err(err).Msg("Failed to parse plugin configuration, skipping route registration")
				continue
			}
			feedLogger.Debug().Interface("config", _feedConfig).Msg("Successfully parsed plugin configuration")
		}

		provider, err := factory.Load(ctx, _feedConfig)
		if err != nil {
			feedLogger.Error().Err(err).Msg("Failed to load RSS source, skipping route registration")
			continue
		}

		if provider == nil {
			feedLogger.Warn().Msg("RSS source provider is empty, skipping route registration")
			continue
		}

		if len(feedConfig.Transformers) > 0 {
			feedLogger.Info().Strs("transformers", feedConfig.Transformers).Msg("Applying feed transformers")
			transformers := make([]plugin.RSSFeedTransformer, 0, len(feedConfig.Transformers))

			for _, transformerName := range feedConfig.Transformers {
				transformer, ok := transformerMap[strings.ToLower(transformerName)]
				if !ok {
					feedLogger.Warn().Str("transformer", transformerName).Msg("Transformer not defined, skipping")
					continue
				}
				transformers = append(transformers, transformer)
			}

			if len(transformers) > 0 {
				provider = plugin.RSSFeedTransformerWrapper(transformers, provider)
			}
		}

		routerGroup.GET(fullPath, func(c *gin.Context) {
			a.handleRSSRequest(&rssRequestData{
				genContext:   c,
				provider:     provider,
				logger:       feedLogger,
				feedMaxCount: maxCount,
			})
		})

		logger.Info().Str("path", fullPath).Str("plugin", pluginName).Str("feed", feedName).Msg("Registered RSS route")
	}
}

type rssRequestData struct {
	genContext   *gin.Context
	provider     plugin.RSSFeedGenerator
	logger       *zerolog.Logger
	feedMaxCount int
}

func (a *App) handleRSSRequest(data *rssRequestData) {
	ctx := data.genContext.Request.Context()
	ctx = contexts.WithGinContext(ctx, data.genContext)
	ctx = contexts.WithLogger(ctx, data.logger)

	params := make(map[string]string)

	for _, param := range data.genContext.Params {
		params[param.Key] = param.Value
	}
	for key, values := range data.genContext.Request.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	feedData := plugin.RSSFeedData{
		Params:   params,
		Logger:   data.logger,
		FeedPath: data.genContext.Request.URL.Path,
	}

	if countStr := data.genContext.Query("_count"); countStr != "" {
		var count int
		if _, err := fmt.Sscanf(countStr, "%d", &count); err == nil && count > 0 {
			feedData.MaxCount = count
		}
	}
	if feedData.MaxCount <= 0 {
		feedData.MaxCount = data.feedMaxCount
	}
	if feedData.MaxCount <= 0 {
		feedData.MaxCount = a.GetConfig().RSS.MaxCount
	}

	feedData.Format = data.genContext.Query("_format")
	if feedData.Format == "" {
		feedData.Format = a.GetConfig().RSS.Format
	}

	data.logger.Debug().
		Str("path", feedData.FeedPath).
		Int("maxCount", feedData.MaxCount).
		Str("format", feedData.Format).
		Msg("Processing RSS request")

	feed, err := data.provider.Generate(ctx, feedData)
	if err != nil {
		data.logger.Error().Err(err).Msg("Failed to generate RSS source")
		data.genContext.String(http.StatusInternalServerError, "Failed to generate RSS source: %v", err)
		return
	}

	if len(feed.Items) > feedData.MaxCount {
		originalCount := len(feed.Items)
		feed.Items = feed.Items[:feedData.MaxCount]
		data.logger.Debug().Int("original", originalCount).Int("limited", feedData.MaxCount).Msg("Limited the number of feed items")
	}

	var rss string
	switch feedData.Format {
	case "rss":
		data.genContext.Header("Content-Type", "application/xml")
		rss, err = feed.ToRss()
	case "json":
		data.genContext.Header("Content-Type", "application/json")
		rss, err = feed.ToJSON()
	default:
		data.genContext.Header("Content-Type", "application/xml")
		rss, err = feed.ToAtom()
	}
	if err != nil {
		data.logger.Error().Err(err).Str("format", feedData.Format).Msg("Failed to convert RSS format")
		data.genContext.String(http.StatusInternalServerError, "Failed to convert RSS format: %v", err)
		return
	}

	data.logger.Debug().Str("format", feedData.Format).Int("size", len(rss)).Msg("RSS content generated")
	data.genContext.String(http.StatusOK, rss)
}
