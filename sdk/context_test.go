package javdb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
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
			_, err := client.SearchMovies(ctx, sdkmovie.SearchRequest{Keyword: "ABC-123"})
			return err
		}},
		{"MovieDetail", func() error { _, err := client.GetMovie(ctx, "m1"); return err }},
		{"MovieMagnets", func() error { _, err := client.ListMovieMagnets(ctx, "m1"); return err }},
		{"MovieComments", func() error {
			_, err := client.ListMovieReviews(ctx, "m1", sdkmovie.ReviewsRequest{Page: 1})
			return err
		}},
		{"ResolveMovieID", func() error { _, err := client.ResolveMovieNumber(ctx, "ABC-123"); return err }},
		{"EntityMovies", func() error {
			_, err := client.ListEntityMovies(ctx, "actor", "a1", javdbapi.EntityMoviesQuery{})
			return err
		}},
		{"EntityDetail", func() error { _, err := client.GetEntity(ctx, "actor", "a1"); return err }},
		{"ResolveEntity", func() error { _, err := client.ResolveEntity(ctx, "actor", "a1", "censored"); return err }},
		{"AllEntityMovies", func() error {
			_, err := client.AllEntityMovies(ctx, "actor", "a1", javdbapi.EntityMoviesQuery{}, 1)
			return err
		}},
		{"MyLists", func() error { _, err := client.ListMyLists(ctx, 1, 20, "created"); return err }},
		{"ListInfo", func() error { _, err := client.GetList(ctx, "l1"); return err }},
		{"RelatedLists", func() error { _, err := client.ListRelatedLists(ctx, "m1", 1, 20); return err }},
		{"Browse", func() error { _, err := client.Browse(ctx, javdbapi.BrowseQuery{}); return err }},
		{"SelectRoute", func() error {
			_, err := client.SelectHost(ctx, routing.SelectOptions{PreferredHost: srv.URL})
			return err
		}},
		{"RankingsMovies", func() error { _, err := client.ListMovieRankings(ctx, "censored", "week"); return err }},
		{"RankingsActors", func() error { _, err := client.ListActorRankings(ctx, "week"); return err }},
		{"RankingsPlayback", func() error { _, err := client.ListPlaybackRankings(ctx, "censored", "week"); return err }},
		{"Top250", func() error {
			_, err := client.Top250(ctx, sdkranking.Top250Request{Zone: "censored", Page: 1, Limit: 20})
			return err
		}},
		{"WatchedMovies", func() error { _, err := client.AllWatched(ctx); return err }},
		{"WantMovies", func() error { _, err := client.AllWantToWatch(ctx); return err }},
		{"Mark", func() error {
			_, err := client.UpdateLibraryEntry(ctx, "m1", sdklibrary.UpdateRequest{Status: "watched", Score: 5})
			return err
		}},
		{"Unmark", func() error { _, err := client.RemoveLibraryEntry(ctx, "m1"); return err }},
		{"Collected", func() error { _, err := client.AllCollected(ctx, "actors"); return err }},
		{"RecentViewed", func() error { _, err := client.ListRecentMovies(ctx); return err }},
		{"ResolveUserID", func() error { _, _, err := client.ResolveUserID(ctx); return err }},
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
