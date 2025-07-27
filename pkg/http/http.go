package http

import (
	"context"
	"reflect"

	"github.com/xzzpig/rss-go/internal/client"
	"github.com/xzzpig/rss-go/internal/plugin/yaegi"
)

type Request = client.Request
type Response = client.Response
type RequestMethod = client.RequestMethod
type RequestBackend = client.RequestBackend

const (
	GET     = client.GET
	POST    = client.POST
	PUT     = client.PUT
	DELETE  = client.DELETE
	HEAD    = client.HEAD
	OPTIONS = client.OPTIONS
	PATCH   = client.PATCH
	TRACE   = client.TRACE
	CONNECT = client.CONNECT
)

const (
	BackendAUTO      = client.BackendAUTO
	BackendRESTY     = client.BackendRESTY
	BackendCFScraper = client.BackendCFScraper
	BackendCycleTLS  = client.BackendCycleTLS
)

func NewRequest(ctx context.Context) Request {
	return client.NewRequestImpl(ctx)
}

func init() {
	yaegi.AddYaegiSymbols(map[string]map[string]reflect.Value{
		"github.com/xzzpig/rss-go/pkg/http/http": {
			"Request":        reflect.ValueOf((*Request)(nil)),
			"Response":       reflect.ValueOf((*Response)(nil)),
			"RequestMethod":  reflect.ValueOf((*RequestMethod)(nil)),
			"RequestBackend": reflect.ValueOf((*RequestBackend)(nil)),

			"GET":     reflect.ValueOf(GET),
			"POST":    reflect.ValueOf(POST),
			"PUT":     reflect.ValueOf(PUT),
			"DELETE":  reflect.ValueOf(DELETE),
			"HEAD":    reflect.ValueOf(HEAD),
			"OPTIONS": reflect.ValueOf(OPTIONS),
			"PATCH":   reflect.ValueOf(PATCH),
			"TRACE":   reflect.ValueOf(TRACE),
			"CONNECT": reflect.ValueOf(CONNECT),

			"BackendAUTO":      reflect.ValueOf(BackendAUTO),
			"BackendRESTY":     reflect.ValueOf(BackendRESTY),
			"BackendCFScraper": reflect.ValueOf(BackendCFScraper),
			"BackendCycleTLS":  reflect.ValueOf(BackendCycleTLS),

			"NewRequest": reflect.ValueOf(NewRequest),
		},
	})
}
