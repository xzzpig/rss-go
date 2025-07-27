package client

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// FormatAndValidateProxyURL 验证并格式化代理URL
func FormatAndValidateProxyURL(proxyURL string) (string, error) {
	if proxyURL == "" {
		return "", nil
	}

	if !strings.Contains(proxyURL, "://") {
		proxyURL = "http://" + proxyURL
	}

	u, err := url.Parse(proxyURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse proxy URL: %w", err)
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" && scheme != "socks5" {
		return "", fmt.Errorf("unsupported proxy type: %s, supported types: http, https, socks5", scheme)
	}

	if u.Host == "" {
		return "", fmt.Errorf("proxy URL missing host information")
	}

	return u.String(), nil
}

// getRetryCount 从上下文中获取当前重试次数
func getRetryCount(ctx context.Context) int {
	count, ok := ctx.Value(RetryCountKey).(int)
	if !ok {
		return 0
	}
	return count
}

// withRetryCount 向上下文中添加重试次数
func withRetryCount(ctx context.Context, count int) context.Context {
	return context.WithValue(ctx, RetryCountKey, count)
}

// 检查响应是否被Cloudflare阻止
func isCloudflareBlocked(resp Response) bool {
	if resp == nil {
		return false
	}

	body := resp.Body()
	status := resp.StatusCode()

	if status == 403 || status == 429 || status == 503 {
		if strings.Contains(body, "cf-browser-verification") ||
			strings.Contains(body, "cf_captcha_kind") ||
			strings.Contains(body, "cf-please-wait") ||
			strings.Contains(body, "security check") ||
			strings.Contains(body, "attention required") ||
			strings.Contains(body, "Just a moment") ||
			strings.Contains(body, "challenge clearance") ||
			strings.Contains(body, "DDoS protection by Cloudflare") ||
			strings.Contains(body, "ray ID") ||
			strings.Contains(body, "cloudflare") {
			return true
		}
	}

	return false
}
