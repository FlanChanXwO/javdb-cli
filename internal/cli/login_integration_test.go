package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

// TestTwoPhaseSignIn 验证独立调用共享挑战、保存账号并完成服务端登录态检查。
func TestTwoPhaseSignIn(t *testing.T) {
	home := isolateHome(t)
	t.Setenv("LC_ALL", "C")
	credentials := filepath.Join(home, "credentials.json")
	if err := os.WriteFile(credentials, []byte(`{"username":"fixture","password":"fixture-password"}`), 0600); err != nil {
		t.Fatal(err)
	}
	var device string
	var logins, checks atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/captcha":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			device = r.FormValue("device_uuid")
			fmt.Fprint(w, `{"success":1,"data":{"captcha_type":"image","captcha_key":"private-key","image":"R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==","expires_in":300}}`)
		case "/api/v1/sessions":
			logins.Add(1)
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			for field, want := range map[string]string{"username": "fixture", "password": "fixture-password", "captcha_key": "private-key", "captcha": "AB12", "device_uuid": device} {
				if r.FormValue(field) != want {
					t.Errorf("incorrect %s", field)
				}
			}
			fmt.Fprint(w, `{"success":1,"data":{"token":"fixture-token"}}`)
		case "/api/v1/users":
			checks.Add(1)
			if r.Header.Get("Authorization") != "Bearer fixture-token" {
				t.Error("missing saved authentication")
			}
			fmt.Fprint(w, `{"success":1,"data":{"id":1,"username":"fixture"}}`)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
		}
	}))
	defer server.Close()
	var out, errOut bytes.Buffer
	if code := Run([]string{"--host", server.URL, "auth", "login", "--json"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("prepare exit=%d: %s", code, errOut.String())
	}
	var challenge struct {
		Status string `json:"status"`
		ID     string `json:"challenge_id"`
		Image  string `json:"image_path"`
	}
	if err := json.Unmarshal(out.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}
	if challenge.Status != "captcha_required" || logins.Load() != 0 {
		t.Fatalf("unexpected prepare result: %s", out.String())
	}
	info, err := os.Stat(challenge.Image)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("image permissions=%o", info.Mode().Perm())
	}
	if strings.Contains(out.String(), "private-key") {
		t.Fatal("prepare exposed the challenge key")
	}

	// 修改后续调用的设备配置，提交仍须使用挑战记录的原设备和线路。
	if err := os.WriteFile(filepath.Join(home, ".javdb-cli", "device_uuid"), []byte("changed-device"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"auth", "login", "--challenge", challenge.ID, "--captcha", "AB12", "--credentials-file", credentials, "--json"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("complete exit=%d: %s", code, errOut.String())
	}
	var signedIn struct {
		Status string `json:"status"`
		UserID int64  `json:"user_id"`
	}
	if err := json.Unmarshal(out.Bytes(), &signedIn); err != nil {
		t.Fatal(err)
	}
	if signedIn.Status != "signed_in" || signedIn.UserID != 1 || logins.Load() != 1 {
		t.Fatalf("unexpected completion: %s", out.String())
	}
	if strings.Contains(out.String(), "fixture-password") || strings.Contains(out.String(), "fixture-token") {
		t.Fatal("completion exposed credentials")
	}
	if _, err := os.Stat(filepath.Dir(challenge.Image)); !os.IsNotExist(err) {
		t.Fatalf("challenge directory remains: %v", err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"--host", server.URL, "auth", "check", "--json"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("check exit=%d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"ok":true`) || checks.Load() == 0 {
		t.Fatalf("server authentication was not verified: %s", out.String())
	}
}
