package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	authcmd "github.com/FlanChanXwO/javdb-cli/internal/cli/auth"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/models"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
)

// TestModelLoginWorkflow 覆盖模型选择、人工登录，以及显式启用的原生 OCR 完整认证主路径。
// 原生子测试只请求官方静态资源，JavDB 请求始终由本地协议协作方处理。
func TestModelLoginWorkflow(t *testing.T) {
	home := os.Getenv("JAVDB_TEST_OCR_HOME")
	if home == "" {
		home = isolateHome(t)
		if os.Getenv("JAVDB_TEST_NATIVE_OCR") == "1" {
			// 原生库驻留到进程退出；父进程持有目录，在子进程退出后清理 Windows DLL。
			command := exec.Command(os.Args[0], "-test.run=^TestModelLoginWorkflow$", "-test.v")
			command.Env = append(os.Environ(), "JAVDB_TEST_OCR_HOME="+home)
			output, err := command.CombinedOutput()
			t.Logf("%s", output)
			if err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Setenv("LC_ALL", "C")
	app := filepath.Join(home, ".javdb-cli")
	if err := os.MkdirAll(app, 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(app, "config.toml")
	if err := os.WriteFile(config, []byte("host = 'main'\n[custom]\nkeep = 'fixture'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	credentials := filepath.Join(home, "credentials.json")
	if err := os.WriteFile(credentials, []byte(`{"username":"fixture","password":"fixture-password"}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, diagnostics bytes.Buffer
	run := func(args ...string) int {
		t.Helper()
		out.Reset()
		diagnostics.Reset()
		return Run(args, strings.NewReader(""), &out, &diagnostics)
	}
	mustRun := func(t *testing.T, args ...string) {
		t.Helper()
		if code := run(args...); code != 0 {
			t.Fatalf("%v exit=%d: %s", args, code, diagnostics.String())
		}
	}
	mustRun(t, "model", "use", "captcha", models.DefaultCaptcha)
	cfg, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(cfg, []byte("keep = 'fixture'")) && !bytes.Contains(cfg, []byte(`keep = "fixture"`)) {
		t.Fatal("model selection lost unrelated configuration")
	}
	mustRun(t, "config", "get", "models.use.captcha")
	if strings.TrimSpace(out.String()) != models.DefaultCaptcha {
		t.Fatalf("selected model=%s", out.String())
	}
	mustRun(t, "model", "list", "--json")
	var states []struct {
		models.State
		Selected bool `json:"selected"`
	}
	if err := json.Unmarshal(out.Bytes(), &states); err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 || states[0].Installed || !states[0].Selected {
		t.Fatalf("unexpected initial resources: %s", out.String())
	}
	if code := run("model", "install", "untrusted/model@r1"); code != 1 {
		t.Fatal("unknown model accepted")
	}

	image, err := os.ReadFile("testdata/captcha.gif")
	if err != nil {
		t.Fatal(err)
	}
	var currentImage atomic.Value
	currentImage.Store(image)
	var device, challengeKey atomic.Value
	var captchaRequests, submissions, passwordRequests atomic.Int32
	var rejectNext, allowSearch, blockSearch atomic.Bool
	var rejectedSearches atomic.Int32
	searchGate := make(chan struct{})
	pattern := regexp.MustCompile(`^[a-z]{5}$`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/captcha":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			device.Store(r.FormValue("device_uuid"))
			key := fmt.Sprintf("fixture-key-%d", captchaRequests.Add(1))
			challengeKey.Store(key)
			fmt.Fprintf(w, `{"success":1,"data":{"captcha_type":"image","captcha_key":%q,"image":%q,"expires_in":300}}`, key, base64.StdEncoding.EncodeToString(currentImage.Load().([]byte)))
		case "/api/v1/sessions":
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				if err := r.ParseMultipartForm(1 << 20); err != nil {
					t.Error(err)
				}
			} else if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if r.FormValue("username") != "fixture" || r.FormValue("password") != "fixture-password" {
				t.Error("incorrect fixture credentials")
			}
			if r.FormValue("captcha") == "" {
				passwordRequests.Add(1)
				fmt.Fprint(w, `{"success":0,"action":"UpgradeRequired","message":"fixture captcha required"}`)
				return
			}
			submissions.Add(1)
			if !pattern.MatchString(r.FormValue("captcha")) {
				t.Error("captcha answer is not five lowercase letters")
			}
			if r.FormValue("device_uuid") != device.Load() || r.FormValue("captcha_key") != challengeKey.Load() {
				t.Error("challenge context changed")
			}
			if rejectNext.Swap(false) {
				fmt.Fprint(w, `{"success":0,"action":"FixtureRejected","message":"fixture rejection"}`)
				return
			}
			allowSearch.Store(true)
			fmt.Fprint(w, `{"success":1,"data":{"token":"fixture-token"}}`)
		case "/api/v1/users":
			if r.Header.Get("Authorization") != "Bearer fixture-token" {
				t.Error("missing persisted fixture token")
			}
			fmt.Fprint(w, `{"success":1,"data":{"id":1,"username":"fixture"}}`)
		case "/api/v2/search":
			if !allowSearch.Load() {
				if blockSearch.Load() {
					if rejectedSearches.Add(1) == 4 {
						close(searchGate)
					}
					<-searchGate
				}
				fmt.Fprint(w, `{"success":0,"action":"JWTVerificationError","message":"fixture expired"}`)
				return
			}
			fmt.Fprint(w, `{"success":1,"data":{"movies":[]}}`)
		default:
			t.Errorf("unexpected fixture endpoint %s", r.URL.Path)
		}
	}))
	defer server.Close()

	// 人工入口独立运行，模型资源尚未安装时仍可完成登录。
	command := New(strings.NewReader("human\n"), &out, &diagnostics)
	command.SetArgs([]string{"--host", server.URL, "auth", "login", "--manual-captcha", "--credentials-file", credentials})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if submissions.Load() != 1 {
		t.Fatal("manual login did not submit exactly once")
	}
	mustRun(t, "model", "list", "--json")
	if bytes.Contains(out.Bytes(), []byte(`"installed":true`)) {
		t.Fatal("manual login installed a model")
	}

	t.Run("native", func(t *testing.T) {
		if os.Getenv("JAVDB_TEST_NATIVE_OCR") != "1" {
			t.Skip("set JAVDB_TEST_NATIVE_OCR=1 to download trusted resources and run native inference")
		}
		// 本机可复用已经通过同一清单安装的实验资源；CI 无此变量时实际下载。
		if source := os.Getenv("JAVDB_TEST_MODEL_CACHE"); source != "" {
			for _, dir := range []string{"models", "runtimes"} {
				if err := os.CopyFS(filepath.Join(app, dir), os.DirFS(filepath.Join(source, dir))); err != nil {
					t.Fatal(err)
				}
			}
		}
		mustRun(t, "model", "install", models.DefaultCaptcha, "--json")
		mustRun(t, "--host", server.URL, "auth", "login", "--ocr", "--json", "--credentials-file", credentials)
		if !bytes.Contains(out.Bytes(), []byte(`"status":"signed_in"`)) {
			t.Fatalf("unexpected OCR login result %s", out.String())
		}
		if bytes.Contains(out.Bytes(), []byte("fixture-password")) || bytes.Contains(out.Bytes(), []byte("fixture-token")) {
			t.Fatal("OCR result exposed credentials")
		}
		pending, err := os.ReadDir(filepath.Join(app, "login-challenges"))
		if err != nil || len(pending) != 0 {
			t.Fatalf("completed challenges remain: %v", err)
		}

		// 四个过期请求共享一次密码探测、一次 OCR 和一次 token 持久化。
		t.Setenv("JAVDB_AUTO_RELOGIN", "true")
		allowSearch.Store(false)
		blockSearch.Store(true)
		beforeCaptcha, beforeSubmissions, beforePassword := captchaRequests.Load(), submissions.Load(), passwordRequests.Load()
		streams := environment.NewStreams(strings.NewReader(""), &out, &diagnostics)
		options := &session.Options{Host: server.URL}
		options.CaptchaLogin = authcmd.CaptchaRelogin(options, streams)
		client, err := session.NewWithDefaultToken(options)
		if err != nil {
			t.Fatal(err)
		}
		var group sync.WaitGroup
		for range 4 {
			group.Go(func() {
				if _, err := client.Search(context.Background(), "fixture", javdb.SearchOptions{}); err != nil {
					t.Error(err)
				}
			})
		}
		group.Wait()
		blockSearch.Store(false)
		if captchaRequests.Load()-beforeCaptcha != 1 || submissions.Load()-beforeSubmissions != 1 || passwordRequests.Load()-beforePassword != 1 {
			t.Fatal("concurrent recovery did not share one captcha login")
		}
		mustRun(t, "--host", server.URL, "auth", "check", "--json")

		// 未提交的识别失败保留两阶段恢复信息；人工提交复用原挑战上下文。
		tiny, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==")
		// 截断 GIF 仍由 SDK 作为原始图片保存，识别器报告解码错误。
		currentImage.Store(tiny[:10])
		beforeSubmissions = submissions.Load()
		if code := run("--host", server.URL, "auth", "login", "--ocr", "--json", "--credentials-file", credentials); code != 1 {
			t.Fatal("invalid image unexpectedly recognized")
		}
		var recovery session.PreparedLogin
		if err := json.Unmarshal(out.Bytes(), &recovery); err != nil {
			t.Fatalf("missing recovery metadata: %v: %s", err, out.String())
		}
		if recovery.ChallengeID == "" || submissions.Load() != beforeSubmissions {
			t.Fatal("inference failure submitted or lost its challenge")
		}
		mustRun(t, "auth", "login", "--challenge", recovery.ChallengeID, "--captcha", "human", "--json", "--credentials-file", credentials)
		currentImage.Store(image)

		// 上游拒绝后自动化结束；TTY 用户选择人工恢复才重新取题。
		rejectNext.Store(true)
		beforeCaptcha, beforeSubmissions = captchaRequests.Load(), submissions.Load()
		if code := run("--host", server.URL, "auth", "login", "--ocr", "--json", "--credentials-file", credentials); code != 1 {
			t.Fatal("rejected OCR returned success")
		}
		if captchaRequests.Load()-beforeCaptcha != 1 || submissions.Load()-beforeSubmissions != 1 || out.Len() != 0 {
			t.Fatal("rejected OCR retried or exposed an unusable challenge")
		}
		rejectNext.Store(true)
		out.Reset()
		diagnostics.Reset()
		terminal, terminalStreams := newRoot(strings.NewReader("y\nhuman\n"), &out, &diagnostics)
		terminalStreams.InIsTerminal = true
		terminal.SetArgs([]string{"--host", server.URL, "auth", "login", "--credentials-file", credentials})
		if err := terminal.Execute(); err != nil {
			t.Fatalf("manual recovery: %v", err)
		}

		mustRun(t, "model", "remove", models.DefaultCaptcha)
		mustRun(t, "model", "list", "--json")
		if err := json.Unmarshal(out.Bytes(), &states); err != nil {
			t.Fatal(err)
		}
		if states[0].Installed || !states[0].RuntimeInstalled || !states[0].Selected {
			t.Fatal("removal did not preserve shared runtime and selection")
		}
		// 拒绝下载转入人工入口，避免改变当前资源状态。
		terminal, terminalStreams = newRoot(strings.NewReader("n\nhuman\n"), &out, &diagnostics)
		terminalStreams.InIsTerminal = true
		terminal.SetArgs([]string{"--host", server.URL, "auth", "login", "--credentials-file", credentials})
		if err := terminal.Execute(); err != nil {
			t.Fatal(err)
		}
	})
}
