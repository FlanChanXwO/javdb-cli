package javdb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	sdklibrary "github.com/FlanChanXwO/javdb-cli/sdk/library"
	sdkmovie "github.com/FlanChanXwO/javdb-cli/sdk/movie"
	sdkranking "github.com/FlanChanXwO/javdb-cli/sdk/ranking"
	"github.com/FlanChanXwO/javdb-cli/sdk/routing"
)

func TestClientMethodsPropagateContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected network call to %s with cancelled context", r.URL.Path)
	}))
	defer srv.Close()

	client, err := New(WithHost(srv.URL), WithToken("test-token"), WithDeviceUUID("dev-1"))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	checks := []struct {
		name string
		call func() error
	}{
		{"Search", func() error {
			_, err := client.Movies().Search(ctx, sdkmovie.SearchRequest{Keyword: "ABC-123"})
			return err
		}},
		{"MovieDetail", func() error { _, err := client.Movies().Get(ctx, "m1"); return err }},
		{"MovieMagnets", func() error { _, err := client.Movies().ListMagnets(ctx, "m1"); return err }},
		{"MovieComments", func() error {
			_, err := client.Movies().ListReviews(ctx, "m1", sdkmovie.ReviewsRequest{Page: 1})
			return err
		}},
		{"ResolveMovieID", func() error { _, err := client.Movies().ResolveNumber(ctx, "ABC-123"); return err }},
		{"EntityMovies", func() error {
			_, err := client.Entities().ListMovies(ctx, "actor", "a1", native.EntityMoviesQuery{})
			return err
		}},
		{"EntityDetail", func() error { _, err := client.Entities().Get(ctx, "actor", "a1"); return err }},
		{"ResolveEntity", func() error { _, err := client.Entities().Resolve(ctx, "actor", "a1", "censored"); return err }},
		{"AllEntityMovies", func() error {
			_, err := client.Entities().AllMovies(ctx, "actor", "a1", native.EntityMoviesQuery{}, 1)
			return err
		}},
		{"MyLists", func() error { _, err := client.Lists().ListMine(ctx, 1, 20, "created"); return err }},
		{"ListInfo", func() error { _, err := client.Lists().Get(ctx, "l1"); return err }},
		{"RelatedLists", func() error { _, err := client.Lists().ListRelated(ctx, "m1", 1, 20); return err }},
		{"Browse", func() error { _, err := client.JavDB().Browse(ctx, native.BrowseQuery{}); return err }},
		{"SelectRoute", func() error {
			_, err := client.Routing().Select(ctx, routing.SelectOptions{PreferredHost: srv.URL})
			return err
		}},
		{"RankingsMovies", func() error { _, err := client.Rankings().ListMovies(ctx, "censored", "week"); return err }},
		{"RankingsActors", func() error { _, err := client.Rankings().ListActors(ctx, "week"); return err }},
		{"RankingsPlayback", func() error { _, err := client.Rankings().ListPlaybackMovies(ctx, "censored", "week"); return err }},
		{"Top250", func() error {
			_, err := client.Rankings().Top250(ctx, sdkranking.Top250Request{Zone: "censored", Page: 1, Limit: 20})
			return err
		}},
		{"WatchedMovies", func() error { _, err := client.Library().AllWatched(ctx); return err }},
		{"WantMovies", func() error { _, err := client.Library().AllWantToWatch(ctx); return err }},
		{"Mark", func() error {
			_, err := client.Library().UpdateEntry(ctx, "m1", sdklibrary.UpdateRequest{Status: "watched", Score: 5})
			return err
		}},
		{"Unmark", func() error { _, err := client.Library().RemoveEntry(ctx, "m1"); return err }},
		{"Collected", func() error { _, err := client.Library().AllCollected(ctx, "actors"); return err }},
		{"RecentViewed", func() error { _, err := client.Library().ListRecent(ctx); return err }},
		{"ResolveUserID", func() error { _, _, err := client.Auth().ResolveUserID(ctx); return err }},
	}

	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("%s() error = %v, want context.Canceled", tc.name, err)
			}
		})
	}
}
