package magnets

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

func TestNewHelpListsFlags(t *testing.T) {
	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{}, streams)
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("help error = %v", err)
	}
	for _, want := range []string{"--cnsub", "--hd", "--min-size", "--best", "--json", "--id"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s", want)
		}
	}
	if strings.Contains(out.String(), "requires sign-in") {
		t.Fatalf("magnets must not require login")
	}
}

func TestParseSizeMiB(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{input: "4GB", want: 4096},
		{input: "500MB", want: 500},
		{input: "2000", want: 2000},
		{input: "0", want: 0},
		{input: "0GB", want: 0},
		{input: "-1", wantErr: true},
		{input: "-0.5GB", wantErr: true},
		{input: "NaN", wantErr: true},
		{input: "Inf", wantErr: true},
		{input: "+Inf", wantErr: true},
		{input: "-Inf", wantErr: true},
		{input: "1e100", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ParseSizeMiB(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseSizeMiB(%q) = %d, want an error", tc.input, got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("ParseSizeMiB(%q) = %d, %v, want %d", tc.input, got, err, tc.want)
			}
		})
	}
}

func TestNewRejectsInvalidMinSizeBeforeClientSetup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	seedDeviceCredentials(t)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requests++
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"movie-id", "--id", "--min-size=-1", "--ndjson"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "invalid --min-size: -1") {
		t.Fatalf("invalid --min-size error = %v", err)
	}
	if requests != 0 {
		t.Fatalf("invalid --min-size sent %d request(s), want none", requests)
	}
	for _, name := range []string{"config.toml", "device_uuid"} {
		if _, statErr := os.Stat(filepath.Join(home, ".javdb-cli", name)); !os.IsNotExist(statErr) {
			t.Fatalf("invalid --min-size created %s: %v", name, statErr)
		}
	}
}

func TestWriteMagnetsEmpty(t *testing.T) {
	var out, errb bytes.Buffer
	writeMagnets(&out, &errb, nil)
	if out.String() != "" || errb.String() != "(no magnets)\n" {
		t.Fatalf("out=%q err=%q", out.String(), errb.String())
	}
}

// TestMagnetsNDJSONInputWithIDDirect NDJSON 信封携带 id 时直接按 ID 请求，
// 不做番号解析。
func TestMagnetsNDJSONInputWithIDDirect(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	resolved := false
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v2/search":
			resolved = true
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"movies": []map[string]any{}}})
		case "/api/v4/movies/id-xyz":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"movie": map[string]any{"magnets_count": float64(2)}}})
		case "/api/v1/movies/id-xyz/magnets":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"magnets": []map[string]any{
					{"name": "HD", "hash": "AAA", "size": float64(4096), "hd": true},
					{"name": "SD", "hash": "BBB", "size": float64(64)},
				},
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	// NDJSON 信封携带 id → 直接按 ID 请求，不调用 search。
	streams := environment.NewStreams(
		strings.NewReader("{\"schema\":\"javdb.pipeline/v1\",\"kind\":\"movie\",\"ref\":\"SSIS-001\",\"id\":\"id-xyz\"}\n"),
		&bytes.Buffer{}, &bytes.Buffer{},
	)
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--ndjson"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if resolved {
		t.Error("ResolveMovieID (search) must not be called when envelope carries id")
	}
	out := streams.Out.(*bytes.Buffer).String()
	var envelope map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope["kind"] != "magnet" {
		t.Errorf("kind = %v, want magnet", envelope["kind"])
	}
	if envelope["id"] != "id-xyz" {
		t.Errorf("id = %v, want id-xyz", envelope["id"])
	}
}

// TestMagnetsNDJSONInputOutputsMagnetEnvelope 验证 NDJSON 输入保持磁力信封输出，
// 避免名称误导为默认文本模式覆盖。
func TestMagnetsNDJSONInputOutputsMagnetEnvelope(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v4/movies/id-1":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"movie": map[string]any{"magnets_count": float64(2)}}})
		case "/api/v1/movies/id-1/magnets":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"magnets": []map[string]any{
					{"name": "HD", "hash": "AAA", "size": float64(4096), "hd": true},
					{"name": "SD", "hash": "BBB", "size": float64(64)},
				},
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	streams := environment.NewStreams(
		strings.NewReader("{\"schema\":\"javdb.pipeline/v1\",\"kind\":\"movie\",\"ref\":\"SSIS-001\",\"id\":\"id-1\"}\n"),
		&bytes.Buffer{}, &bytes.Buffer{},
	)
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--ndjson"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	out := streams.Out.(*bytes.Buffer).String()
	var envelope map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope["kind"] != "magnet" {
		t.Errorf("kind = %v, want magnet", envelope["kind"])
	}
	data, _ := envelope["data"].(map[string]any)
	magnets, _ := data["magnets"].([]any)
	if len(magnets) != 2 {
		t.Errorf("magnets count = %d, want 2", len(magnets))
	}
}

