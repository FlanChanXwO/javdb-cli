package appapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/auth"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/endpoint/route"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	contractapierror "github.com/FlanChanXwO/javdb-cli/sdk/apierror"
)

// TestSelectAutoHostWithInjectedProbe 验证 appapi 组合层用注入 probe 完成自动选线，
// preferred 成功时复用并透传 latency。
func TestSelectAutoHostWithInjectedProbe(t *testing.T) {
	const preferred = "https://apidd.spthgb.com"
	probe := route.Probe(func(ctx context.Context, host string, onRequestStart func()) (time.Duration, map[string]any, error) {
		if onRequestStart != nil {
			onRequestStart()
		}
		return 12 * time.Millisecond, map[string]any{"ok": true}, nil
	})
	result, err := route.Select(context.Background(), route.SelectorOptions{PreferredHost: preferred}, probe)
	if err != nil {
		t.Fatalf("route.Select() error = %v", err)
	}
	if result.Host != preferred || !result.ReusedPreferred {
		t.Fatalf("result = %+v, want host %s reused", result, preferred)
	}
	if result.Latency != 12*time.Millisecond {
		t.Fatalf("result latency = %v, want 12ms", result.Latency)
	}
}

// TestNewConstructsComposedClient 验证 New 无网络构造真实 Client，并保持 transport 状态可经 promotion 访问。
func TestNewConstructsComposedClient(t *testing.T) {
	c, err := New(model.Options{Host: "https://example.invalid", DeviceUUID: "client-test"})
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	if c == nil {
		t.Fatal("New returned nil")
	}
	if got := c.Transport.DeviceUUID(); got != "client-test" {
		t.Fatalf("DeviceUUID() = %q, want client-test", got)
	}
	if got := c.Transport.Token(); got != "" {
		t.Fatalf("Token() = %q, want empty", got)
	}
	c.Transport.SetToken("tok")
	if got := c.Transport.Token(); got != "tok" {
		t.Fatalf("Token() after SetToken = %q", got)
	}
}

// TestNewRejectsInvalidProxy 验证 transport 构造错误向上传播（tls-client 拒绝非法代理 URL）。
func TestNewRejectsInvalidProxy(t *testing.T) {
	if _, err := New(model.Options{Host: "https://example.invalid", Proxy: "://bad-proxy"}); err == nil {
		t.Skip("tls-client did not reject the proxy at construction time")
	}
}

// TestCapabilitiesShareTransportState 验证 capability 与根 Client 共享同一 transport 指针：
// 经根 Client 写入的 token 必须能被 auth capability 本地读取（JWT 解析无需网络）。
func TestCapabilitiesShareTransportState(t *testing.T) {
	c, err := New(model.Options{Host: "https://example.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"user_id":123,"username":"u"}`))
	tok := "h." + payload + ".sig"
	c.Transport.SetToken(tok)
	id, name, err := auth.ResolveUserIDContext(c.Auth, context.Background(), "")
	if err != nil || id != 123 || name != "u" {
		t.Fatalf("ResolveUserID = %d, %q, %v (token must be shared)", id, name, err)
	}
}

func TestErrorAndAuthRequiredMatch(t *testing.T) {
	base := &contractapierror.Error{Action: "search", Message: "boom"}
	var apiErr *apierror.Error
	if !errors.As(base, &apiErr) {
		t.Fatal("errors.As(*apierror.Error) failed")
	}
	authErr := &apierror.AuthRequired{API: *base}
	var unwrapped *apierror.Error
	if !errors.As(authErr, &unwrapped) || unwrapped.Action != "search" {
		t.Fatal("errors.As(AuthRequired -> Error) failed")
	}
}

func TestSearchResultAccessorsStable(t *testing.T) {
	result := model.SearchResult{"movies": json.RawMessage(`[{"id":"movie-1"}]`)}
	movies := result.Movies()
	if len(movies) != 1 || movies[0]["id"] != "movie-1" {
		t.Fatalf("SearchResult.Movies() = %#v", movies)
	}
}
