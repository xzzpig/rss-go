package client

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type RequestMethod string
type RequestBackend string

const (
	GET     RequestMethod = "GET"
	POST    RequestMethod = "POST"
	PUT     RequestMethod = "PUT"
	DELETE  RequestMethod = "DELETE"
	HEAD    RequestMethod = "HEAD"
	OPTIONS RequestMethod = "OPTIONS"
	PATCH   RequestMethod = "PATCH"
	TRACE   RequestMethod = "TRACE"
	CONNECT RequestMethod = "CONNECT"
)

const (
	BackendAUTO      RequestBackend = "auto"
	BackendRESTY     RequestBackend = "resty"
	BackendCFScraper RequestBackend = "cf-scraper"
	BackendCycleTLS  RequestBackend = "cycletls"
)

type Request interface {
	Backend(backend RequestBackend) Request       // 设置请求后端(默认AUTO)
	Method(method RequestMethod) Request          // 设置请求方法(默认GET)
	URL(url string) Request                       // 设置请求URL
	Query(key, value string) Request              // 设置请求查询参数
	QueryMap(params map[string]string) Request    // 设置请求查询参数(键值对)
	Header(key, value string) Request             // 设置请求头
	Body(body string) Request                     // 设置请求体
	Timeout(timeout int) Request                  // 设置请求超时时间
	Proxy(enable bool) Request                    // 设置是否使用代理(默认true)
	ProxyURL(url string) Request                  // 设置代理URL(默认使用配置中的代理)
	Cookie(cookie *http.Cookie) Request           // 设置请求Cookie
	Cookies(cookies []*http.Cookie) Request       // 设置请求Cookies
	CookieJar(jar http.CookieJar) Request         // 设置Cookie Jar
	Retry(times int, delay time.Duration) Request // 设置重试次数和延迟时间
	Do(context.Context) (Response, error)         // 执行请求并返回响应
}

type Response interface {
	StatusCode() int
	Body() string
}

type contextKey int

const (
	RetryCountKey contextKey = iota
)

var (
	ErrRetryExceeded = fmt.Errorf("retry count exceeded limit")
)
