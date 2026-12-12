package config

import (
	"strings"
	"testing"
)

// TestCaptchaRetryConfiguration 验证跨命令保存策略、读取零间隔和恢复默认值。
func TestCaptchaRetryConfiguration(t *testing.T) {
	isolateHome(t)
	run := func(args ...string) string {
		t.Helper()
		out, _, err := executeConfig(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out.String())
	}
	run("set", "captcha.retry.strategy", "fixed")
	run("set", "captcha.retry.interval", "0s")
	if got := run("get", "captcha.retry.interval"); got != "0s" {
		t.Fatalf("fixed interval = %q", got)
	}
	run("unset", "captcha.retry.interval")
	run("unset", "captcha.retry.strategy")
	if got := run("get", "captcha.retry.strategy"); got != "random" {
		t.Fatalf("default strategy = %q", got)
	}
	if got := run("get", "captcha.retry.interval"); got != "500ms" {
		t.Fatalf("default interval = %q", got)
	}
}
