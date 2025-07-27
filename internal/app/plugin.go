package app

import (
	"context"
	"fmt"

	"github.com/samber/lo"
	"github.com/xzzpig/rss-go/internal/config"
	"github.com/xzzpig/rss-go/internal/plugin"
	"github.com/xzzpig/rss-go/internal/plugin/builtin"
)

func (a *App) RegisterPluginOptions(name string, options *plugin.RSSPluginLoadOptions) {
	a.registryMu.Lock()
	defer a.registryMu.Unlock()

	if _, exists := a.pluginOptions[name]; exists {
		a.GetLogger("plugin").Error().Str("plugin_id", name).Msg("Plugin preload information already registered, cannot register again")
		return
	}
	a.pluginOptions[name] = options
}

func (a *App) GetPlugin(ctx context.Context, name string) (plugin.RSSPlugin, error) {
	a.registryMu.RLock()
	p, ok := a.registry[name]
	a.registryMu.RUnlock()
	if ok {
		return p, nil
	}

	a.registryMu.Lock()
	defer a.registryMu.Unlock()

	// Double check
	if p, ok := a.registry[name]; ok {
		return p, nil
	}

	options, ok := a.pluginOptions[name]
	if !ok {
		return nil, fmt.Errorf("plugin not found: %s", name)
	}

	logger := a.GetLogger("plugin")
	logger.Info().Str("plugin_id", name).Msg("Start loading plugin")

	options.Logger = a.GetLogger("yaegi").With().Str("plugin", name).Logger()

	p, err := plugin.LoadYaegiPlugin(ctx, options)
	if err != nil {
		logger.Error().Err(err).Str("plugin_id", name).Msg("Failed to load plugin")
		return nil, fmt.Errorf("failed to load plugin: %w", err)
	}

	a.registry[name] = p
	logger.Info().Str("plugin_id", name).Msg("Successfully loaded plugin")
	return p, nil
}

func (a *App) loadPlugins(ctx context.Context) {
	logger := a.GetLogger("plugin")
	logger.Info().Msg("Starting to load plugins")

	a.loadBuiltInPlugins(ctx)
	logger.Info().Msg("Built-in plugins loaded")

	cfg := a.GetConfig()

	if len(cfg.Plugin.Local.Plugins) == 0 {
		logger.Info().Msg("No local plugins configured, skipping")
	} else {
		count := a.loadLocalPlugins(ctx)
		logger.Info().Int("count", count).Msg("Local plugins loaded")
	}

	if cfg.Plugin.Local.Scan {
		logger.Info().Msg("Starting to scan local directory for plugin configuration files")
		err := a.loadLocalPluginsFromScan(ctx, cfg.Plugin.Local.StoreDir)
		if err != nil {
			logger.Error().Err(err).Msg("Failed to load plugins from local directory scan")
		} else {
			logger.Info().Msg("Completed loading plugins from local directory scan")
		}
	} else {
		logger.Info().Msg("ScanLocal configuration not enabled, skipping local directory scan")
	}

	if len(cfg.Plugin.Local.Zips) > 0 {
		logger.Info().Msg("Starting to load ZIP plugins")
		count := 0

		for _, zipPath := range cfg.Plugin.Local.Zips {
			if err := a.loadPluginsFromZip(ctx, zipPath); err != nil {
				logger.Error().Err(err).Str("zip", zipPath).Msg("Failed to load ZIP plugin")
				continue
			}
			count++
		}

		logger.Info().Int("count", count).Msg("ZIP plugins loaded")
	} else {
		logger.Info().Msg("No ZIP plugins configured, skipping")
	}

	if err := a.loadPluginsFromRemotes(ctx); err != nil {
		logger.Error().Err(err).Msg("Failed to load plugins from remote")
	} else {
		logger.Info().Msg("Completed loading plugins from remote")
	}
}

func (a *App) loadBuiltInPlugins(_ context.Context) {
	a.registryMu.Lock()
	defer a.registryMu.Unlock()
	for _, plugin := range builtin.BuiltinPlugins {
		a.registry[plugin.Name()] = plugin
		a.GetLogger("plugin").Info().Str("plugin_id", plugin.Name()).Msg("Registered built-in plugin")
	}
}

func (a *App) loadTransformer(ctx context.Context, name string, config config.RSSFeedTransformConfig) (plugin.RSSFeedTransformer, error) {
	pluginName := config.Plugin
	transformerName := config.Transformer

	p, err := a.GetPlugin(ctx, pluginName)
	if err != nil {
		return nil, fmt.Errorf("plugin not found: %s", pluginName)
	}

	factory, _ := lo.Find(p.Transformers(), func(f plugin.RSSFeedTransformerFactory) bool {
		return f.Name() == transformerName
	})

	if factory == nil {
		return nil, fmt.Errorf("transformer not found: %s", transformerName)
	}

	transformerConfig := factory.Config()(ctx)
	if transformerConfig != nil {
		if err := a.UnmarshalConfig(fmt.Sprintf("rss.transformers.%s.config", name), transformerConfig); err != nil {
			return nil, fmt.Errorf("failed to parse transformer configuration: %w", err)
		}
		a.GetLogger("rss").Debug().Interface("config", transformerConfig).Str("transformer_id", name).Msg("Successfully parsed transformer configuration")
	}

	transformer, err := factory.Load(ctx, transformerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to load transformer: %w", err)
	}

	return transformer, nil
}
