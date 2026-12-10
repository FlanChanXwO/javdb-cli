package javdb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListsSimpleAddAndRemoveFlow(t *testing.T) {
	inList := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/lists/simple":
			if got := r.URL.Query().Get("movie_id"); got != "ZY5eq" {
				t.Fatalf("movie_id = %q, want ZY5eq", got)
			}
			count := 268
			if inList {
				count = 269
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": 1,
				"data": map[string]any{
					"lists": []map[string]any{{
						"id":           "KP9BO",
						"name":         "default",
						"privacy":      "own",
						"is_default":   true,
						"movies_count": count,
						"has_movie":    inList,
					}},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/lists/KP9BO/movie_actions":
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			if got := r.Form.Get("movie_id"); got != "ZY5eq" {
				t.Fatalf("form movie_id = %q, want ZY5eq", got)
			}
			switch r.Form.Get("name") {
			case "add":
				inList = true
			case "remove":
				inList = false
			default:
				t.Fatalf("unexpected action name = %q", r.Form.Get("name"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": 1, "data": map[string]any{}})
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.String())
		}
	}))
	defer srv.Close()

	client, err := New(WithHost(srv.URL), WithToken("test-token"), WithDeviceUUID("dev-1"))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx := context.Background()

	before, err := client.SimpleLists(ctx, "ZY5eq")
	if err != nil || len(before) != 1 || before[0].HasMovie || before[0].MoviesCount != 268 {
		t.Fatalf("before = %+v, err = %v", before, err)
	}
	if err := client.AddToList(ctx, "KP9BO", "ZY5eq"); err != nil {
		t.Fatalf("AddToList() error = %v", err)
	}
	afterAdd, err := client.SimpleLists(ctx, "ZY5eq")
	if err != nil || len(afterAdd) != 1 || !afterAdd[0].HasMovie || afterAdd[0].MoviesCount != 269 {
		t.Fatalf("afterAdd = %+v, err = %v", afterAdd, err)
	}
	if err := client.RemoveFromList(ctx, "KP9BO", "ZY5eq"); err != nil {
		t.Fatalf("RemoveFromList() error = %v", err)
	}
	afterRemove, err := client.SimpleLists(ctx, "ZY5eq")
	if err != nil || len(afterRemove) != 1 || afterRemove[0].HasMovie || afterRemove[0].MoviesCount != 268 {
		t.Fatalf("afterRemove = %+v, err = %v", afterRemove, err)
	}
	if _, err := client.SimpleLists(ctx, "bad/id"); err == nil {
		t.Fatal("expected invalid movie_id error")
	}
	if err := client.AddToList(ctx, "", "ZY5eq"); err == nil {
		t.Fatal("expected invalid list_id error")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := client.SimpleLists(cancelled, "ZY5eq"); !errors.Is(err, context.Canceled) {
		t.Fatalf("SimpleLists(cancelled) = %v, want context.Canceled", err)
	}
	if err := client.AddToList(cancelled, "KP9BO", "ZY5eq"); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddToList(cancelled) = %v, want context.Canceled", err)
	}
	if err := client.RemoveFromList(cancelled, "KP9BO", "ZY5eq"); !errors.Is(err, context.Canceled) {
		t.Fatalf("RemoveFromList(cancelled) = %v, want context.Canceled", err)
	}
}
