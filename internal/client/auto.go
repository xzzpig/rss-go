package client

import (
	"context"

	"github.com/xzzpig/rss-go/internal/contexts"
)

func (r *request) doWithAuto(ctx context.Context) (Response, error) {
	resp, err := r.doWithResty(ctx)
	if err != nil {
		return nil, err
	}

	if contexts.GetConfig(ctx).Http.CFScraper.APIURL != "" && isCloudflareBlocked(resp) {
		r.logger.Info().Msg("Cloudflare protection detected, automatically switching to CF-Scraper backend")
		return r.doWithCFScraper(ctx)
	}

	return resp, nil
}
