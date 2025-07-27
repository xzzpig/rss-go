package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/xzzpig/rss-go/internal/config"
	"github.com/xzzpig/rss-go/internal/util"
)

// loadPluginsFromRemote 加载远程ZIP插件
// 从配置的远程URL下载插件，验证其MD5（如果提供），然后加载它们
// 返回值：error - 错误信息
func (a *App) loadPluginsFromRemote(ctx context.Context, zipConfig config.RSSRemoteZipConfig) error {
	cfg := a.GetConfig()
	localPath := filepath.Join(cfg.Plugin.Remote.StoreDir, zipConfig.Name+".zip")

	// 检查插件完整性并下载（如需要）
	newDownload, err := a.downloadPluginZip(ctx, zipConfig, localPath)
	if err != nil {
		return errors.Join(errors.New("failed to check or download remote plugin"), err)
	}

	// 如果下载了新文件且配置了MD5，则验证MD5
	if newDownload && zipConfig.MD5 != "" {
		actualMD5, err := util.GetFileMD5(localPath)
		if err != nil {
			os.Remove(localPath) // 删除可能已损坏的文件
			return errors.Join(errors.New("MD5 validation failed"), err)
		}
		if !strings.EqualFold(actualMD5, zipConfig.MD5) {
			os.Remove(localPath) // 删除可能被篡改的文件
			return fmt.Errorf("plugin MD5 checksum mismatch, expected %s, got %s", zipConfig.MD5, actualMD5)
		}
	}

	// 加载插件
	if err := a.loadPluginsFromZip(ctx, localPath); err != nil {
		return errors.Join(errors.New("failed to load remote plugin"), err)
	}

	return nil
}

// loadPluginsFromRemotes 加载远程ZIP插件
// 从配置的远程URL下载插件，验证其MD5（如果提供），然后加载它们
func (a *App) loadPluginsFromRemotes(ctx context.Context) error {
	logger := a.GetLogger("plugin.remote")

	cfg := a.GetConfig()

	if len(cfg.Plugin.Remote.Zips) == 0 {
		logger.Info().Msg("No remote plugins configured, skipping")
		return nil
	}

	logger.Info().Str("storeDir", cfg.Plugin.Remote.StoreDir).Msg("Starting to load remote plugins")

	if err := os.MkdirAll(cfg.Plugin.Remote.StoreDir, 0755); err != nil {
		return errors.Join(errors.New("failed to create remote plugin store directory"), err)
	}

	// 使用通道收集下载和加载结果
	type pluginResult struct {
		config config.RSSRemoteZipConfig
		path   string
		loaded bool
		err    error
	}
	resultCh := make(chan pluginResult, len(cfg.Plugin.Remote.Zips))

	// 限制并发下载数量，避免过多并发请求
	maxConcurrent := 3
	if len(cfg.Plugin.Remote.Zips) < maxConcurrent {
		maxConcurrent = len(cfg.Plugin.Remote.Zips)
	}

	// 使用信号量控制并发数
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	// 并发下载和加载插件
	for _, zipConfig := range cfg.Plugin.Remote.Zips {
		wg.Add(1)
		go func(zipConfig config.RSSRemoteZipConfig) {
			defer wg.Done()

			// 获取信号量（限制并发）
			sem <- struct{}{}
			defer func() { <-sem }()

			localPath := filepath.Join(cfg.Plugin.Remote.StoreDir, zipConfig.Name+".zip")
			result := pluginResult{
				config: zipConfig,
				path:   localPath,
				loaded: false,
			}

			result.err = a.loadPluginsFromRemote(ctx, zipConfig)
			if result.err != nil {
				logger.Error().Err(result.err).Str("zip", zipConfig.Name).Msg("Failed to load remote plugin")
			} else {
				logger.Info().Str("zip", zipConfig.Name).Str("path", localPath).Msg("Successfully loaded remote plugin")
				result.loaded = true
			}
			resultCh <- result
		}(zipConfig)
	}

	// 等待所有goroutine完成
	wg.Wait()
	close(resultCh)

	// 收集结果
	successful := 0
	failed := 0
	for result := range resultCh {
		if result.loaded {
			successful++
		} else {
			failed++
		}
	}

	logger.Info().
		Int("successful", successful).
		Int("failed", failed).
		Int("total", len(cfg.Plugin.Remote.Zips)).
		Msg("Remote plugins processing completed")

	return nil
}

