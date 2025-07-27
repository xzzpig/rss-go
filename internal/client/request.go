package client

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/xzzpig/rss-go/internal/contexts"
)

var (
	_ Request  = (*request)(nil)
	_ Response = (*response)(nil)
)

type request struct {
	method          RequestMethod
	url             string
	logger          *zerolog.Logger
	backend         RequestBackend
	enableProxy     bool
	customProxyURL  string
	timeoutDuration time.Duration
	retryCount      int
	retryDelay      time.Duration
	headers         map[string]string
	queryParams     map[string]string
	bodyContent     string
	cookies         []*http.Cookie
	cookieJar       http.CookieJar
}

type response struct {
	statusCode int
	body       string
}

func newRequest(ctx context.Context) Request {
	logger := contexts.GetLogger(ctx)

	r := &request{
		method:      GET,
		backend:     BackendAUTO,
		enableProxy: true,
		logger:      logger,
		headers:     make(map[string]string),
		queryParams: make(map[string]string),
		cookies:     make([]*http.Cookie, 0),
	}

	return r
}

func NewRequestImpl(ctx context.Context) Request {
	return newRequest(ctx)
}

func (r *request) Backend(backend RequestBackend) Request {
	r.backend = backend
	return r
}

func (r *request) Method(method RequestMethod) Request {
	r.method = method
	return r
}

func (r *request) URL(url string) Request {
	r.url = url
	return r
}

func (r *request) Query(key, value string) Request {
	r.queryParams[key] = value
	return r
}

func (r *request) QueryMap(params map[string]string) Request {
	for k, v := range params {
		r.queryParams[k] = v
	}
	return r
}

func (r *request) Header(key, value string) Request {
	r.headers[key] = value
	return r
}

func (r *request) Body(body string) Request {
	r.bodyContent = body
	return r
}

func (r *request) Timeout(timeout int) Request {
	r.timeoutDuration = time.Duration(timeout) * time.Second
	return r
}

func (r *request) Proxy(enable bool) Request {
	r.enableProxy = enable
	return r
}

func (r *request) ProxyURL(url string) Request {
	r.customProxyURL = url
	return r
}

func (r *request) Cookie(cookie *http.Cookie) Request {
	r.cookies = append(r.cookies, cookie)
	return r
}

func (r *request) Cookies(cookies []*http.Cookie) Request {
	r.cookies = append(r.cookies, cookies...)
	return r
}

func (r *request) CookieJar(jar http.CookieJar) Request {
	r.cookieJar = jar
	return r
}

func (r *request) Retry(times int, delay time.Duration) Request {
	r.retryCount = times
	r.retryDelay = delay
	return r
}

func (r *request) Do(ctx context.Context) (Response, error) {
	switch r.backend {
	case BackendCFScraper:
		return r.doWithCFScraper(ctx)
	case BackendCycleTLS:
		return r.doWithCycleTLS(ctx)
	case BackendAUTO:
		return r.doWithAuto(ctx)
	case BackendRESTY:
		return r.doWithResty(ctx)
	default:
		r.logger.Warn().Str("backend", string(r.backend)).Msg("Unsupported backend, using resty")
		return r.doWithResty(ctx)
	}
}

func (r *response) StatusCode() int {
	return r.statusCode
}

func (r *response) Body() string {
	return r.body
}
