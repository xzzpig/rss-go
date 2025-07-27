package client

import (
	"context"
	"net/http"
	"net/url"

	"maps"

	"github.com/Danny-Dasilva/CycleTLS/cycletls"
	"github.com/xzzpig/rss-go/internal/contexts"
)

// createCycleTLSOptions 创建并配置CycleTLS选项
func (r *request) createCycleTLSOptions(ctx context.Context, requestURL string) cycletls.Options {
	options := cycletls.Options{
		Headers: make(map[string]string),
	}

	// 从配置中获取JA3和UserAgent
	if cfg := contexts.GetConfig(ctx); cfg != nil {
		if cfg.Http.CycleTLS.JA3 != "" {
			options.Ja3 = cfg.Http.CycleTLS.JA3
			r.logger.Debug().Str("ja3", options.Ja3).Msg("使用配置的JA3指纹")
		} else {
			options.Ja3 = "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,18-35-65281-45-17513-27-65037-16-10-11-5-13-0-43-23-51,29-23-24,0"
			r.logger.Debug().Str("ja3", options.Ja3).Msg("使用默认JA3指纹")
		}

		if cfg.Http.CycleTLS.UserAgent != "" {
			options.UserAgent = cfg.Http.CycleTLS.UserAgent
			r.logger.Debug().Str("userAgent", options.UserAgent).Msg("使用配置的User-Agent")
		} else {
			options.UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36"
			r.logger.Debug().Str("userAgent", options.UserAgent).Msg("使用默认User-Agent")
		}

		if cfg.Http.Timeout > 0 {
			options.Timeout = int(cfg.Http.Timeout.Seconds())
		}

		if r.enableProxy {
			if r.customProxyURL != "" {
				options.Proxy = r.customProxyURL
				r.logger.Debug().Str("proxy", r.customProxyURL).Msg("已配置自定义代理")
			} else if cfg.Http.Proxy.URL != "" {
				options.Proxy = cfg.Http.Proxy.URL
				r.logger.Debug().Str("proxy", cfg.Http.Proxy.URL).Msg("已配置代理")
			}
		}
	}

	if r.timeoutDuration > 0 {
		options.Timeout = int(r.timeoutDuration.Seconds())
	}

	maps.Copy(options.Headers, r.headers)

	if userAgent, ok := r.headers["User-Agent"]; ok {
		options.UserAgent = userAgent
		r.logger.Debug().Str("userAgent", userAgent).Msg("使用请求设置的User-Agent")
	}

	if r.bodyContent != "" {
		options.Body = r.bodyContent
	}

	if len(r.cookies) > 0 {
		cycleCookies := make([]cycletls.Cookie, 0, len(r.cookies))
		for _, cookie := range r.cookies {
			cycleCookies = append(cycleCookies, convertCycleTLSCookie(cookie))
		}
		options.Cookies = cycleCookies
	}

	// 处理查询参数
	if len(r.queryParams) > 0 {
		parsedURL, err := url.Parse(requestURL)
		if err != nil {
			options.URL = requestURL
			r.logger.Error().Err(err).Str("url", requestURL).Msg("解析URL失败，使用原始URL")
			return options
		}

		q := parsedURL.Query()
		for k, v := range r.queryParams {
			q.Set(k, v)
		}

		parsedURL.RawQuery = q.Encode()
		options.URL = parsedURL.String()
	} else {
		options.URL = requestURL
	}

	return options
}

// doWithCycleTLS 使用CycleTLS实现的请求执行
func (r *request) doWithCycleTLS(ctx context.Context) (Response, error) {
	client := cycletls.Init()
	// 注意：由于CycleTLS在Init不启用工作池时内部通道为nil，
	// 所以这里不调用Close以避免panic
	// 单个请求模式下，不需要显式关闭

	options := r.createCycleTLSOptions(ctx, r.url)
	requestURL := options.URL

	r.logger.Debug().
		Str("method", string(r.method)).
		Str("url", requestURL).
		Str("backend", string(r.backend)).
		Bool("proxy_enabled", r.enableProxy).
		Msg("执行 CycleTLS HTTP请求")

	resp, err := client.Do(requestURL, options, string(r.method))

	if err != nil {
		r.logger.Error().Err(err).
			Str("method", string(r.method)).
			Str("url", requestURL).
			Msg("CycleTLS HTTP请求失败")
		return nil, err
	}

	r.logger.Debug().
		Int("status", resp.Status).
		Int("size", len(resp.Body)).
		Str("url", requestURL).
		Str("method", string(r.method)).
		Msg("CycleTLS HTTP请求成功")

	return &response{
		statusCode: resp.Status,
		body:       resp.Body,
	}, nil
}

func convertCycleTLSCookie(cookie *http.Cookie) cycletls.Cookie {
	return cycletls.Cookie{
		Name:     cookie.Name,
		Value:    cookie.Value,
		Path:     cookie.Path,
		Domain:   cookie.Domain,
		Expires:  cookie.Expires,
		MaxAge:   cookie.MaxAge,
		Secure:   cookie.Secure,
		HTTPOnly: cookie.HttpOnly,
		SameSite: cookie.SameSite,
	}
}
