package client

import (
	"context"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/xzzpig/rss-go/internal/contexts"
)

// createRestyClient 创建并配置一个resty客户端
func (r *request) createRestyClient(ctx context.Context) *resty.Client {
	client := resty.New()

	// 设置超时时间
	if r.timeoutDuration > 0 {
		client.SetTimeout(r.timeoutDuration)
	} else if cfg := contexts.GetConfig(ctx); cfg != nil && cfg.Http.Timeout > 0 {
		client.SetTimeout(cfg.Http.Timeout)
	} else {
		client.SetTimeout(30 * time.Second)
	}

	// 处理代理设置
	if !r.enableProxy {
		client.SetProxy("")
		r.logger.Debug().Msg("代理已禁用")
	} else if r.customProxyURL != "" {
		formattedURL, err := FormatAndValidateProxyURL(r.customProxyURL)
		if err != nil {
			r.logger.Warn().Err(err).Str("url", r.customProxyURL).Msg("自定义代理URL无效，将不使用代理")
		} else {
			client.SetProxy(formattedURL)
			r.logger.Debug().Str("proxy", formattedURL).Msg("已配置自定义代理")
		}
	} else if cfg := contexts.GetConfig(ctx); cfg != nil && cfg.Http.Proxy.URL != "" {
		formattedURL, err := FormatAndValidateProxyURL(cfg.Http.Proxy.URL)
		if err != nil {
			r.logger.Warn().Err(err).Str("url", cfg.Http.Proxy.URL).Msg("配置的代理URL无效，将不使用代理")
		} else {
			client.SetProxy(formattedURL)
			r.logger.Debug().Str("proxy", formattedURL).Msg("已配置代理")
		}
	}

	if r.cookieJar != nil {
		client.SetCookieJar(r.cookieJar)
	}

	return client
}

// setupRequest 配置一个resty请求
func (r *request) setupRequest(_ context.Context, req *resty.Request) *resty.Request {
	if r.bodyContent != "" {
		req.SetBody(r.bodyContent)
	}

	if len(r.headers) > 0 {
		req.SetHeaders(r.headers)
	}

	if len(r.queryParams) > 0 {
		req.SetQueryParams(r.queryParams)
	}

	for _, cookie := range r.cookies {
		req.SetCookie(cookie)
	}

	return req
}

// createResponse 创建统一的响应对象
func (r *request) createResponse(resp *resty.Response, err error) (Response, error) {
	if err != nil {
		r.logger.Error().Err(err).
			Str("method", string(r.method)).
			Str("url", r.url).
			Msg("HTTP请求失败")
		return nil, err
	}

	r.logger.Debug().
		Int("status", resp.StatusCode()).
		Int("size", len(resp.String())).
		Str("url", r.url).
		Str("method", string(r.method)).
		Float64("time", resp.Time().Seconds()).
		Msg("HTTP请求成功")

	return &response{
		statusCode: resp.StatusCode(),
		body:       resp.String(),
	}, nil
}

// doWithResty 使用resty实现的请求执行
func (r *request) doWithResty(ctx context.Context) (Response, error) {
	client := r.createRestyClient(ctx)

	if r.retryCount > 0 {
		client.SetRetryCount(r.retryCount)
		if r.retryDelay > 0 {
			client.SetRetryWaitTime(r.retryDelay)
		}
		r.logger.Debug().
			Int("retryCount", r.retryCount).
			Dur("retryDelay", r.retryDelay).
			Msg("已配置重试策略")
	}

	req := client.R().SetContext(ctx)
	req = r.setupRequest(ctx, req)

	r.logger.Debug().
		Str("method", string(r.method)).
		Str("url", r.url).
		Str("backend", string(r.backend)).
		Bool("proxy_enabled", r.enableProxy).
		Msg("执行HTTP请求")

	resp, err := req.Execute(string(r.method), r.url)

	return r.createResponse(resp, err)
}
