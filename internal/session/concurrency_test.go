package session

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// TestPagedAuthenticationRecovery 保留已成功的页，只重试被拒绝的页。
func TestPagedAuthenticationRecovery(t *testing.T) {
	isolateHomeForAuth(t)
	t.Setenv("JAVDB_AUTO_RELOGIN", "true")
	seedAuth(t, auth.Account{UserID: 1, Username: "fixture", Password: "fixture-password", Token: "expired"})
	var firstPage, secondPage, logins atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/sessions":
			logins.Add(1)
			fmt.Fprint(w, `{"success":1,"data":{"token":"fresh"}}`)
		case "/api/v2/users/review_movies":
			switch r.URL.Query().Get("page") {
			case "1":
				firstPage.Add(1)
				fmt.Fprint(w, `{"success":1,"data":{"movies":[{"id":"first"}]}}`)
			case "2":
				secondPage.Add(1)
				if r.Header.Get("Authorization") != "Bearer fresh" {
					fmt.Fprint(w, `{"success":0,"action":"TokenExpired","message":"expired"}`)
					return
				}
				fmt.Fprint(w, `{"success":1,"data":{"movies":[{"id":"second"}]}}`)
			case "3":
				fmt.Fprint(w, `{"success":1,"data":{"movies":[]}}`)
			default:
				t.Errorf("unexpected page %q", r.URL.Query().Get("page"))
			}
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
		}
	}))
	defer server.Close()
	c, err := NewWithDefaultToken(&Options{Host: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	items, err := c.WatchedMovies(t.Context())
	if err != nil || len(items) != 2 || items[0]["id"] != "first" || items[1]["id"] != "second" {
		t.Fatalf("watched movies = %v, error = %v", items, err)
	}
	if firstPage.Load() != 1 || secondPage.Load() != 2 || logins.Load() != 1 {
		t.Fatalf("page 1 requests = %d, page 2 requests = %d, logins = %d", firstPage.Load(), secondPage.Load(), logins.Load())
	}
}

// Concurrent replays share one login and persist its token before successful results escape.
func TestConcurrentAuthenticationRecovery(t *testing.T) {
	isolateHomeForAuth(t)
	t.Setenv("JAVDB_AUTO_RELOGIN", "true")
	seedAuth(t, auth.Account{UserID: 1, Username: "fixture", Password: "fixture-password", Token: "expired"})
	const workers = 4
	var oldRequests, logins atomic.Int32
	gate := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/sessions":
			logins.Add(1)
			fmt.Fprint(w, `{"success":1,"data":{"token":"fresh"}}`)
		case "/api/v2/search":
			if r.Header.Get("Authorization") != "Bearer fresh" {
				if oldRequests.Add(1) == workers {
					close(gate)
				}
				<-gate
				fmt.Fprint(w, `{"success":0,"action":"JWTVerificationError","message":"Invalid Signature"}`)
				return
			}
			fmt.Fprint(w, `{"success":1,"data":{"movies":[]}}`)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
		}
	}))
	defer server.Close()
	c, err := NewWithDefaultToken(&Options{Host: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			if _, err := c.Search(context.Background(), javdbapi.SearchQuery{Keyword: "fixture"}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if logins.Load() != 1 {
		t.Fatalf("logins=%d, want one", logins.Load())
	}
	_, store, err := authstore.Open()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := store.Default()
	if err != nil || saved.Token != "fresh" {
		t.Fatalf("token was not persisted: %v", err)
	}
}

// Login may renew server-side session state without changing the opaque token string.
func TestAuthenticationRecoveryDoesNotRequireTokenRotation(t *testing.T) {
	isolateHomeForAuth(t)
	t.Setenv("JAVDB_AUTO_RELOGIN", "true")
	seedAuth(t, auth.Account{UserID: 1, Username: "fixture", Password: "fixture-password", Token: "same-token"})
	var signedIn atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/sessions" {
			signedIn.Store(true)
			fmt.Fprint(w, `{"success":1,"data":{"token":"same-token"}}`)
			return
		}
		if !signedIn.Load() {
			fmt.Fprint(w, `{"success":0,"action":"JWTVerificationError","message":"Invalid Signature"}`)
			return
		}
		fmt.Fprint(w, `{"success":1,"data":{"movies":[]}}`)
	}))
	defer server.Close()
	c, err := NewWithDefaultToken(&Options{Host: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Search(context.Background(), javdbapi.SearchQuery{Keyword: "fixture"}); err != nil {
		t.Fatal(err)
	}
}
