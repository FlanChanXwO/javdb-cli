package javdb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
		{"Search", func() error { _, err := client.Search(ctx, "ABC-123", SearchOptions{}); return err }},
		{"MovieDetail", func() error { _, err := client.MovieDetail(ctx, "m1"); return err }},
		{"MovieMagnets", func() error { _, err := client.MovieMagnets(ctx, "m1"); return err }},
		{"MovieComments", func() error { _, err := client.MovieComments(ctx, "m1", 1, 10); return err }},
		{"ResolveMovieID", func() error { _, err := client.ResolveMovieID(ctx, "ABC-123"); return err }},
		{"EntityMovies", func() error { _, err := client.EntityMovies(ctx, "actor", "a1", EntityMoviesOptions{}); return err }},
		{"EntityDetail", func() error { _, err := client.EntityDetail(ctx, "actor", "a1"); return err }},
		{"ResolveEntity", func() error { _, err := client.ResolveEntity(ctx, "actor", "a1", "censored"); return err }},
		{"AllEntityMovies", func() error {
			_, err := client.AllEntityMovies(ctx, "actor", "a1", EntityMoviesOptions{}, 1)
			return err
		}},
		{"MyLists", func() error { _, err := client.MyLists(ctx, 1, 20, "created"); return err }},
		{"ListInfo", func() error { _, err := client.ListInfo(ctx, "l1"); return err }},
		{"RelatedLists", func() error { _, err := client.RelatedLists(ctx, "m1", 1, 20); return err }},
		{"Browse", func() error { _, err := client.Browse(ctx, BrowseOptions{}); return err }},
		{"RankingsMovies", func() error { _, err := client.RankingsMovies(ctx, "censored", "week"); return err }},
		{"RankingsActors", func() error { _, err := client.RankingsActors(ctx, "week"); return err }},
		{"RankingsPlayback", func() error { _, err := client.RankingsPlayback(ctx, "censored", "week"); return err }},
		{"Top250", func() error { _, err := client.Top250(ctx, "censored", "", 0, 1, 20, false); return err }},
		{"WatchedMovies", func() error { _, err := client.WatchedMovies(ctx); return err }},
		{"WantMovies", func() error { _, err := client.WantMovies(ctx); return err }},
		{"Mark", func() error { _, err := client.Mark(ctx, "m1", "watched", 5, ""); return err }},
		{"Unmark", func() error { _, err := client.Unmark(ctx, "m1"); return err }},
		{"Collected", func() error { _, err := client.Collected(ctx, "actors"); return err }},
		{"RecentViewed", func() error { _, err := client.RecentViewed(ctx); return err }},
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
