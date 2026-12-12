package settings

import (
	"fmt"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/retry"
)

// CaptchaSettings 保存验证码登录的重试设置。
type CaptchaSettings struct {
	Retry RetrySettings `toml:"retry"`
}

// RetrySettings 保留用户输入的时长文本，便于配置读写。
type RetrySettings struct {
	MaxRetries  int    `toml:"max_retries"`
	Strategy    string `toml:"strategy"`
	Interval    string `toml:"interval"`
	RandomMax   string `toml:"random_max"`
	MaxInterval string `toml:"max_interval"`
}

// defaultCaptchaSettings 在 TOML 解码前填入默认值，保留显式的零次重试。
func defaultCaptchaSettings() CaptchaSettings {
	return CaptchaSettings{Retry: RetrySettings{MaxRetries: 5, Strategy: retry.Random, Interval: "500ms", RandomMax: "1s", MaxInterval: "30s"}}
}

// Policy 解析时长并只对当前策略检查相关的上下限。
func (s RetrySettings) Policy() (retry.Policy, error) {
	p := retry.Policy{MaxRetries: s.MaxRetries, Strategy: s.Strategy}
	if s.MaxRetries < 0 {
		return p, fmt.Errorf("captcha.retry.max_retries must be non-negative, got %d", s.MaxRetries)
	}
	switch s.Strategy {
	case retry.Fixed, retry.Random, retry.Linear, retry.Exponential:
	default:
		return p, fmt.Errorf("unknown captcha.retry.strategy %q", s.Strategy)
	}
	for _, field := range []struct {
		key, value string
		target     *time.Duration
	}{
		{"interval", s.Interval, &p.Interval},
		{"random_max", s.RandomMax, &p.RandomMax},
		{"max_interval", s.MaxInterval, &p.MaxInterval},
	} {
		d, err := time.ParseDuration(field.value)
		if err != nil {
			return p, fmt.Errorf("captcha.retry.%s: %w", field.key, err)
		}
		if d < 0 || d == 0 && !(field.key == "interval" && s.Strategy == retry.Fixed) {
			return p, fmt.Errorf("captcha.retry.%s must be positive, got %q", field.key, field.value)
		}
		*field.target = d
	}
	if p.Strategy == retry.Random && p.RandomMax < p.Interval {
		return p, fmt.Errorf("captcha.retry.random_max must be at least interval")
	}
	if (p.Strategy == retry.Linear || p.Strategy == retry.Exponential) && p.MaxInterval < p.Interval {
		return p, fmt.Errorf("captcha.retry.max_interval must be at least interval")
	}
	return p, nil
}
