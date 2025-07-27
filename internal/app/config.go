package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/samber/lo"
	"github.com/spf13/viper"
	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/internal/config"
)

func (a *App) GetConfig() *config.Config {
	a.configMu.RLock()
	defer a.configMu.RUnlock()
	return a.config
}

func (a *App) UnmarshalConfig(key string, v any) error {
	a.configMu.RLock()
	defer a.configMu.RUnlock()
	return a.viper.UnmarshalKey(key, v)
}

func ValidConfig(config *config.Config) error {
	if !lo.Contains([]string{"development", "production"}, config.Environment) {
		return fmt.Errorf("environment: %s must be development or production", config.Environment)
	}
	if config.Server.Port < 1 || config.Server.Port > 65535 {
		return fmt.Errorf("server.port: %d must be between 1 and 65535", config.Server.Port)
	}

	if config.Http.Proxy.URL != "" {
		if _, err := client.FormatAndValidateProxyURL(config.Http.Proxy.URL); err != nil {
			return fmt.Errorf("proxy.url: %w", err)
		}
	}

	if config.RSS.MaxCount <= 0 {
		return fmt.Errorf("rss.maxcount: %d must be greater than 0", config.RSS.MaxCount)
	}

	transFormerKeys := map[string]bool{}
	for k := range config.RSS.Transformers {
		transFormerKeys[strings.ToLower(k)] = true
	}

	for i, plugin := range config.RSS.Feeds {
		if plugin.Plugin == "" {
			return fmt.Errorf("rss.feeds[%d].plugin must be set", i)
		}
		if plugin.Feed == "" {
			return fmt.Errorf("rss.feeds[%d].feed must be set", i)
		}
		if plugin.Path == "" {
			return fmt.Errorf("rss.feeds[%d].path must be set", i)
		}
		for _, transformer := range plugin.Transformers {
			if _, ok := transFormerKeys[strings.ToLower(transformer)]; !ok {
				return fmt.Errorf("rss.feeds[%d].transformer: %s not found in rss.transformers", i, transformer)
			}
		}
	}

	return nil
}

func (a *App) loadConfig() error {
	v := viper.New()
	_config, err := config.LoadConfig(v)
	if err != nil {
		return err
	}

	if err := ValidConfig(_config); err != nil {
		return errors.Join(errors.New("invalid config"), err)
	}

	a.configMu.Lock()
	a.viper = v
	a.config = _config
	a.configMu.Unlock()

	return nil
}
