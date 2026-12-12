// Package httpx wraps bogdanfinn/tls-client for Chrome-like TLS fingerprints.
package httpx

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	http "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

// Client is a thin wrapper around tls-client with proxy support.
type Client struct {
	inner   tls_client.HttpClient
	proxy   string
	timeout time.Duration
}

// defaultTimeout 是未显式指定超时时的单次 HTTP 请求期限。
const defaultTimeout = 20 * time.Second

// Options configures a new Client.
type Options struct {
	Proxy   string
	Timeout time.Duration
}

// New builds a Chrome-profile tls-client.
func New(opts Options) (*Client, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}
	jar := tls_client.NewCookieJar()
	options := []tls_client.HttpClientOption{
		tls_client.WithTimeoutSeconds(int(opts.Timeout.Seconds())),
		tls_client.WithClientProfile(profiles.Chrome_120),
		tls_client.WithNotFollowRedirects(),
		tls_client.WithCookieJar(jar),
	}
	if opts.Proxy != "" {
		options = append(options, tls_client.WithProxyUrl(opts.Proxy))
	}
	inner, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), options...)
	if err != nil {
		return nil, fmt.Errorf("tls-client: %w", err)
	}
	return &Client{inner: inner, proxy: opts.Proxy, timeout: opts.Timeout}, nil
}

// Do executes a request. The request context controls cancellation through the
// underlying transport (dial, header read and body read all observe ctx.Done()).
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.inner.Do(req)
}

// CloseIdleConnections 关闭底层 transport 持有的空闲连接。
func (c *Client) CloseIdleConnections() {
	c.inner.CloseIdleConnections()
}

// GetWithContext issues a context-aware GET.
func (c *Client) GetWithContext(ctx context.Context, urlStr string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.Do(req)
}

// PostFormWithContext issues a context-aware POST form.
func (c *Client) PostFormWithContext(ctx context.Context, urlStr string, form url.Values, headers map[string]string) (*http.Response, error) {
	body := strings.NewReader(form.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlStr, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.Do(req)
}

// DeleteWithContext issues a context-aware DELETE.
func (c *Client) DeleteWithContext(ctx context.Context, urlStr string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, urlStr, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.Do(req)
}
