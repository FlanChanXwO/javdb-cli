package session

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/config/settings"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
	sdkapierror "github.com/FlanChanXwO/javdb-cli/sdk/apierror"
)

func isolateHomeForAuth(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOMEDRIVE", filepath.VolumeName(dir))
	t.Setenv("HOMEPATH", strings.TrimPrefix(dir, filepath.VolumeName(dir)))
	return dir
}

func seedAuth(t *testing.T, account auth.Account) {
	t.Helper()
	fs, store, err := authstore.Open()
	if err != nil {
		t.Fatal(err)
	}
	store.Upsert(account, true)
	if err := fs.Commit(store); err != nil {
		t.Fatal(err)
	}
}

func TestWithOptionalAuthNoTokenAnonymous(t *testing.T) {
	isolateHomeForAuth(t)
	var errb bytes.Buffer

	calls := 0
	err := WithOptionalAuth(&Options{Host: settings.HostMirror}, &errb, func(c *Client) error {
		calls++
		if tok := c.Auth().Token(); tok != "" {
			t.Fatalf("anonymous call should have empty token, got %q", tok)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call with no saved token, got %d", calls)
	}
}

func TestWithOptionalAuthRejectsInvalidTokenWithoutAnonymousRetry(t *testing.T) {
	isolateHomeForAuth(t)
	seedAuth(t, auth.Account{UserID: 1, Token: "saved-token"})
	calls := 0
	err := WithOptionalAuth(&Options{Host: settings.HostMirror}, nil, func(c *Client) error {
		return c.execute(t.Context(), func() error {
			calls++
			if c.Auth().Token() != "saved-token" {
				t.Fatal("token changed to anonymous")
			}
			return &sdkapierror.AuthRequired{API: sdkapierror.Error{Action: "JWTVerificationError", Message: "bad"}}
		})
	})
	var rejected *sdkapierror.AuthRequired
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "javdb auth login") || !errors.As(err, &rejected) {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestWithOptionalAuthNonAuthErrorNoFallback(t *testing.T) {
	isolateHomeForAuth(t)
	seedAuth(t, auth.Account{UserID: 1, Username: "u", Token: "saved-token"})

	var errb bytes.Buffer
	calls := 0
	err := WithOptionalAuth(&Options{Host: settings.HostMirror}, &errb, func(c *Client) error {
		calls++
		return &sdkapierror.Error{Action: "NetworkError", Message: "boom"}
	})
	if err == nil {
		t.Fatal("expected non-auth error to be returned")
	}
	if calls != 1 {
		t.Fatalf("non-auth error must not retry, got %d calls", calls)
	}
}

func TestWithRequiredAuthNoDefaultAccount(t *testing.T) {
	isolateHomeForAuth(t)
	var errb bytes.Buffer
	err := WithRequiredAuth(&Options{Host: settings.HostMirror}, &errb, func(*Client) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "javdb auth login") {
		t.Fatalf("error = %v, want no-default-account", err)
	}
}

func TestWithRequiredAuthEmptyToken(t *testing.T) {
	isolateHomeForAuth(t)
	seedAuth(t, auth.Account{UserID: 1, Username: "u", Token: ""})
	var errb bytes.Buffer
	err := WithRequiredAuth(&Options{Host: settings.HostMirror}, &errb, func(*Client) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "javdb auth login") {
		t.Fatalf("error = %v, want empty-token", err)
	}
}

func TestWithRequiredAuthAuthRequiredWithoutAutoRelogin(t *testing.T) {
	isolateHomeForAuth(t)
	seedAuth(t, auth.Account{UserID: 1, Username: "u", Token: "expired"})
	var errb bytes.Buffer
	calls := 0
	err := WithRequiredAuth(&Options{Host: settings.HostMirror}, &errb, func(c *Client) error {
		return c.execute(t.Context(), func() error {
			calls++
			return &sdkapierror.AuthRequired{API: sdkapierror.Error{Action: "JWTVerificationError", Message: "bad"}}
		})
	})
	if err == nil || !strings.Contains(err.Error(), "Your sign-in is no longer valid") {
		t.Fatalf("error = %v, want auto-relogin disabled message", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestWithRequiredAuthNoSavedPassword(t *testing.T) {
	isolateHomeForAuth(t)
	t.Setenv("JAVDB_AUTO_RELOGIN", "true")
	seedAuth(t, auth.Account{UserID: 1, Username: "u", Token: "expired"})
	var errb bytes.Buffer
	err := WithRequiredAuth(&Options{Host: settings.HostMirror}, &errb, func(c *Client) error {
		return c.execute(t.Context(), func() error {
			return &sdkapierror.AuthRequired{API: sdkapierror.Error{Action: "JWTVerificationError", Message: "bad"}}
		})
	})
	if err == nil || !strings.Contains(err.Error(), "no password is saved") {
		t.Fatalf("error = %v, want no-saved-password", err)
	}
}

func TestWithRequiredAuthAutoReloginPersistsToken(t *testing.T) {
	isolateHomeForAuth(t)
	t.Setenv("JAVDB_AUTO_RELOGIN", "true")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/sessions" {
			http.Error(w, "unexpected request", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"token":"new-token"}}`))
	}))
	defer server.Close()

	seedAuth(t, auth.Account{UserID: 1, Username: "u", Password: "pw", Token: "expired"})

	var errb bytes.Buffer
	calls := 0
	err := WithRequiredAuth(&Options{Host: server.URL}, &errb, func(c *Client) error {
		return c.execute(t.Context(), func() error {
			calls++
			switch calls {
			case 1:
				if tok := c.Auth().Token(); tok != "expired" {
					t.Fatalf("first call token = %q, want expired", tok)
				}
				return &sdkapierror.AuthRequired{API: sdkapierror.Error{Action: "JWTVerificationError", Message: "bad"}}
			case 2:
				if tok := c.Auth().Token(); tok != "new-token" {
					t.Fatalf("relogin call token = %q, want new-token", tok)
				}
				return nil
			}
			return nil
		})
	})
	if err != nil {
		t.Fatalf("WithRequiredAuth error = %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected re-login retry (2 calls), got %d", calls)
	}
	if !strings.Contains(errb.String(), "Signing in again") {
		t.Fatalf("expected relogin note on stderr, got %q", errb.String())
	}
	// token 持久化
	_, store, err := authstore.Open()
	if err != nil {
		t.Fatal(err)
	}
	acc, err := store.Default()
	if err != nil || acc.Token != "new-token" {
		t.Fatalf("persisted account = %+v, %v; want token new-token", acc, err)
	}
}
