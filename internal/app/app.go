package app

import (
	"errors"
	"net/http"
	"sync"

	"github.com/spf13/viper"
	"github.com/xzzpig/rss-go/internal/cache"
	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/internal/config"
	"github.com/xzzpig/rss-go/internal/log"
	"github.com/xzzpig/rss-go/internal/plugin"
)

type App struct {
	viper               *viper.Viper
	config              *config.Config
	configMu            sync.RWMutex                            // 保护 Config 的读写
	registry            map[string]plugin.RSSPlugin             // 已加载的插件
	pluginOptions       map[string]*plugin.RSSPluginLoadOptions // 预载插件信息
	registryMu          sync.RWMutex                            // 保护 registry 和 pluginOptions 的并发访问
	httpServer          *http.Server                            // 用于优雅关闭 HTTP 服务器
	WAFSessionMap       *client.WAFSessionMap                   // 存储各站点的 WAF 会话信息，重载时不会重新初始化
	closeCallbacks      []func() error                          // 关闭时的回调函数列表
	closeMu             sync.Mutex                              // 保护 closeCallbacks 的并发访问
	reloadMu            sync.Mutex                              // 确保同时只有一个 Reload 正在进行
	*cache.CacheManager                                         // 缓存管理器，重载时不会重新初始化
	*log.LogService
}

func NewApp() (*App, error) {
	var app App

	if err := app.initApp(); err != nil {
		return nil, err
	}

	return &app, nil
}

func (a *App) Close() error {
	a.closeMu.Lock()
	callbacks := a.closeCallbacks
	a.closeCallbacks = nil
	a.closeMu.Unlock()

	errorArr := make([]error, 0)
	for _, callback := range callbacks {
		if err := callback(); err != nil {
			errorArr = append(errorArr, err)
		}
	}
	if len(errorArr) > 0 {
		return errors.Join(errorArr...)
	}
	return nil
}

func (a *App) Defer(callback func() error) {
	a.closeMu.Lock()
	defer a.closeMu.Unlock()
	a.closeCallbacks = append(a.closeCallbacks, callback)
}

func (a *App) Reload() error {
	a.reloadMu.Lock()
	defer a.reloadMu.Unlock()

	logger := a.GetLogger("app")
	logger.Info().Msg("Reloading application")

	if err := a.loadConfig(); err != nil {
		logger.Error().Err(err).Msg("Failed to load configuration during reload, reload aborted")
		return err
	}

	// 关闭当前应用
	if err := a.Close(); err != nil {
		logger.Error().Err(err).Msg("Failed to close application during reload")
		return err
	}

	// 重新初始化应用
	if err := a.initApp(); err != nil {
		logger.Error().Err(err).Msg("Failed to reinitialize application")
		return err
	}

	// 重新初始化和启动HTTP服务器
	logger.Info().Msg("Restarting HTTP server")
	a.httpServer.Handler = a.createGinEngine()

	logger.Info().Msg("Application reload completed")
	return nil
}

func (a *App) initApp() (err error) {
	a.configMu.RLock()
	cfg := a.config
	a.configMu.RUnlock()

	if cfg == nil {
		if err = a.loadConfig(); err != nil {
			return err
		}
		a.configMu.RLock()
		cfg = a.config
		a.configMu.RUnlock()
	}

	a.LogService, err = log.NewLogService(&cfg.Log)
	if err != nil {
		return err
	}

	if a.CacheManager == nil {
		a.CacheManager, err = cache.NewCacheManager(&cfg.Cache)
		if err != nil {
			return err
		}
	}

	if a.WAFSessionMap == nil {
		a.WAFSessionMap = client.NewWAFSessionMap()
	}

	a.registryMu.Lock()
	a.registry = make(map[string]plugin.RSSPlugin)
	a.pluginOptions = make(map[string]*plugin.RSSPluginLoadOptions)
	a.registryMu.Unlock()

	a.closeMu.Lock()
	a.closeCallbacks = make([]func() error, 0)
	a.closeMu.Unlock()

	return nil
}
