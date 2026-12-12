package javdb_test

import (
	"context"
	"fmt"
	"github.com/FlanChanXwO/javdb-cli/sdk"

	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

func ExampleClient_SearchMovies() {
	client, err := javdb.New(javdb.WithHost(javdb.HostMirror))
	if err != nil {
		panic(err)
	}
	page, err := client.SearchMovies(context.Background(), movie.SearchRequest{
		Keyword: "ABC-123", Page: 1,
	})
	if err != nil {
		panic(err)
	}
	for _, item := range page.Items {
		fmt.Println(item.ID, item.Number, item.Title)
	}
}
