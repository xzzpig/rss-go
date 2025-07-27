package rss

import (
	"reflect"

	"github.com/xzzpig/rss-go/internal/feeds"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

type Feed = feeds.Feed
type Link = feeds.Link
type Author = feeds.Author
type Item = feeds.Item
type Image = feeds.Image
type Enclosure = feeds.Enclosure

func Parse(data []byte) (*Feed, error) {
	return feeds.Parse(data)
}

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/xzzpig/rss-go/pkg/rss/rss": {
			"Feed":      reflect.ValueOf((*Feed)(nil)),
			"Link":      reflect.ValueOf((*Link)(nil)),
			"Author":    reflect.ValueOf((*Author)(nil)),
			"Item":      reflect.ValueOf((*Item)(nil)),
			"Image":     reflect.ValueOf((*Image)(nil)),
			"Enclosure": reflect.ValueOf((*Enclosure)(nil)),
			"Parse":     reflect.ValueOf(Parse),
		},
	})
}
