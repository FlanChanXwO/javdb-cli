package javdb_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/sdk"
	"github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
	"github.com/FlanChanXwO/javdb-cli/sdk/library"
	"github.com/FlanChanXwO/javdb-cli/sdk/movie"
)

// TestDomainsShareNativeTransport exercises construction, typed domains, raw failures and account writes.
func TestDomainsShareNativeTransport(t *testing.T) {
	const success = "{\n\"success\":1,\"data\":{\"movie\":{\"id\":\"source-id\",\"number\":\"ABC-123\",\"title\":\"Fixture\",\"duration\":120.123456789123456789,\"extra\":9007199254740993},\"source_extra\":{\"x\":true}}}\n"
	const partial = `{"success":0,"action":"TokenExpired","message":"expired","data":{"movie":{"id":"partial"},"extra":7}}`
	var mu sync.Mutex
	counts := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		counts[r.Method+" "+r.URL.Path]++
		mu.Unlock()
		if got := r.Header.Get("Authorization"); got != "Bearer updated-token" {
			t.Errorf("authorization=%q", got)
		}
		if r.Method == http.MethodGet && r.URL.Query().Get("device_uuid") != "shared-device" {
			t.Errorf("device=%q", r.URL.Query().Get("device_uuid"))
		}
		w.Header().Add("X-Fixture", "one")
		w.Header().Add("X-Fixture", "two")
		switch r.URL.Path {
		case "/api/v4/movies/source-id":
			io.WriteString(w, success)
		case "/api/v4/movies/business":
			io.WriteString(w, partial)
		case "/api/v4/movies/http":
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, partial)
		case "/api/v4/movies/decode":
			io.WriteString(w, `{"success":`)
		case "/api/v4/movies/read":
			w.Header().Set("Content-Length", fmt.Sprint(len(success)+20))
			io.WriteString(w, success)
		case "/api/v2/search":
			query := r.URL.Query()
			switch query.Get("type") {
			case "actor":
				io.WriteString(w, `{"success":1,"data":{"actors":[{"id":"actor-id","name":"Fixture Actor"}],"total":1}}`)
				return
			case "list":
				w.WriteHeader(http.StatusServiceUnavailable)
				io.WriteString(w, `{"success":0,"action":"Unavailable","message":"partial result","data":{"lists":[{"id":"list-id"}],"total":1}}`)
				return
			}
			if query.Get("page") == "4" {
				if query.Get("type") != "movie" || query.Has("limit") {
					t.Errorf("common movie search query=%v", query)
				}
				io.WriteString(w, `{"success":1,"data":{"movies":[{"id":9007199254740993,"number":"ABC-123"}]}}`)
				return
			}
			if query.Get("page") != "3" || query.Get("limit") != "7" {
				t.Errorf("native search query=%v", query)
			}
			io.WriteString(w, `{"success":1,"data":{"movies":[{"id":"source-id","number":"ABC-123","title":"Fixture"}],"total":99,"actors":[{"id":"actor-id"}]}}`)
		case "/api/v1/lists/simple":
			io.WriteString(w, `{"success":1,"data":{"lists":[{"id":"list-id","name":"Mine","has_movie":true,"movies_count":3}]}}`)
		case "/api/v1/lists/list-id/movie_actions":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if r.Form.Get("movie_id") != "source-id" {
				t.Errorf("membership form=%v", r.Form)
			}
			io.WriteString(w, `{"success":1,"data":{}}`)
		case "/api/v1/movies/source-id/reviews":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if r.Form.Get("status") != "watched" || r.Form.Get("score") != "5" || r.Form.Get("content") != "review text" {
				t.Errorf("combined review form=%v", r.Form)
			}
			io.WriteString(w, `{"success":1,"data":{"review":{"id":244850177,"content":"review text","extra":true}}}`)
		case "/api/v2/tags":
			name := "English"
			if r.Header.Get("Accept-Language") == "zh-TW" {
				name = "中文"
			}
			fmt.Fprintf(w, `{"success":1,"data":{"tags":[{"category_id":"category-id","category":%q,"tags":[{"id":"tag-id","name":%q}]}]}}`, name, name)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	c, err := javdb.New(javdb.WithHost(server.URL), javdb.WithToken("initial-token"), javdb.WithDeviceUUID("shared-device"))
	if err != nil {
		t.Fatal(err)
	}
	if len(counts) != 0 {
		t.Fatal("construction sent a request")
	}
	count := func(key string) int { mu.Lock(); defer mu.Unlock(); return counts[key] }
	c.Auth().SetToken("updated-token")
	ctx := context.Background()
	response, err := c.JavDB().GetMovie(ctx, "source-id")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(response.Raw.Body, []byte(success)) || response.Raw.StatusCode != 200 || len(response.Raw.Header.Values("X-Fixture")) != 2 {
		t.Fatalf("raw=%+v", response.Raw)
	}
	if response.Movie.ID != "source-id" || response.Movie.Title != "Fixture" || response.Movie.DurationMinutes == nil || *response.Movie.DurationMinutes != 120 {
		t.Fatalf("movie=%+v", response.Movie)
	}
	if !strings.Contains(string(response.Data["movie"]), "9007199254740993") || string(response.Data["source_extra"]) != `{"x":true}` {
		t.Fatalf("data=%s", response.Data)
	}
	if count("GET /api/v4/movies/source-id") != 1 {
		t.Fatal("native projections repeated the request")
	}
	common, err := c.Movies().Get(ctx, "source-id")
	if err != nil || common.ID != response.Movie.ID {
		t.Fatalf("common=%+v err=%v", common, err)
	}
	extra, err := json.Marshal(common.Fields["extra"])
	if err != nil || string(extra) != "9007199254740993" {
		t.Fatalf("common extra=%s err=%v", extra, err)
	}
	for _, id := range []string{"business", "http", "decode", "read"} {
		t.Run(id, func(t *testing.T) {
			response, err := c.JavDB().GetMovie(ctx, id)
			if err == nil || len(response.Raw.Body) == 0 || response.Raw.StatusCode == 0 {
				t.Fatalf("response=%+v err=%v", response, err)
			}
			switch id {
			case "business", "http":
				var rejected *apierror.AuthRequired
				if !errors.As(err, &rejected) || response.Movie.ID != "partial" || string(response.Data["extra"]) != "7" {
					t.Fatalf("partial=%+v err=%v", response, err)
				}
			case "decode":
				var syntax *json.SyntaxError
				if !errors.As(err, &syntax) {
					t.Fatalf("decode chain=%v", err)
				}
			case "read":
				if !errors.Is(err, io.ErrUnexpectedEOF) || !bytes.Equal(response.Raw.Body, []byte(success)) || response.Movie.ID != "source-id" {
					t.Fatalf("read=%+v err=%v", response, err)
				}
			}
			if count("GET /api/v4/movies/"+id) != 1 {
				t.Fatal("response failure repeated the request")
			}
		})
	}
	page, err := c.JavDB().Search(ctx, native.SearchQuery{Keyword: "ABC", Page: 3, Limit: 7})
	if err != nil || len(page.Movies) != 1 || page.Movies[0].ID != "source-id" || string(page.Data["total"]) != "99" || len(page.Data["actors"]) == 0 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	if count("GET /api/v2/search") != 1 {
		t.Fatal("single-page search aggregated pages")
	}
	var searcher movie.Searcher = c.Movies()
	commonPage, err := searcher.Search(ctx, movie.SearchRequest{Keyword: "ABC-123", Page: 4})
	if err != nil || len(commonPage.Items) != 1 || commonPage.Items[0].ID != "9007199254740993" {
		t.Fatalf("common page=%+v err=%v", commonPage, err)
	}
	if count("GET /api/v2/search") != 2 {
		t.Fatal("common movie search aggregated pages")
	}
	for _, dimension := range []string{"actor", "list"} {
		result, err := c.JavDB().Search(ctx, native.SearchQuery{Keyword: "Fixture", Dimension: dimension})
		if (err != nil) != (dimension == "list") || len(result.Movies) != 0 || string(result.Data["total"]) != "1" {
			t.Fatalf("dimension=%s result=%+v err=%v", dimension, result, err)
		}
		var rows []struct{ ID string }
		if decodeErr := json.Unmarshal(result.Data[dimension+"s"], &rows); decodeErr != nil || len(rows) != 1 || rows[0].ID != dimension+"-id" {
			t.Fatalf("dimension=%s data=%s decode=%v", dimension, result.Data, decodeErr)
		}
		if dimension == "list" {
			var upstream *apierror.Error
			if !errors.As(err, &upstream) || upstream.Action != "Unavailable" {
				t.Fatalf("native partial error=%v", err)
			}
		}
	}
	if count("GET /api/v2/search") != 4 {
		t.Fatal("native dimension searches repeated requests")
	}
	memberships, err := c.Lists().ListMemberships(ctx, "source-id")
	if err != nil || len(memberships) != 1 || !memberships[0].HasMovie {
		t.Fatalf("memberships=%+v err=%v", memberships, err)
	}
	if err := c.Lists().AddMovie(ctx, "list-id", "source-id"); err != nil {
		t.Fatal(err)
	}
	if err := c.Lists().RemoveMovie(ctx, "list-id", "source-id"); err != nil {
		t.Fatal(err)
	}
	if count("POST /api/v1/lists/list-id/movie_actions") != 2 {
		t.Fatal("membership write count changed")
	}
	review, err := c.Library().UpdateEntry(ctx, "source-id", library.UpdateRequest{Status: "watched", Score: 5, Content: "review text"})
	if err != nil || review.ID != "244850177" || review.Content != "review text" || review.Fields["extra"] != true {
		t.Fatalf("review=%+v err=%v", review, err)
	}
	if count("POST /api/v1/movies/source-id/reviews") != 1 {
		t.Fatal("combined library submit repeated")
	}
	doc, err := c.Tags().Fetch(ctx, "censored")
	if err != nil || len(doc.Categories) != 1 || doc.Categories[0].Tags[0].ID != "tag-id" || doc.Categories[0].Tags[0].NameZH != "中文" {
		t.Fatalf("taxonomy=%+v err=%v", doc, err)
	}
	if count("GET /api/v2/tags") != 2 {
		t.Fatal("bilingual taxonomy request count changed")
	}
}
