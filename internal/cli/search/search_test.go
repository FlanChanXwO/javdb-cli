package search

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
)

func TestNewHelpListsExpectedFlags(t *testing.T) {
	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{}, streams)
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs([]string{"--help"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("help error = %v", err)
	}
	for _, want := range []string{"--zone", "--sort", "--filter-by", "--type", "--has-magnets", "--json", "--page", "--limit"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %s:\n%s", want, out.String())
		}
	}
}

func TestNewRequiresKeyword(t *testing.T) {
	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{}, streams)
	var out, errb bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errb)
	cmd.SetArgs([]string{})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "search requires a keyword or an image") {
		t.Fatalf("expected keyword/image error, got %v", err)
	}
}

func TestSearchRejectsInvalidZoneBeforeRequest(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests++
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{"movies":[]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"keyword", "--zone", "typo"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "zone must be one of censored|uncensored|western|fc2|all") {
		t.Fatalf("invalid zone error = %v", err)
	}
	if requests != 0 {
		t.Fatalf("invalid zone sent %d request(s), want none", requests)
	}
}

func TestSearchRejectsInvalidTypeBeforeRequest(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests++
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{"movies":[]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"keyword", "--type", "invalid"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "type must be one of movie|code|series|actor|maker|director|list") {
		t.Fatalf("invalid type error = %v", err)
	}
	if requests != 0 {
		t.Fatalf("invalid type sent %d request(s), want none", requests)
	}
}

func TestSearchTypeKey(t *testing.T) {
	if searchTypeKey("actor") != "actors" || searchTypeKey("list") != "lists" || searchTypeKey("") != "movies" {
		t.Fatal("search type key mapping changed")
	}
}

func TestSearchMagnetsFlagValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "cnsub requires magnets", args: []string{"--cnsub"}, want: "require --magnets"},
		{name: "hd requires magnets", args: []string{"--hd"}, want: "require --magnets"},
		{name: "min-size requires magnets", args: []string{"--min-size", "500MB"}, want: "require --magnets"},
		{name: "magnets rejects negative", args: []string{"--magnets", "-1"}, want: "--magnets must be >= 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
			cmd := New(&session.Options{}, streams)
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestExecuteMoviesJSONHasMagnetsFilter 覆盖 movie 分支 JSON + has-magnets 过滤。
func TestExecuteMoviesJSONHasMagnetsFilter(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"movies":[
			{"number":"SSIS-589","id":"x","title":"T","magnets_count":2},
			{"number":"ZERO","id":"y","title":"Z","magnets_count":0}
		]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"kw", "--json", "--has-magnets"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute error = %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(streams.Out.(*bytes.Buffer).Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	arr, _ := got["movies"].([]any)
	if len(arr) != 1 || arr[0].(map[string]any)["number"] != "SSIS-589" {
		t.Fatalf("has-magnets filter result = %v", got)
	}
}

func TestExecuteMoviesTTYShowsFeatureDuration(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"movies":[
			{"number":"SSIS-589","id":"9DGB5X","title":"TITLE","release_date":"2022-08-10","duration":130},
			{"number":"ZERO","id":"x2","title":"NO DURATION"}
		]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	streams.OutIsTerminal = true
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"SSIS"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute error = %v", err)
	}
	want := "SSIS-589\t9DGB5X\tTITLE\t2022-08-10\t130m\nZERO\tx2\tNO DURATION\n"
	if got := streams.Out.(*bytes.Buffer).String(); got != want {
		t.Fatalf("TTY output = %q, want %q", got, want)
	}
}

// TestExecuteNamedText 覆盖 --type actor 命名分支文本输出。
func TestExecuteNamedText(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOMEDRIVE", filepath.VolumeName(t.TempDir()))
	t.Setenv("HOMEPATH", strings.TrimPrefix(t.TempDir(), filepath.VolumeName(t.TempDir())))
	seedDeviceCredentials(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"actors":[
			{"id":"9Dqpw","name":"山手梨愛","videos_count":10}
		]}}`))
	}))
	defer server.Close()

	streams := environment.NewStreams(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	// 人类命名实体文本只在 TTY stdout 下验证；非 TTY 默认是稳定记录管道。
	streams.OutIsTerminal = true
	cmd := New(&session.Options{Host: server.URL}, streams)
	cmd.SetArgs([]string{"kw", "--type", "actor"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute error = %v", err)
	}
	s := streams.Out.(*bytes.Buffer).String()
	if !strings.Contains(s, "9Dqpw") || !strings.Contains(s, "山手梨愛") {
		t.Fatalf("named output = %q", s)
	}
}
