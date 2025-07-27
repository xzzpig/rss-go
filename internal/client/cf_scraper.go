package client

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Danny-Dasilva/CycleTLS/cycletls"
	"github.com/go-resty/resty/v2"
	"github.com/xzzpig/rss-go/internal/contexts"
)

// 使用cf-clearance-scraper实现的请求执行，用于绕过Cloudflare保护
func (r *request) doWithCFScraper(ctx context.Context) (Response, error) {
	currentRetry := getRetryCount(ctx)

	if r.retryCount > 0 {
		r.logger.Debug().
			Int("currentRetry", currentRetry).
			Int("maxRetries", r.retryCount).
			Msg("CF-Scraper request retry")
	}

	if currentRetry > r.retryCount {
		return nil, ErrRetryExceeded
	}

	parsedURL, err := url.Parse(r.url)
	if err != nil {
		r.logger.Error().Err(err).Str("url", r.url).Msg("Failed to parse URL")
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}
	host := parsedURL.Host

	// 尝试从上下文中获取WAF会话，如果不存在则创建新的
	session := GetWAFSession(ctx, host)
	if session == nil {
		r.logger.Debug().Str("host", host).Msg("No WAF session found, trying to create a new session")

		newSession, err := r.fetchWAFSession(ctx, r.url)
		if err != nil {
			r.logger.Error().Err(err).Str("host", host).Msg("Failed to get WAF session")

			if r.retryCount > 0 && currentRetry < r.retryCount {
				r.logger.Info().
					Int("currentRetry", currentRetry+1).
					Int("maxRetries", r.retryCount).
					Dur("delay", r.retryDelay).
					Msg("Retrying to get WAF session")

				if r.retryDelay > 0 {
					time.Sleep(r.retryDelay)
				}

				newCtx := withRetryCount(ctx, currentRetry+1)
				return r.doWithCFScraper(newCtx)
			}

			return nil, fmt.Errorf("failed to get WAF session for host %s: %w", host, err)
		}

		SetWAFSession(ctx, host, newSession)
		session = newSession

		r.logger.Debug().Str("host", host).Msg("New WAF session created and saved")
	}

	client := cycletls.Init()
	options := r.createCycleTLSOptions(ctx, r.url)

	// 应用会话中的请求头
	if session.Headers != nil {
		for key, value := range session.Headers {
			if strings.ToLower(key) != "cookie" {
				options.Headers[key] = value
			}
		}
	}

	// 设置会话cookies
	if len(session.Cookies) > 0 {
		cycleCookies := make([]cycletls.Cookie, 0, len(session.Cookies))
		for _, cookie := range session.Cookies {
			cycleCookies = append(cycleCookies, convertCycleTLSCookie(cookie))
		}

		if len(options.Cookies) > 0 {
			options.Cookies = append(options.Cookies, cycleCookies...)
		} else {
			options.Cookies = cycleCookies
		}
	}

	userAgent, ok := options.Headers["user-agent"]
	if ok {
		options.UserAgent = userAgent
		r.logger.Debug().Str("userAgent", userAgent).Msg("Using User-Agent from request settings")
	}

	r.logger.Debug().
		Str("method", string(r.method)).
		Str("url", r.url).
		Str("backend", string(r.backend)).
		Bool("proxy_enabled", r.enableProxy).
		Msg("Executing HTTP request (using CF-Scraper+CycleTLS backend)")

	resp, err := client.Do(r.url, options, string(r.method))
	if err != nil {
		r.logger.Error().Err(err).
			Str("method", string(r.method)).
			Str("url", r.url).
			Msg("HTTP request failed")

		if r.retryCount > 0 && currentRetry < r.retryCount {
			r.logger.Info().
				Int("currentRetry", currentRetry+1).
				Int("maxRetries", r.retryCount).
				Dur("delay", r.retryDelay).
				Msg("HTTP request failed, retrying")

			if r.retryDelay > 0 {
				time.Sleep(r.retryDelay)
			}

			newCtx := withRetryCount(ctx, currentRetry+1)
			return r.doWithCFScraper(newCtx)
		}

		return nil, err
	}

	// 检查响应是否仍需绕过Cloudflare
	if isCloudflareBlocked(&response{
		statusCode: resp.Status,
		body:       resp.Body,
	}) {
		r.logger.Warn().
			Str("url", r.url).
			Msg("Cloudflare protection detected, WAF session may have expired, trying to get a new one")

		newSession, err := r.fetchWAFSession(ctx, r.url)
		if err != nil {
			r.logger.Error().Err(err).Str("host", host).Msg("Failed to update WAF session")

			if r.retryCount > 0 && currentRetry < r.retryCount {
				r.logger.Info().
					Int("currentRetry", currentRetry+1).
					Int("maxRetries", r.retryCount).
					Dur("delay", r.retryDelay).
					Msg("Failed to update WAF session, retrying")

				if r.retryDelay > 0 {
					time.Sleep(r.retryDelay)
				}

				newCtx := withRetryCount(ctx, currentRetry+1)
				return r.doWithCFScraper(newCtx)
			}

			return nil, fmt.Errorf("failed to update WAF session for host %s: %w", host, err)
		}

		SetWAFSession(ctx, host, newSession)
		r.logger.Debug().Str("host", host).Msg("WAF session updated, retrying request")

		return r.doWithCFScraper(withRetryCount(ctx, currentRetry+1))
	}

	return &response{
		statusCode: resp.Status,
		body:       resp.Body,
	}, nil
}

func (r *request) requestCFScraper(ctx context.Context, targetURL, mode string) (*resty.Response, error) {
	cfg := contexts.GetConfig(ctx)
	if cfg == nil {
		return nil, fmt.Errorf("unable to get configuration")
	}

	apiURL := cfg.Http.CFScraper.APIURL
	timeout := cfg.Http.CFScraper.Timeout

	if apiURL == "" {
		return nil, fmt.Errorf("cf-clearance-scraper service API URL not configured")
	}

	client := resty.New()
	client.SetTimeout(timeout)

	apiURL = strings.TrimRight(apiURL, "/")

	requestBody := map[string]any{
		"url":  targetURL,
		"mode": mode,
	}

	// 处理代理配置
	proxyUrl := ""
	if cfg.Http.Proxy.URL != "" {
		proxyUrl = cfg.Http.Proxy.URL
	}
	if r.customProxyURL != "" {
		proxyUrl = r.customProxyURL
	}
	if proxyUrl != "" {
		proxyURL, err := url.Parse(proxyUrl)
		if err == nil && proxyURL.Host != "" {
			proxyConfig := map[string]interface{}{
				"host": proxyURL.Hostname(),
			}

			if proxyURL.Port() != "" {
				if port, err := strconv.Atoi(proxyURL.Port()); err == nil {
					proxyConfig["port"] = port
				}
			}

			if proxyURL.User != nil {
				proxyConfig["username"] = proxyURL.User.Username()
				if password, ok := proxyURL.User.Password(); ok {
					proxyConfig["password"] = password
				}
			}

			requestBody["proxy"] = proxyConfig
		}
	}

	return client.R().
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		Post(apiURL)
}
