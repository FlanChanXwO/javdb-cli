// Package javdb constructs a JavDB client with typed domain capabilities.
// New performs no network requests. Authentication and native requests share one transport.
package javdb

import (
	"net/http"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/common/proxyutil"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	sdkdevice "github.com/FlanChanXwO/javdb-cli/sdk/device"
	"github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
)

// HostMirror selects the default JavDB mirror.
const HostMirror = "mirror"

// HostMain selects the main JavDB site.
const HostMain = "main"

// Client provides access to the JavDB API.
type Client struct {
	api   *appapi.Client
	proxy string

	imageSearch      imagesearch.Options
	imageSearchHTTP  *http.Client
	imageSearchOnce  sync.Once
	imageSearchError error
}

// Option configures a client before construction.
type Option func(*options)

// options holds client and image search settings.
type options struct {
	Host         string
	Token        string
	Proxy        string
	DeviceUUID   string
	DeviceStore  sdkdevice.Store
	DeviceID     string
	DeviceSecret string
	Timeout      time.Duration
	Language     string
	ImageSearch  imagesearch.Options
}

// New creates a client without performing network requests.
func New(opts ...Option) (*Client, error) {
	o := options{Host: HostMirror, Language: "en"}
	for _, option := range opts {
		option(&o)
	}
	base := o.Host
	if u, ok := settings.HostURLs[o.Host]; ok {
		base = u
	}
	api, err := appapi.New(model.Options{
		Host: base, Token: o.Token, DeviceUUID: o.DeviceUUID, Proxy: o.Proxy, Timeout: o.Timeout, Language: o.Language,
		DeviceStore: o.DeviceStore, DeviceID: o.DeviceID, DeviceSecret: o.DeviceSecret,
	})
	if err != nil {
		return nil, err
	}
	return &Client{api: api, proxy: o.Proxy, imageSearch: o.ImageSearch}, nil
}

// imageSearchHTTPClient lazily applies the same proxy to uploads and image URLs.
func (c *Client) imageSearchHTTPClient() (*http.Client, error) {
	c.imageSearchOnce.Do(func() {
		if c.proxy == "" {
			c.imageSearchHTTP = http.DefaultClient
			return
		}
		transport, err := proxyutil.Transport(c.proxy)
		if err != nil {
			c.imageSearchError = err
			return
		}
		if transport == nil {
			c.imageSearchHTTP = http.DefaultClient
			return
		}
		c.imageSearchHTTP = &http.Client{Transport: transport}
	})
	return c.imageSearchHTTP, c.imageSearchError
}

// WithHost sets Host for this client.
func WithHost(value string) Option { return func(o *options) { o.Host = value } }

// WithToken sets Token for this client.
func WithToken(value string) Option { return func(o *options) { o.Token = value } }

// WithProxy sets Proxy for this client.
func WithProxy(value string) Option { return func(o *options) { o.Proxy = value } }

// WithDeviceUUID sets DeviceUUID for this client.
func WithDeviceUUID(value string) Option { return func(o *options) { o.DeviceUUID = value } }

// WithDeviceStore configures persistent storage for registered device credentials.
// Without a store the client registers once and keeps the credentials in memory.
func WithDeviceStore(store sdkdevice.Store) Option {
	return func(o *options) { o.DeviceStore = store }
}

// WithDeviceCredentials supplies an already registered device identity and secret.
// Supplied credentials skip store loading and registration; DeviceExpired still re-registers.
func WithDeviceCredentials(credentials sdkdevice.Credentials) Option {
	return func(o *options) {
		o.DeviceID = credentials.DeviceID
		o.DeviceSecret = credentials.DeviceSecret
	}
}

// WithLanguage sets the API response language.
func WithLanguage(value string) Option { return func(o *options) { o.Language = value } }

// WithTimeout sets Timeout for this client.
func WithTimeout(value time.Duration) Option { return func(o *options) { o.Timeout = value } }

// WithImageSearch configures image-search uploads and caching.
func WithImageSearch(value imagesearch.Options) Option {
	return func(o *options) { o.ImageSearch = value }
}
