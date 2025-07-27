package app

import (
	"context"
	"errors"
	"os"

	"github.com/xzzpig/rss-go/internal/plugin"
)

func (a *App) loadLocalPlugins(_ context.Context) int {
	logger := a.GetLogger("plugin.local")
	yaegiLogger := a.GetLogger("yaegi")
	count := 0

	cfg := a.GetConfig()

	logger.Info().Str("dir", cfg.Plugin.Local.StoreDir).Msg("Starting to preload local plugins")

	for _, entrypoint := range cfg.Plugin.Local.Plugins {
		logger.Debug().Str("plugin", entrypoint).Msg("Attempting to preload local plugin")

		options := &plugin.RSSPluginLoadOptions{
			Entrypoint: entrypoint,
			Fs:         os.DirFS(cfg.Plugin.Local.StoreDir),
			Logger:     yaegiLogger.With().Str("plugin", entrypoint).Logger(),
		}

		a.RegisterPluginOptions(entrypoint, options)
		logger.Info().Str("plugin", entrypoint).Msg("Successfully preloaded local plugin")
		count++
	}

	return count
}

func (a *App) loadLocalPluginsFromScan(ctx context.Context, path string) error {
	logger := a.GetLogger("plugin.scan")
	localFS := os.DirFS(path)
	count := 0

	err := plugin.LoadFsPlugins(ctx, localFS, func(options *plugin.RSSPluginLoadOptions, path string, err error) error {
		if err != nil {
			logger.Error().Err(err).Str("path", path).Msg("Failed to load plugin from local configuration file")
			return nil
		}

		a.RegisterPluginOptions(options.Entrypoint, options)
		logger.Info().Str("plugin", options.Entrypoint).Str("path", path).Msg("Successfully preloaded plugin from local configuration file")
		count++
		return nil
	})
	if err != nil {
		return errors.Join(errors.New("failed to load plugins from local directory"), err)
	}

	logger.Debug().Int("count", count).Str("path", path).Msg("Number of plugins preloaded from local directory")

	return nil
}
