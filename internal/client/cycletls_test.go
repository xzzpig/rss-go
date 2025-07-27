package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/xzzpig/rss-go/internal/config"
	"github.com/xzzpig/rss-go/internal/contexts"
)

type mockAppGetter struct {
	cfg *config.Config
}

func (m *mockAppGetter) GetConfig() *config.Config {
	return m.cfg
}

func createCycleTLSTestContext(_ *testing.T) context.Context {
	cfg := &config.Config{}
	cfg.Http.CycleTLS.JA3 = "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,18-35-65281-45-17513-27-65037-16-10-11-5-13-0-43-23-51,29-23-24,0"
	cfg.Http.CycleTLS.UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36"
	cfg.Http.Timeout = 30 * time.Second

	testApp := &mockAppGetter{cfg: cfg}
	ctx := context.Background()
	ctx = contexts.WithApp(ctx, testApp)

	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout}).With().Timestamp().Logger().Level(zerolog.DebugLevel)
	ctx = contexts.WithLogger(ctx, &logger)

	return ctx
}

func TestCycleTLSBasicRequest(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","message":"Test successful"}`))
	}))
	defer ts.Close()

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL(ts.URL)

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode() != 200 {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode())
	}

	expectedBody := `{"status":"ok","message":"Test successful"}`
	if resp.Body() != expectedBody {
		t.Errorf("Expected response body %s, got %s", expectedBody, resp.Body())
	}
}

func TestCycleTLSCustomHeaders(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		customHeader := r.Header.Get("X-Custom-Header")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"received_header":"` + customHeader + `"}`))
	}))
	defer ts.Close()

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL(ts.URL)
	req.Header("X-Custom-Header", "test-value")

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	expectedBody := `{"received_header":"test-value"}`
	if resp.Body() != expectedBody {
		t.Errorf("Expected response body %s, got %s", expectedBody, resp.Body())
	}
}

func TestCycleTLSQueryParams(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		param := r.URL.Query().Get("test_param")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"received_param":"` + param + `"}`))
	}))
	defer ts.Close()

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL(ts.URL)
	req.Query("test_param", "test_value")

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	expectedBody := `{"received_param":"test_value"}`
	if resp.Body() != expectedBody {
		t.Errorf("Expected response body %s, got %s", expectedBody, resp.Body())
	}
}

func TestCycleTLSCookies(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("test_cookie")
		cookieValue := ""
		if err == nil {
			cookieValue = cookie.Value
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"received_cookie":"` + cookieValue + `"}`))
	}))
	defer ts.Close()

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL(ts.URL)
	req.Cookie(&http.Cookie{
		Name:  "test_cookie",
		Value: "test_value",
	})

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	expectedBody := `{"received_cookie":"test_value"}`
	if resp.Body() != expectedBody {
		t.Errorf("Expected response body %s, got %s", expectedBody, resp.Body())
	}
}

func TestCycleTLSPostRequest(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	// 创建一个测试服务器
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// 解析请求体
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		body := string(buf[:n])

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"received_body":"` + body + `"}`))
	}))
	defer ts.Close()

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(POST)
	req.URL(ts.URL)
	req.Header("Content-Type", "application/json")
	req.Body(`{"key":"value"}`)

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if !strings.Contains(resp.Body(), `"received_body"`) ||
		!strings.Contains(resp.Body(), `"key"`) ||
		!strings.Contains(resp.Body(), `"value"`) {
		t.Errorf("Response body should contain request data, got: %s", resp.Body())
	}
}

func TestCycleTLSErrorHandling(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL("https://this-domain-does-not-exist-123456789.xyz")
	req.Timeout(1)

	resp, err := req.Do(ctx)

	if err != nil {
		return
	}

	if resp.StatusCode() < 400 {
		t.Errorf("Expected status code >= 400 for non-existent domain, got %d", resp.StatusCode())
	}
}

func TestCycleTLSExternalRequest(t *testing.T) {
	if os.Getenv("SKIP_EXTERNAL_TESTS") != "" && os.Getenv("ENABLE_EXTERNAL_TESTS") == "" {
		t.Skip("Skipping external request test")
	}

	ctx := createCycleTLSTestContext(t)

	req := newRequest(ctx)
	req.Backend(BackendCycleTLS)
	req.Method(GET)
	req.URL("https://httpbin.org/get")
	req.Query("test", "value")

	resp, err := req.Do(ctx)

	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode() != 200 {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode())
	}

	if !strings.Contains(resp.Body(), `"test": "value"`) {
		t.Errorf("Response body should contain query parameter 'test=value', got: %s", resp.Body())
	}
}