// downloadPluginZip 检查是否需要下载插件zip并下载
// 返回值：bool - 是否下载了新文件，error - 错误信息
func (a *App) downloadPluginZip(ctx context.Context, zipConfig config.RSSRemoteZipConfig, localPath string) (bool, error) {
	logger := a.GetLogger("plugin.remote")
	cfg := a.GetConfig()

	// 检查文件是否存在
	fileInfo, err := os.Stat(localPath)
	fileExists := err == nil

	proxyURL := ""
	if !zipConfig.NoProxy {
		proxyURL = cfg.Http.Proxy.URL
	}

	// 如果有MD5验证且文件存在，先验证MD5是否匹配
	if fileExists && zipConfig.MD5 != "" {
		actualMD5, err := util.GetFileMD5(localPath)
		if err != nil {
			return false, errors.Join(errors.New("failed to validate plugin MD5"), err)
		}
		if strings.EqualFold(actualMD5, zipConfig.MD5) {
			logger.Debug().Str("zip", zipConfig.Name).Msg("Local plugin file MD5 matches, skipping download")
			return false, nil
		}
		logger.Debug().Str("zip", zipConfig.Name).Msg("Local plugin file MD5 doesn't match, will download")
	} else if fileExists && zipConfig.MD5 == "" {
		// MD5为空时尝试通过HTTP头判断是否需要下载
		logger.Warn().Str("zip", zipConfig.Name).Msg("No MD5 provided, will try to compare file size")

		// 获取远程文件信息
		remoteFileSize, err := util.GetRemoteFileSize(ctx, zipConfig.URL, 10*time.Second, proxyURL)
		if err != nil {
			logger.Warn().Err(err).Str("zip", zipConfig.Name).Msg("Failed to get remote file size, will download anyway")
		} else if remoteFileSize == fileInfo.Size() {
			logger.Debug().Str("zip", zipConfig.Name).Int64("size", fileInfo.Size()).Msg("Local and remote file sizes match, skipping download")
			return false, nil
		} else {
			logger.Debug().
				Str("zip", zipConfig.Name).
				Int64("localSize", fileInfo.Size()).
				Int64("remoteSize", remoteFileSize).
				Msg("File sizes don't match, will download")
		}
	}

	// 下载文件
	logger.Info().Str("url", zipConfig.URL).Str("path", localPath).Msg("Downloading plugin")

	// 创建进度回调函数，将进度写入日志
	progressCallback := func(name string, bytesRead int64, totalSize int64, progress float64) {
		if progress >= 0 {
			logger.Debug().
				Str("file_name", name).
				Float64("progress", progress).
				Int64("bytes_read", bytesRead).
				Int64("total_size", totalSize).
				Msg("Downloading plugin")
		} else {
			// 未知总大小时的进度报告
			logger.Debug().
				Str("file_name", name).
				Int64("bytes_read", bytesRead).
				Msg("Downloading plugin (unknown size)")
		}
	}

	// 使用ThrottledCallback包装器控制回调频率，每秒最多回调一次
	throttled := util.NewThrottledCallback(progressCallback, time.Second)

	// 使用工具方法下载文件，传入进度回调
	written, err := util.DownloadFile(
		ctx,
		util.DownloadFileOptions{
			URL:      zipConfig.URL,
			DestPath: localPath,
			Timeout:  cfg.Http.Timeout,
			Name:     zipConfig.Name,
			ProxyURL: proxyURL,
			Progress: func(name string, bytesRead int64, totalSize int64, progress float64) {
				throttled.Call(name, bytesRead, totalSize, progress)
			},
		},
	)
	if err != nil {
		return false, errors.Join(errors.New("failed to download plugin"), err)
	}

	// 下载完成后记录日志
	logger.Info().
		Str("zip", zipConfig.Name).
		Str("path", localPath).
		Int64("size", written).
		Msg("Plugin downloaded successfully")

	return true, nil
}
