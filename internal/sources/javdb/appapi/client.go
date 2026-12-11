// Package appapi 组合 JavDB 的共享 transport 与具体端点。
package appapi

import (
	"github.com/FlanChanXwO/javdb-cli/internal/media"
	transport "github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/client"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/auth"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/browse"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/entity"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/lists"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/movie"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/rankings"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/search"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/user"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
)

// Client 显式持有一个共享 transport 和各具体端点。
type Client struct {
	Transport *transport.Client
	Auth      *auth.AuthEndpoint
	Browse    *browse.BrowseEndpoint
	Entity    *entity.EntityEndpoint
	Lists     *lists.ListsEndpoint
	Movie     *movie.MovieEndpoint
	Rankings  *rankings.RankingsEndpoint
	Search    *search.SearchEndpoint
	User      *user.UserEndpoint
	Media     *media.MediaEndpoint
}

// New 构造共享传输并注入有状态端点。
func New(opts model.Options) (*Client, error) {
	t, err := transport.New(opts)
	if err != nil {
		return nil, err
	}
	b := browse.NewBrowse(t)
	s := search.NewSearch(t)
	m := movie.NewMovie(t, s)
	return &Client{
		Transport: t,
		Auth:      auth.NewAuth(t),
		Browse:    b,
		Entity:    entity.NewEntity(t, s),
		Lists:     lists.NewLists(t),
		Movie:     m,
		Rankings:  rankings.NewRankings(t),
		Search:    s,
		User:      user.NewUser(t, m),
		Media:     media.NewMedia(t.FetchMedia),
	}, nil
}
