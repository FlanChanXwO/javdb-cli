// Package javdb is the public Go SDK for the JavDB app JSON API.
package javdb

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/common/proxyutil"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/auth"
)

// Host constants.
const (
	HostMirror = settings.HostMirror
	HostMain   = settings.HostMain
)

// Client is a concrete app-API client.
type Client struct {
	api *appapi.Client
	// proxy 是 WithProxy 的原始值，用于惰性装配反搜 HTTP client。
	proxy string

	reverseSearch ReverseSearchOptions
	reverseHTTP   *http.Client
	reverseOnce   sync.Once
	reverseErr    error
}

// Option configures New.
type Option func(*options)

type options struct {
	host          string
	token         string
	proxy         string
	deviceUUID    string
	timeout       time.Duration
	lang          string
	reverseSearch ReverseSearchOptions
}

// WithHost sets logical host (mirror|main) or absolute base URL.
func WithHost(host string) Option {
	return func(o *options) { o.host = host }
}

// WithToken sets the bearer token.
func WithToken(token string) Option {
	return func(o *options) { o.token = token }
}

// WithProxy sets an HTTP(S) proxy URL.
func WithProxy(proxy string) Option {
	return func(o *options) { o.proxy = proxy }
}

// WithDeviceUUID sets the app device_uuid public param.
func WithDeviceUUID(id string) Option {
	return func(o *options) { o.deviceUUID = id }
}

// WithTimeout sets request timeout.
func WithTimeout(d time.Duration) Option {
	return func(o *options) { o.timeout = d }
}

// WithLang sets Accept-Language / app lang.
func WithLang(lang string) Option {
	return func(o *options) { o.lang = lang }
}

// New builds a Client.
func New(opts ...Option) (*Client, error) {
	o := options{
		host:    HostMirror,
		timeout: 20 * time.Second,
		lang:    "en",
	}
	for _, fn := range opts {
		fn(&o)
	}
	base := o.host
	if u, ok := settings.HostURLs[o.host]; ok {
		base = u
	}
	api, err := appapi.New(appapi.Options{
		Host:       base,
		Token:      o.token,
		DeviceUUID: o.deviceUUID,
		Proxy:      o.proxy,
		Timeout:    o.timeout,
		Lang:       o.lang,
	})
	if err != nil {
		return nil, err
	}
	return &Client{api: api, proxy: o.proxy, reverseSearch: o.reverseSearch}, nil
}

// reverseHTTPClient 装配反搜 HTTP client；WithProxy 的最终代理同时用于图片
// URL、provider 与 JavDB 请求。构建是惰性的，New 保持无网络。
// transport 使用 httpx（tls-client），与 JavDB transport 一样支持 CLI 接受的
// http/https/socks4/socks4a/socks5/socks5h 全部代理 scheme；该 client 只供
// SDK 内部使用，不通过公开方法暴露。
func (c *Client) reverseHTTPClient() (*http.Client, error) {
	c.reverseOnce.Do(func() {
		if c.proxy == "" {
			c.reverseHTTP = http.DefaultClient
			return
		}
		transport, err := proxyutil.Transport(c.proxy)
		if err != nil {
			c.reverseErr = err
			return
		}
		if transport == nil {
			c.reverseHTTP = http.DefaultClient
			return
		}
		c.reverseHTTP = &http.Client{Transport: transport}
	})
	return c.reverseHTTP, c.reverseErr
}

// Token returns the current bearer token.
func (c *Client) Token() string { return c.api.Token() }

// SetToken updates the bearer token.
func (c *Client) SetToken(token string) { c.api.SetToken(token) }

// LoadOrCreateDeviceUUID loads the stable device identifier at path or creates
// one when the file is absent. CLI callers use it before constructing a client;
// SDK callers may use it when they need the same identifier across processes.
func LoadOrCreateDeviceUUID(path string) (string, error) {
	return appapi.LoadOrCreateDeviceUUID(path)
}

// Login authenticates and stores the token on the client.
func (c *Client) Login(ctx context.Context, username, password string) (string, error) {
	return c.api.LoginContext(ctx, username, password)
}

// ResolveUserID returns the numeric user id (and optional display name) for the current token.
func (c *Client) ResolveUserID(ctx context.Context) (userID int64, username string, err error) {
	return auth.ResolveUserIDContext(appapi.GetCapabilities(c.api).Auth, ctx, "")
}

// API 为兼容旧调用方返回底层 adapter。该返回值不是稳定的外部 SDK 契约；新代码应优先使用 typed 方法。
// Deprecated: use the documented Client methods instead.
func (c *Client) API() *appapi.Client { return c.api }

// CheckAuth verifies the current token with the server without refreshing or persisting it.
func (c *Client) CheckAuth(ctx context.Context) error { return c.api.CheckAuthContext(ctx) }
