package lists

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/config/paths"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/record"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
)

func TestListEnvelopeProjectsIdentityAndRawItem(t *testing.T) {
	tests := []struct {
		name    string
		item    map[string]any
		wantRef string
		wantID  string
		wantErr bool
	}{
		{name: "name and id", item: map[string]any{"id": "list-1", "name": "My List"}, wantRef: "My List", wantID: "list-1"},
		{name: "name without id", item: map[string]any{"name": "Name Only"}, wantErr: true},
		{name: "id fallback", item: map[string]any{"id": "list-2", "name": ""}, wantRef: "list-2", wantID: "list-2"},
		{name: "missing identity", item: map[string]any{"name": ""}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := listEnvelope(tc.item)
			if tc.wantErr {
				if err == nil {
					t.Fatal("listEnvelope error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("listEnvelope: %v", err)
			}
			if got.Kind != record.KindList || got.Ref != tc.wantRef || got.ID != tc.wantID {
				t.Fatalf("envelope = %#v, want kind=list ref=%q id=%q", got, tc.wantRef, tc.wantID)
			}
			if !reflect.DeepEqual(got.Data["list"], tc.item) {
				t.Fatalf("data.list = %#v, want %#v", got.Data["list"], tc.item)
			}
		})
	}
}

func TestNewBuildsListsGroup(t *testing.T) {
	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{}, streams)
	if cmd.Name() != "lists" {
		t.Fatalf("name=%q", cmd.Name())
	}
	for _, flag := range []string{"page", "limit", "sort-by", "json"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Fatalf("lists missing --%s", flag)
		}
	}
	got := map[string]bool{}
	for _, sub := range cmd.Commands() {
		got[sub.Name()] = true
	}
	for _, name := range []string{"show", "search", "related"} {
		if !got[name] {
			t.Fatalf("lists missing subcommand %q", name)
		}
	}
}

func TestNewTextAndHumanOutputModes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	seedDeviceCredentials(t)
	file, store, openErr := authstore.Open()
	if openErr != nil {
		t.Fatal(openErr)
	}
	store.Upsert(auth.Account{UserID: 1, Token: "fixture-token"}, true)
	if err := file.Commit(store); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/lists" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{
			"lists": []map[string]any{{"id": "list-1", "name": "My List", "movies_count": float64(2), "privacy": "public", "views_count": float64(5)}},
		}})
	}))
	defer server.Close()

	textStreams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	textCmd := New(&session.Options{Host: server.URL}, textStreams)
	if err := textCmd.Execute(); err != nil {
		t.Fatalf("text execute: %v", err)
	}
	if got := textStreams.Out.(*bytes.Buffer).String(); got != "My List\n" {
		t.Fatalf("non-TTY output = %q, want stable ref", got)
	}

	humanStreams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	humanStreams.OutIsTerminal = true
	humanCmd := New(&session.Options{Host: server.URL}, humanStreams)
	if err := humanCmd.Execute(); err != nil {
		t.Fatalf("human execute: %v", err)
	}
	if got := humanStreams.Out.(*bytes.Buffer).String(); got != "list-1\tMy List\t2\tpublic\t5\n" {
		t.Fatalf("TTY output = %q, want list table", got)
	}
}

