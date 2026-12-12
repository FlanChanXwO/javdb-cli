// Package appapi 组合 JavDB 的共享 transport 与具体端点。
package appapi

import (
	transport "github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/auth"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/lists"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/movie"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/rankings"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/search"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/endpoint/user"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/internal/media"
)

// Client 显式持有一个共享 transport 和各具体端点。
type Client struct {
	Transport *transport.Client
	Auth      *auth.Endpoint
	Browse    *browse.Endpoint
	Entity    *entity.Endpoint
	Lists     *lists.Endpoint
	Movie     *movie.Endpoint
	Rankings  *rankings.Endpoint
	Search    *search.Endpoint
	User      *user.Endpoint
	Media     *media.MediaEndpoint
}

// New 构造共享传输并注入有状态端点。
func New(opts model.Options) (*Client, error) {
	t, err := transport.New(opts)
	if err != nil {
		return nil, err
	}
	b := browse.New(t)
	s := search.New(t)
	m := movie.New(t, s)
	return &Client{
		Transport: t,
		Auth:      auth.New(t),
		Browse:    b,
		Entity:    entity.New(t, s),
		Lists:     lists.New(t),
		Movie:     m,
		Rankings:  rankings.New(t),
		Search:    s,
		User:      user.New(t, m),
		Media:     media.NewMedia(t.FetchMedia),
	}, nil
}
