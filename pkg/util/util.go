package util

import (
	"reflect"

	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/xzzpig/rss-go/pkg/util/util": {
			"ParseRelativeDate": reflect.ValueOf(ParseRelativeDate),
		},
	})
}
