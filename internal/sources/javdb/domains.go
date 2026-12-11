package javdb

import (
	"github.com/FlanChanXwO/javdb-cli/sdk/auth"
	"github.com/FlanChanXwO/javdb-cli/sdk/imagesearch"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/library"
	"github.com/FlanChanXwO/javdb-cli/sdk/list"
	"github.com/FlanChanXwO/javdb-cli/sdk/media"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
	"github.com/FlanChanXwO/javdb-cli/sdk/ranking"
	"github.com/FlanChanXwO/javdb-cli/sdk/routing"
	"github.com/FlanChanXwO/javdb-cli/sdk/tag"
)

// moviesDomain 以共享源客户端实现Movies领域。
type moviesDomain struct{ c *Client }

// Movies 返回Movies领域能力。
func (c *Client) Movies() movie.Service { return moviesDomain{c: c} }

// entitiesDomain 以共享源客户端实现Entities领域。
type entitiesDomain struct{ c *Client }

// Entities 返回Entities领域能力。
func (c *Client) Entities() native.Entities { return entitiesDomain{c: c} }

// listsDomain 以共享源客户端实现Lists领域。
type listsDomain struct{ c *Client }

// Lists 返回Lists领域能力。
func (c *Client) Lists() list.Service { return listsDomain{c: c} }

// libraryDomain 以共享源客户端实现Library领域。
type libraryDomain struct{ c *Client }

// Library 返回Library领域能力。
func (c *Client) Library() library.Service { return libraryDomain{c: c} }

// tagsDomain 以共享源客户端实现Tags领域。
type tagsDomain struct{ c *Client }

// Tags 返回Tags领域能力。
func (c *Client) Tags() tag.Reader { return tagsDomain{c: c} }

// rankingsDomain 以共享源客户端实现Rankings领域。
type rankingsDomain struct{ c *Client }

// Rankings 返回Rankings领域能力。
func (c *Client) Rankings() ranking.Service { return rankingsDomain{c: c} }

// authDomain 以共享源客户端实现Auth领域。
type authDomain struct{ c *Client }

// Auth 返回Auth领域能力。
func (c *Client) Auth() auth.Service { return authDomain{c: c} }

// mediaDomain 以共享源客户端实现Media领域。
type mediaDomain struct{ c *Client }

// Media 返回Media领域能力。
func (c *Client) Media() media.Service { return mediaDomain{c: c} }

// imageSearchDomain 以共享源客户端实现ImageSearch领域。
type imageSearchDomain struct{ c *Client }

// ImageSearch 返回ImageSearch领域能力。
func (c *Client) ImageSearch() imagesearch.Service { return imageSearchDomain{c: c} }

// routingDomain 使用独立探测请求执行显式线路选择。
type routingDomain struct{}

// Routing 返回线路发现与探测能力。
func (c *Client) Routing() routing.Service { return routingDomain{} }
