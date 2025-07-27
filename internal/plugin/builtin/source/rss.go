package source

import (
	"context"
	"fmt"

	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/internal/feeds"
	"github.com/xzzpig/rss-go/pkg/plugin"
	"github.com/xzzpig/rss-go/pkg/rss"
)

type RssConfig struct {
	Url string
}

func generateRssFeed(ctx context.Context, config *RssConfig, data plugin.RSSFeedData) (rss.Feed, error) {
	logger := data.Logger

	url := config.Url
	if url == "" {
		return rss.Feed{}, fmt.Errorf("url is empty in config")
	}

	logger.Debug().Str("url", url).Msg("Fetching rss feed")

	resp, err := client.NewRequestImpl(ctx).URL(url).Do(ctx)
	if err != nil {
		logger.Error().Err(err).Str("url", url).Msg("Failed to fetch rss feed")
		return rss.Feed{}, fmt.Errorf("failed to fetch rss feed: %w", err)
	}

	feed, err := feeds.Parse([]byte(resp.Body()))
	if err != nil {
		logger.Error().Err(err).Str("url", url).Msg("Failed to parse rss feed")
		return rss.Feed{}, fmt.Errorf("failed to parse rss feed: %w", err)
	}

	logger.Info().Str("url", url).Msg("Successfully generated rss feed")
	return *feed, nil
}
