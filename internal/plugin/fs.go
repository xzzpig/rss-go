package plugin

import (
	"context"
	"errors"
	"io/fs"

	"github.com/spf13/viper"
)

func LoadFsPlugins(ctx context.Context, fsys fs.FS, fn func(options *RSSPluginLoadOptions, path string, err error) error) error {
	// 使用 fs.WalkDir 遍历文件系统并查找 .rss-plugin.yaml 文件
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fn(nil, path, errors.Join(errors.New("failed to traverse file system"), err))
		}

		if d.IsDir() {
			if d.Name() == "vendor" {
				return fs.SkipDir // 跳过 vendor 目录
			}
			return nil
		}

		if d.Name() != ".rss-plugin.yaml" {
			return nil // 只处理 .rss-plugin.yaml 文件
		}

		// 读取插件配置文件
		pluginOptionsFile, err := fsys.Open(path)
		if err != nil {
			return fn(nil, path, errors.Join(errors.New("failed to open plugin configuration file"), err))
		}
		defer pluginOptionsFile.Close()

		v := viper.New()
		v.SetConfigType("yaml")
		if err := v.ReadConfig(pluginOptionsFile); err != nil {
			return fn(nil, path, errors.Join(errors.New("failed to read plugin configuration file"), err))
		}

		var pluginOptions RSSPluginLoadOptions
		if err := v.Unmarshal(&pluginOptions); err != nil {
			return fn(nil, path, errors.Join(errors.New("failed to parse plugin configuration file"), err))
		}

		if pluginOptions.Entrypoint == "" {
			return fn(nil, path, errors.New("entrypoint in plugin configuration cannot be empty"))
		}

		pluginOptions.Fs = fsys

		return fn(&pluginOptions, path, nil)
	})
}
