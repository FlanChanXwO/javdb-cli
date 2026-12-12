// Package javdb 实现 JavDB 源的领域适配器、共享认证状态和协议传输。
package javdb

import (
	"net/http"
	"sync"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/common/proxyutil"
	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// Client 持有唯一的来源 transport、认证状态与反搜传输。
type Client struct {
	native.Client
	api *appapi.Client
	// proxy 是 WithProxy 的原始值，用于惰性装配反搜 HTTP client。
	proxy string

	imageSearch      imagesearch.Options
	imageSearchHTTP  *http.Client
	imageSearchOnce  sync.Once
	imageSearchError error
}

// Options 配置同进程 JavDB 源及其反搜传输。
type Options struct {
	Host        string
	Token       string
	Proxy       string
	DeviceUUID  string
	Timeout     time.Duration
	Language    string
	ImageSearch imagesearch.Options
}

// New 构造共享 transport，不发起网络请求。
func New(o Options) (*Client, error) {
	base := o.Host
	if u, ok := settings.HostURLs[o.Host]; ok {
		base = u
	}
	api, err := appapi.New(model.Options{Host: base, Token: o.Token, DeviceUUID: o.DeviceUUID, Proxy: o.Proxy, Timeout: o.Timeout, Language: o.Language})
	if err != nil {
		return nil, err
	}
	return &Client{api: api, proxy: o.Proxy, imageSearch: o.ImageSearch}, nil
}

// imageSearchHTTPClient 装配反搜 HTTP client；WithProxy 的最终代理同时用于图片
// URL、provider 与 JavDB 请求。构建是惰性的，New 保持无网络。
// transport 使用 httpx（tls-client），与 JavDB transport 一样支持 CLI 接受的
// http/https/socks4/socks4a/socks5/socks5h 全部代理 scheme；该 client 只供
// SDK 内部使用，不通过公开方法暴露。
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
