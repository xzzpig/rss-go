package app

import (
	"archive/zip"
	"context"
	"errors"
	"os"

	"github.com/xzzpig/rss-go/internal/plugin"
)

func (a *App) loadPluginsFromZip(ctx context.Context, zipPath string) error {
	logger := a.GetLogger("plugin.zip")
	logger.Info().Str("zip", zipPath).Msg("Starting to preload plugins from zip")

	zipFile, err := os.Open(zipPath)
	if err != nil {
		return errors.Join(errors.New("failed to open zip file"), err)
	}
	a.Defer(zipFile.Close)

	zipStat, err := zipFile.Stat()
	if err != nil {
		return errors.Join(errors.New("failed to get zip file status"), err)
	}
	if zipStat.Size() == 0 {
		return errors.New("zip file is empty")
	}

	zipReader, err := zip.NewReader(zipFile, zipStat.Size())
	if err != nil {
		return errors.Join(errors.New("failed to create zip reader"), err)
	}

	count := 0

	err = plugin.LoadFsPlugins(ctx, zipReader, func(options *plugin.RSSPluginLoadOptions, path string, err error) error {
		if err != nil {
			logger.Error().Err(err).Str("path", path).Msg("Failed to preload plugin from zip file")
			return nil
		}

		a.RegisterPluginOptions(options.Entrypoint, options)
		logger.Info().Str("plugin", options.Entrypoint).Str("path", path).Msg("Successfully preloaded plugin from zip file")
		count++
		return nil
	})

	if err != nil {
		return errors.Join(errors.New("failed to preload plugins from zip"), err)
	}

	logger.Debug().Int("count", count).Str("zipPath", zipPath).Msg("Number of plugins preloaded from zip file")
	return nil
}
