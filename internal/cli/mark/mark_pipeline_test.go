package mark

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
)

// TestMarkBatchPartialFailure 批量 mark：部分远端写失败逐项可见并最终非零。
func TestMarkBatchPartialFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	file, store, openErr := authstore.Open()
	if openErr != nil {
		t.Fatal(openErr)
	}
	store.Upsert(auth.Account{UserID: 1, Token: "fixture-token"}, true)
	if err := file.Commit(store); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == "/api/v2/search":
			number := request.URL.Query().Get("q")
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"movies": []map[string]any{{"number": number, "id": "id-" + number}},
			}})
		case request.URL.Path == "/api/v1/movies/id-GHOST-999/reviews":
			http.Error(writer, "boom", http.StatusInternalServerError)
		case strings.Contains(request.URL.Path, "/reviews"):
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"id": "rev-1"}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader("SSIS-589\nGHOST-999\n"), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--watched", "--ndjson"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "1 of 2 items failed") {
		t.Fatalf("expected 1-of-2 failure, got %v", err)
	}
	out := streams.Out.(*bytes.Buffer).String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d:\n%s", len(lines), out)
	}
	if !strings.Contains(lines[0], `"kind":"movie"`) || !strings.Contains(lines[0], "id-SSIS-589") {
		t.Errorf("first envelope = %s", lines[0])
	}
	if !strings.Contains(lines[1], `"kind":"error"`) {
		t.Errorf("second envelope should be an error: %s", lines[1])
	}
}

// TestMarkWatchedSubmitsWatchedStatus 锁定 --watched 实际提交 watched
// 状态（回归：status 曾在 flag 解析前计算导致恒为 want_watch）。
func TestMarkWatchedSubmitsWatchedStatus(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	seedDeviceCredentials(t)
	var submittedStatus string
	file, store, openErr := authstore.Open()
	if openErr != nil {
		t.Fatal(openErr)
	}
	store.Upsert(auth.Account{UserID: 1, Token: "fixture-token"}, true)
	if err := file.Commit(store); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == "/api/v2/search":
			number := request.URL.Query().Get("q")
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"movies": []map[string]any{{"number": number, "id": "id-" + number}},
			}})
		case strings.HasSuffix(request.URL.Path, "/reviews"):
			_ = request.ParseForm()
			submittedStatus = request.Form.Get("status")
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"id": "rev-1"}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader("SSIS-589\n"), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--watched"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if submittedStatus != "watched" {
		t.Fatalf("submitted status = %q, want watched", submittedStatus)
	}

	submittedStatus = ""
	streams = environment.NewStreams(strings.NewReader("SSIS-589\n"), &bytes.Buffer{}, &bytes.Buffer{})
	cmd = New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--want"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute --want: %v", err)
	}
	if submittedStatus != "want_watch" {
		t.Fatalf("submitted status = %q, want want_watch", submittedStatus)
	}
}

// seedDeviceCredentials 写入合成设备凭据，让被测代码复用已登记设备而不发起登记请求。
func seedDeviceCredentials(t *testing.T) {
	t.Helper()
	home := os.Getenv("HOME")
	if home == "" {
		t.Fatal("seedDeviceCredentials requires an isolated HOME")
	}
	// Windows 的 os.UserHomeDir 读取 USERPROFILE，统一指向隔离 HOME 避免写到真实用户目录。
	t.Setenv("USERPROFILE", home)
	path, err := paths.DeviceCredentialsPath()
	if err != nil {
		t.Fatalf("device credentials path: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create device credentials dir: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"device_id":"fixture-device","device_secret":"fixture-device-secret"}`), 0o600); err != nil {
		t.Fatalf("write device credentials: %v", err)
	}
}
