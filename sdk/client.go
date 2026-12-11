// Package javdb constructs a JavDB client with typed domain capabilities.
// New performs no network requests. Authentication and native requests share one transport.
package javdb

import (
	"time"

	source "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb"
	auth "github.com/FlanChanXwO/javdb-cli/sdk/auth"
	imagesearch "github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	library "github.com/FlanChanXwO/javdb-cli/sdk/library"
	list "github.com/FlanChanXwO/javdb-cli/sdk/list"
	media "github.com/FlanChanXwO/javdb-cli/sdk/media"
	movie "github.com/FlanChanXwO/javdb-cli/sdk/movie"
	ranking "github.com/FlanChanXwO/javdb-cli/sdk/ranking"
	routing "github.com/FlanChanXwO/javdb-cli/sdk/routing"
	tag "github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// HostMirror selects the default JavDB mirror.
const HostMirror = "mirror"

// HostMain selects the main JavDB site.
const HostMain = "main"

// Client provides domain capabilities backed by one in-process JavDB source.
type Client struct{ source *source.Client }

// Option configures a client before construction.
type Option func(*options)

// options holds construction settings before a source exists.
type options struct{ source source.Options }

// New constructs the SDK without fetching routes, credentials or remote data.
//
// client, err := javdb.New(javdb.WithHost(javdb.HostMirror))
func New(opts ...Option) (*Client, error) {
	cfg := options{source: source.Options{Host: HostMirror, Timeout: 20 * time.Second, Lang: "en"}}
	for _, option := range opts {
		option(&cfg)
	}
	s, err := source.New(cfg.source)
	if err != nil {
		return nil, err
	}
	return &Client{source: s}, nil
}

// Movies returns the movie capability sharing this client's state.
func (c *Client) Movies() movie.Service { return c.source.Movies() }

// Entities returns the entity capability sharing this client's state.
func (c *Client) Entities() native.Entities { return c.source.Entities() }

// Lists returns the list capability sharing this client's state.
func (c *Client) Lists() list.Service { return c.source.Lists() }

// Library returns the library capability sharing this client's state.
func (c *Client) Library() library.Service { return c.source.Library() }

// Tags returns the tag capability sharing this client's state.
func (c *Client) Tags() tag.Reader { return c.source.Tags() }

// Rankings returns the ranking capability sharing this client's state.
func (c *Client) Rankings() ranking.Service { return c.source.Rankings() }

// Auth returns the auth capability sharing this client's state.
func (c *Client) Auth() auth.Service { return c.source.Auth() }

// Media returns the media capability sharing this client's state.
func (c *Client) Media() media.Service { return c.source.Media() }

// ImageSearch returns the imagesearch capability sharing this client's state.
func (c *Client) ImageSearch() imagesearch.Service { return c.source.ImageSearch() }

// Routing returns the routing capability sharing this client's state.
func (c *Client) Routing() routing.Service { return c.source.Routing() }

// JavDB returns the javdb capability sharing this client's state.
func (c *Client) JavDB() native.Client { return c.source }

// WithHost sets Host before constructing the source.
func WithHost(value string) Option { return func(o *options) { o.source.Host = value } }

// WithToken sets Token before constructing the source.
func WithToken(value string) Option { return func(o *options) { o.source.Token = value } }

// WithProxy sets Proxy before constructing the source.
func WithProxy(value string) Option { return func(o *options) { o.source.Proxy = value } }

// WithDeviceUUID sets DeviceUUID before constructing the source.
func WithDeviceUUID(value string) Option { return func(o *options) { o.source.DeviceUUID = value } }

// WithLang sets Lang before constructing the source.
func WithLang(value string) Option { return func(o *options) { o.source.Lang = value } }

// WithTimeout sets Timeout before constructing the source.
func WithTimeout(value time.Duration) Option { return func(o *options) { o.source.Timeout = value } }

// WithReverseSearch sets ReverseSearch before constructing the source.
func WithReverseSearch(value imagesearch.ReverseSearchOptions) Option {
	return func(o *options) { o.source.ReverseSearch = value }
}
