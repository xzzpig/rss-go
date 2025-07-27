package plugin

import (
	"reflect"

	"github.com/rs/zerolog"
	inter_plugin "github.com/xzzpig/rss-go/internal/plugin"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

type RSSPluginBody = inter_plugin.RSSPluginBody

type RSSFeedData = inter_plugin.RSSFeedData

type RSSFeedFactory = inter_plugin.RSSFeedFactory
type RSSFeedFactoryMetadata = inter_plugin.RSSFeedFactoryMetadata
type RSSFeedGenerator = inter_plugin.RSSFeedGenerator

type RSSFeedTransformer = inter_plugin.RSSFeedTransformer
type RSSFeedTransformerFactory = inter_plugin.RSSFeedTransformerFactory
type RSSFeedTransformerFactoryMetadata = inter_plugin.RSSFeedTransformerFactoryMetadata

type Logger = zerolog.Logger

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/xzzpig/rss-go/pkg/plugin/plugin": {
			"RSSPluginBody":   reflect.ValueOf((*RSSPluginBody)(nil)),
			"RSSCommonPlugin": reflect.ValueOf((*RSSCommonPlugin)(nil)),

			"RSSFeedData": reflect.ValueOf((*RSSFeedData)(nil)),

			"RSSFeedFactory":              reflect.ValueOf((*RSSFeedFactory)(nil)),
			"RSSFeedFactoryMetadata":      reflect.ValueOf((*RSSFeedFactoryMetadata)(nil)),
			"RSSFeedGenerator":            reflect.ValueOf((*RSSFeedGenerator)(nil)),
			"RSSCommonFeedGenerator":      reflect.ValueOf((*RSSCommonFeedGenerator)(nil)),
			"RSSCommonFeedFactoryOptions": reflect.ValueOf((*RSSCommonFeedFactoryOptions)(nil)),
			"NewRSSCommonFeedFactory":     reflect.ValueOf(NewRSSCommonFeedFactory),

			"RSSFeedTransformer":                 reflect.ValueOf((*RSSFeedTransformer)(nil)),
			"RSSCommonTransformer":               reflect.ValueOf((*RSSCommonTransformer)(nil)),
			"RSSFeedTransformerFactory":          reflect.ValueOf((*RSSFeedTransformerFactory)(nil)),
			"RSSFeedTransformerFactoryMetadata":  reflect.ValueOf((*RSSFeedTransformerFactoryMetadata)(nil)),
			"RSSCommonTransformerFactoryOptions": reflect.ValueOf((*RSSCommonTransformerFactoryOptions)(nil)),
			"NewRSSCommonTransformerFactory":     reflect.ValueOf(NewRSSCommonTransformerFactory),

			"Logger": reflect.ValueOf((*Logger)(nil)),
		},
	})
}