func TestNewJSONOutputFetchesListsOnceAndPreservesShape(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	seedDeviceCredentials(t)
	requests := 0
	file, store, openErr := authstore.Open()
	if openErr != nil {
		t.Fatal(openErr)
	}
	store.Upsert(auth.Account{UserID: 1, Token: "fixture-token"}, true)
	if err := file.Commit(store); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/lists" {
			http.NotFound(w, r)
			return
		}
		requests++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"lists": []map[string]any{{
					"id": "list-1", "name": "My List", "movies_count": 2,
				}},
				"current_page": "3",
			},
		})
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("JSON execute: %v", err)
	}
	if requests != 1 {
		t.Fatalf("MyLists requests = %d, want 1", requests)
	}

	var got map[string]any
	if err := json.Unmarshal(streams.Out.(*bytes.Buffer).Bytes(), &got); err != nil {
		t.Fatalf("JSON output = %q: %v", streams.Out.(*bytes.Buffer).String(), err)
	}
	if got["current_page"] != "3" {
		t.Fatalf("current_page = %#v, want %q", got["current_page"], "3")
	}
	items, ok := got["lists"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("lists = %#v, want one item", got["lists"])
	}
	item, ok := items[0].(map[string]any)
	if !ok || item["id"] != "list-1" || item["name"] != "My List" {
		t.Fatalf("list item = %#v", items[0])
	}
}

func TestNewSearchNDJSONFansOutLists(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	seedDeviceCredentials(t)
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/search" {
			http.NotFound(w, r)
			return
		}
		requests++
		var items []map[string]any
		switch r.URL.Query().Get("q") {
		case "alpha":
			items = []map[string]any{{"id": "list-1", "name": "Alpha List"}}
		case "beta":
			items = []map[string]any{{"id": "list-2", "name": ""}}
		default:
			http.Error(w, "unexpected query", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data":    map[string]any{"lists": items},
		})
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader("alpha\nbeta\n"), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := NewSearch(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"--ndjson"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("NDJSON execute: %v", err)
	}
	if requests != 2 {
		t.Fatalf("search requests = %d, want one per query", requests)
	}

	lines := strings.Split(strings.TrimSpace(streams.Out.(*bytes.Buffer).String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("NDJSON lines = %d, want two list envelopes: %q", len(lines), streams.Out.(*bytes.Buffer).String())
	}
	want := []struct {
		id, ref string
	}{
		{id: "list-1", ref: "Alpha List"},
		{id: "list-2", ref: "list-2"},
	}
	for index, line := range lines {
		envelope, err := record.DecodeNDJSON(line)
		if err != nil {
			t.Fatalf("line %d: decode envelope: %v", index+1, err)
		}
		if envelope.Kind != record.KindList || envelope.ID != want[index].id || envelope.Ref != want[index].ref {
			t.Fatalf("line %d: envelope = %#v, want kind=list id=%q ref=%q", index+1, envelope, want[index].id, want[index].ref)
		}
		list, ok := envelope.Data["list"].(map[string]any)
		if !ok || list["id"] != want[index].id {
			t.Fatalf("line %d: data.list = %#v, want original list", index+1, envelope.Data["list"])
		}
	}
}

func TestNewSearchRejectsInvalidZoneBeforeRequest(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests++
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{"lists":[]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := NewSearch(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"keyword", "--zone", "typo"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "zone must be one of censored|uncensored|western|fc2|all") {
		t.Fatalf("invalid zone error = %v", err)
	}
	if requests != 0 {
		t.Fatalf("invalid zone sent %d request(s), want none", requests)
	}
}

func TestWriteListRows(t *testing.T) {
	var out, errb bytes.Buffer
	if err := writeListRows(&out, &errb, []map[string]any{
		{"id": "L", "name": "合集", "movies_count": float64(2), "privacy": "public", "views_count": float64(5)},
	}); err != nil {
		t.Fatal(err)
	}
	want := "L\t合集\t2\tpublic\t5\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestWriteListRowsEmpty(t *testing.T) {
	var out, errb bytes.Buffer
	if err := writeListRows(&out, &errb, nil); err != nil {
		t.Fatal(err)
	}
	if out.String() != "" || errb.String() != "(empty list)\n" {
		t.Fatalf("out=%q err=%q", out.String(), errb.String())
	}
}

func TestNewShowHelp(t *testing.T) {
	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := NewShow(&session.Options{}, streams)
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("help error = %v", err)
	}
	if !strings.Contains(out.String(), "Show playlist metadata") {
		t.Fatalf("help: %s", out.String())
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