// TestMagnetsPositionalTextModeOutputsMagnetURIs 覆盖纯文本位置参数的真实
// 非 TTY 路径，确保 stdout 是 magnet URI 而不是输入番号或人类表格行。
func TestMagnetsPositionalTextModeOutputsMagnetURIs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v2/search":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"movies": []map[string]any{{"number": "SSIS-001", "id": "id-1"}},
			}})
		case "/api/v4/movies/id-1":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"movie": map[string]any{"magnets_count": float64(2)}}})
		case "/api/v1/movies/id-1/magnets":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"magnets": []map[string]any{{"name": "HD", "hash": "AAA"}, {"name": "SD", "hash": "BBB"}},
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"SSIS-001"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if got := streams.Out.(*bytes.Buffer).String(); got != "magnet:?xt=urn:btih:AAA\nmagnet:?xt=urn:btih:BBB\n" {
		t.Fatalf("text output = %q, want magnet URIs", got)
	}
}

func TestMagnetsNonTTYReportsInvalidTokenWithoutAnonymousRetry(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOMEDRIVE", filepath.VolumeName(home))
	t.Setenv("HOMEPATH", strings.TrimPrefix(home, filepath.VolumeName(home)))
	seedDeviceCredentials(t)
	fs, store, err := authstore.Open()
	if err != nil {
		t.Fatal(err)
	}
	store.Upsert(auth.Account{UserID: 1, Username: "u", Token: "expired-token"}, true)
	if err := fs.Commit(store); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("authorization") != "" {
			_ = json.NewEncoder(writer).Encode(map[string]any{
				"success": false, "action": "JWTVerificationError", "message": "expired",
			})
			return
		}
		switch request.URL.Path {
		case "/api/v2/search":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"movies": []map[string]any{{"number": "SSIS-001", "id": "id-1"}},
			}})
		case "/api/v4/movies/id-1":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"movie": map[string]any{"magnets_count": float64(1)},
			}})
		case "/api/v1/movies/id-1/magnets":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"magnets": []map[string]any{{"hash": "AAA"}},
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"SSIS-001"})
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected rejected token to fail")
	}
	if got := streams.Out.(*bytes.Buffer).String(); got != "" {
		t.Fatalf("unexpected anonymous result: %q", got)
	}
	if got := streams.Err.(*bytes.Buffer).String(); !strings.Contains(got, "javdb auth login") || !strings.Contains(got, "JWTVerificationError") {
		t.Fatalf("missing sign-in guidance and cause: %s", got)
	}
}

// TestMagnetsPartialFailureContinues NDJSON 批处理中部分项失败仍继续。
func TestMagnetsPartialFailureContinues(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/v4/movies/id-ok":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{"movie": map[string]any{"magnets_count": float64(1)}}})
		case "/api/v1/movies/id-ok/magnets":
			_ = json.NewEncoder(writer).Encode(map[string]any{"success": true, "data": map[string]any{
				"magnets": []map[string]any{{"name": "HD", "hash": "AAA", "size": float64(4096)}},
			}})
		case "/api/v4/movies/id-fail":
			http.NotFound(writer, request)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	ndjsonInput := "{\"schema\":\"javdb.pipeline/v1\",\"kind\":\"movie\",\"ref\":\"OK\",\"id\":\"id-ok\"}\n" +
		"{\"schema\":\"javdb.pipeline/v1\",\"kind\":\"movie\",\"ref\":\"FAIL\",\"id\":\"id-fail\"}\n"
	streams := environment.NewStreams(strings.NewReader(ndjsonInput), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--ndjson"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "1 of 2 items failed") {
		t.Fatalf("expected 1-of-2 failure, got %v", err)
	}
	out := streams.Out.(*bytes.Buffer).String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	var first, second map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatal(err)
	}
	if first["kind"] != "magnet" {
		t.Errorf("line 0 kind = %v, want magnet", first["kind"])
	}
	if second["kind"] != "error" {
		t.Errorf("line 1 kind = %v, want error", second["kind"])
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
