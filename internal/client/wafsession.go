package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type wafSessionKey int

const (
	wafSessionMapKey wafSessionKey = iota
)

type WAFSession struct {
	Headers map[string]string
	Cookies []*http.Cookie
	Host    string
}

type WAFSessionMap struct {
	sync.RWMutex
	sessions map[string]*WAFSession
}

func NewWAFSessionMap() *WAFSessionMap {
	return &WAFSessionMap{
		sessions: make(map[string]*WAFSession),
	}
}

func WithWAFSessionMap(ctx context.Context, sessionMap *WAFSessionMap) context.Context {
	return context.WithValue(ctx, wafSessionMapKey, sessionMap)
}

func GetWAFSessionMap(ctx context.Context) (*WAFSessionMap, bool) {
	sessionMap, ok := ctx.Value(wafSessionMapKey).(*WAFSessionMap)
	return sessionMap, ok
}

func GetWAFSession(ctx context.Context, host string) *WAFSession {
	if sessionMap, ok := GetWAFSessionMap(ctx); ok {
		sessionMap.RLock()
		defer sessionMap.RUnlock()
		if session, exists := sessionMap.sessions[host]; exists {
			return session
		}
	}
	return nil
}

func SetWAFSession(ctx context.Context, host string, session *WAFSession) {
	if sessionMap, ok := GetWAFSessionMap(ctx); ok {
		sessionMap.Lock()
		defer sessionMap.Unlock()
		sessionMap.sessions[host] = session
	}
}

func (r *request) fetchWAFSession(ctx context.Context, targetURL string) (*WAFSession, error) {

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}
	host := parsedURL.Host

	resp, err := r.requestCFScraper(ctx, targetURL, "waf-session")
	if err != nil {
		return nil, fmt.Errorf("failed to request cf-clearance-scraper service: %w", err)
	}

	var result struct {
		Code    int               `json:"code"`
		Message string            `json:"message,omitempty"`
		Headers map[string]string `json:"headers"`
		Cookies []struct {
			Name         string  `json:"name"`
			Value        string  `json:"value"`
			Domain       string  `json:"domain"`
			Path         string  `json:"path"`
			Expires      float64 `json:"expires"`
			Size         int     `json:"size"`
			HttpOnly     bool    `json:"httpOnly"`
			Secure       bool    `json:"secure"`
			Session      bool    `json:"session"`
			SameSite     string  `json:"sameSite,omitempty"`
			Priority     string  `json:"priority,omitempty"`
			SameParty    bool    `json:"sameParty,omitempty"`
			SourceScheme string  `json:"sourceScheme,omitempty"`
			PartitionKey string  `json:"partitionKey,omitempty"`
		} `json:"cookies"`
	}

	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("failed to parse cf-clearance-scraper response: %w", err)
	}

	if result.Code != 200 {
		return nil, fmt.Errorf("cf-clearance-scraper service returned an error: %s", resp.String())
	}

	cookies := make([]*http.Cookie, 0, len(result.Cookies))
	for _, cookie := range result.Cookies {
		c := &http.Cookie{
			Name:     cookie.Name,
			Value:    cookie.Value,
			Domain:   cookie.Domain,
			Path:     cookie.Path,
			HttpOnly: cookie.HttpOnly,
			Secure:   cookie.Secure,
		}

		if cookie.Expires > 0 {
			c.Expires = time.Unix(int64(cookie.Expires), 0)
		}

		if cookie.SameSite != "" {
			switch cookie.SameSite {
			case "None":
				c.SameSite = http.SameSiteNoneMode
			case "Lax":
				c.SameSite = http.SameSiteLaxMode
			case "Strict":
				c.SameSite = http.SameSiteStrictMode
			}
		}

		cookies = append(cookies, c)
	}

	return &WAFSession{
		Headers: result.Headers,
		Cookies: cookies,
		Host:    host,
	}, nil
}
