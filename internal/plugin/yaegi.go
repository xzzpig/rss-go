package plugin

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	inter_fs "github.com/xzzpig/rss-go/internal/fs"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

var _ RSSPlugin = (*yaegiPlugin)(nil)

type yaegiPlugin struct {
	name string
	RSSPluginBody
}

func (p *yaegiPlugin) Name() string {
	return p.name
}

func parsePluginStr(pluginStr string) (pkg, name string) {
	paths := strings.Split(pluginStr, "/")
	name = paths[len(paths)-1]
	names := strings.Split(name, ".")
	paths[len(paths)-1] = names[0]

	return strings.Join(paths, "/"), name
}

func LoadYaegiPlugin(
	ctx context.Context,
	options *RSSPluginLoadOptions,
) (RSSPlugin, error) {
	_fs := options.Fs
	var err error = nil

	if options.SubDir != "" {
		_fs, err = fs.Sub(_fs, options.SubDir)
		if err != nil {
			return nil, err
		}
	}
	if options.ParentDir != "" {
		_fs = inter_fs.NewParentFS(_fs, options.ParentDir)
	}

	i, err := yaegi.NewInterpreter(ctx, yaegi.YaegiInterpOptions{
		Logger: options.Logger,
		Fs:     _fs,
	})
	if err != nil {
		return nil, err
	}
	pluginPkg, pluginName := parsePluginStr(options.Entrypoint)
	if _, err := i.Eval(`import "` + pluginPkg + `"`); err != nil {
		return nil, errors.Join(errors.New("failed to import plugin package"), err)
	}
	pluginValue, err := i.Eval(pluginName)
	if err != nil {
		return nil, errors.Join(errors.New("failed to get plugin"), err)
	}
	pluginBody, ok := pluginValue.Interface().(RSSPluginBody)
	if !ok {
		return nil, errors.New("plugin does not implement RSSPlugin interface")
	}
	return &yaegiPlugin{
		name:          options.Entrypoint,
		RSSPluginBody: pluginBody,
	}, nil
}
