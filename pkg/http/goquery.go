package http

import (
	"reflect"

	"github.com/PuerkitoBio/goquery"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/PuerkitoBio/goquery/goquery": {
			"Document":              reflect.ValueOf((*goquery.Document)(nil)),
			"Selection":             reflect.ValueOf((*goquery.Selection)(nil)),
			"NewDocumentFromNode":   reflect.ValueOf(goquery.NewDocumentFromNode),
			"NewDocumentFromReader": reflect.ValueOf(goquery.NewDocumentFromReader),
		},
	})
}
