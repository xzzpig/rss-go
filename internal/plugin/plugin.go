package plugin

import (
	"io/fs"

	"github.com/rs/zerolog"
)

type RSSPlugin interface {
	Name() string
	RSSPluginBody
}

type RSSPluginBody interface {
	Feeds() []RSSFeedFactory
	Transformers() []RSSFeedTransformerFactory
}

type RSSPluginLoadOptions struct {
	Entrypoint string         `mapstructure:"entrypoint"`
	SubDir     string         `mapstructure:"subDir"`
	ParentDir  string         `mapstructure:"parentDir"`
	Fs         fs.FS          `mapstructure:"-"`
	Logger     zerolog.Logger `mapstructure:"-"`
}
