package lists

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/record"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
)

func TestListsSimpleAddAndRemoveCLI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOMEDRIVE", filepath.VolumeName(home))
	t.Setenv("HOMEPATH", strings.TrimPrefix(home, filepath.VolumeName(home)))
	seedDeviceCredentials(t)
	file, store, err := authstore.Open()
	if err != nil {
		t.Fatal(err)
	}
	store.Upsert(auth.Account{UserID: 1, Token: "fixture-token"}, true)
	if err := file.Commit(store); err != nil {
		t.Fatal(err)
	}
	inList := false
	listLookups := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/search":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": 1,
				"data":    map[string]any{"movies": []map[string]any{{"id": "ZY5eq", "number": "SSIS-001"}}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/lists":
			listLookups++
			page := r.URL.Query().Get("page")
			if page == "1" || page == "" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"success": 1,
					"data": map[string]any{
						"current_page": 1,
						"lists": []map[string]any{
							{"id": "KP9BO", "name": "default"},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": 1, "data": map[string]any{"lists": []map[string]any{}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/lists/simple":
			if got := r.URL.Query().Get("movie_id"); got != "ZY5eq" {
				t.Fatalf("movie_id = %q, want ZY5eq", got)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": 1,
				"data": map[string]any{
					"lists": []map[string]any{{
						"id": "KP9BO", "name": "default", "privacy": "own",
						"is_default": true, "movies_count": 268, "has_movie": inList,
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
				t.Fatalf("unexpected name = %q", r.Form.Get("name"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"success": 1, "data": map[string]any{}})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	opts := &session.Options{Host: server.URL}

	// 1. lists simple --json (initial false) and non-TTY text pipe ID
	var out, errb bytes.Buffer
	cmd := NewSimple(opts, environment.NewStreams(strings.NewReader(""), &out, &errb))
	cmd.SetArgs([]string{"SSIS-001", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("lists simple --json: %v", err)
	}
	if !strings.Contains(out.String(), `"has_movie":false`) {
		t.Fatalf("simple --json out = %s", out.String())
	}

	out.Reset()
	errb.Reset()
	pipeTextCmd := NewSimple(opts, environment.NewStreams(strings.NewReader(""), &out, &errb))
	pipeTextCmd.SetArgs([]string{"SSIS-001"})
	if err := pipeTextCmd.Execute(); err != nil {
		t.Fatalf("lists simple text pipe: %v", err)
	}
	if out.String() != "KP9BO\n" {
		t.Fatalf("simple text pipe out = %q, want KP9BO\\n", out.String())
	}

	// 2. lists add via piped KindMovie NDJSON using list name, then verify membership=true
	out.Reset()
	errb.Reset()
	pipeIn := `{"schema":"javdb.pipeline/v1","kind":"movie","ref":"SSIS-001","id":"ZY5eq"}` + "\n" +
		`{"schema":"javdb.pipeline/v1","kind":"movie","ref":"SSIS-001","id":"ZY5eq"}` + "\n"
	addCmd := NewAdd(opts, environment.NewStreams(strings.NewReader(pipeIn), &out, &errb))
	addCmd.SetArgs([]string{"--list", "default", "--ndjson"})
	if err := addCmd.Execute(); err != nil {
		t.Fatalf("lists add --ndjson: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 NDJSON lines, got %d", len(lines))
	}
	env, err := record.DecodeNDJSON(lines[0])
	if err != nil || env.ID != "ZY5eq" || env.Data["action"] != "added" || env.Data["list_id"] != "KP9BO" {
		t.Fatalf("add envelope = %#v, err = %v", env, err)
	}
	if !inList {
		t.Fatal("expected handler inList=true after add")
	}
	if listLookups != 2 {
		t.Fatalf("listLookups = %d (want 2 for 1 batch across 2 pages)", listLookups)
	}

	out.Reset()
	errb.Reset()
	afterAddCmd := NewSimple(opts, environment.NewStreams(strings.NewReader(""), &out, &errb))
	afterAddCmd.SetArgs([]string{"--id", "ZY5eq", "--json"})
	if err := afterAddCmd.Execute(); err != nil {
		t.Fatalf("lists simple after add: %v", err)
	}
	if !strings.Contains(out.String(), `"has_movie":true`) {
		t.Fatalf("simple after add out = %s", out.String())
	}

	// 3. lists remove with --id, then verify membership=false
	out.Reset()
	errb.Reset()
	rmCmd := NewRemove(opts, environment.NewStreams(strings.NewReader(""), &out, &errb))
	rmCmd.SetArgs([]string{"--list", "KP9BO", "--id", "ZY5eq"})
	if err := rmCmd.Execute(); err != nil {
		t.Fatalf("lists remove: %v", err)
	}
	if got := out.String(); got != "removed\tKP9BO\tZY5eq\n" {
		t.Fatalf("remove out = %q", got)
	}
	if inList {
		t.Fatal("expected handler inList=false after remove")
	}
}
