package builtin

import (
	"github.com/xzzpig/rss-go/internal/plugin"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/cache"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/distinct"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/fetch"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/filter"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/html"
	"github.com/xzzpig/rss-go/internal/plugin/builtin/source"
)

type builtinPlugin struct {
	name string
	plugin.RSSPluginBody
}

func (p *builtinPlugin) Name() string {
	return p.name
}

var BuiltinPlugins = []plugin.RSSPlugin{
	&builtinPlugin{name: "builtin.Cache", RSSPluginBody: cache.CachePlugin},
	&builtinPlugin{name: "builtin.Distinct", RSSPluginBody: distinct.DistinctPlugin},
	&builtinPlugin{name: "builtin.Source", RSSPluginBody: source.RSSPlugin},
	&builtinPlugin{name: "builtin.Fetch", RSSPluginBody: fetch.RSSPlugin},
	&builtinPlugin{name: "builtin.Filter", RSSPluginBody: filter.FilterPlugin},
	&builtinPlugin{name: "builtin.Html", RSSPluginBody: html.HtmlPlugin},
}
