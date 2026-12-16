package watched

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

// TestWatchedProducerNDJSON 显式 NDJSON producer：不消费 stdin，输出逐条 movie
// 信封。
func TestWatchedProducerNDJSON(t *testing.T) {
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
		_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
			"movies": []map[string]any{
				{"number": "SSIS-589", "id": "id-a"},
				{"number": "HZGD-246", "id": "id-b"},
			},
		}})
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--ndjson"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	out := streams.Out.(*bytes.Buffer).String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("ndjson lines = %d:\n%s", len(lines), out)
	}
	var first struct {
		Kind string `json:"kind"`
		Ref  string `json:"ref"`
		ID   string `json:"id"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first.Kind != "movie" || first.Ref != "SSIS-589" || first.ID != "id-a" {
		t.Errorf("first envelope = %+v", first)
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
