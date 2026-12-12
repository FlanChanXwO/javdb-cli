package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/FlanChanXwO/javdb-cli/internal/captcha"
	"github.com/FlanChanXwO/javdb-cli/internal/environment"
	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/models"
	"github.com/FlanChanXwO/javdb-cli/internal/retry"
	"github.com/FlanChanXwO/javdb-cli/internal/session"
	"github.com/FlanChanXwO/javdb-cli/sdk/apierror"
)

// captchaLoader 是登录流程所需的模型加载接口，具体适配器由 captcha 包选择。
type captchaLoader interface {
	Open(context.Context, models.State) (captcha.Recognizer, error)
}

var _ captchaLoader = captcha.Loader(captcha.Open)

// captchaLogin 在命令层协调模型准备、识别重试与用户主动选择的人工恢复。
type captchaLogin struct {
	options *session.Options
	streams *environment.Streams
	input   *bufio.Reader
	loader  captchaLoader
	policy  retry.Policy
}

// newCaptchaLogin 注入模型加载器并与凭据提示共享 reader，保留后续输入。
func newCaptchaLogin(options *session.Options, streams *environment.Streams, input *bufio.Reader, loader captchaLoader) *captchaLogin {
	return &captchaLogin{options: options, streams: streams, input: input, loader: loader}
}

// CaptchaRelogin 装配补登回调；token 的持久化与并发发布继续由 session 管理。
func CaptchaRelogin(options *session.Options, streams *environment.Streams) func(context.Context, string, string) (string, error) {
	flow := newCaptchaLogin(options, streams, bufio.NewReader(streams.In), captcha.Loader(captcha.Open))
	return func(ctx context.Context, username, password string) (string, error) {
		attempt, err := flow.run(ctx, username, password, false, true)
		if err != nil {
			return "", recoveryError(attempt, err)
		}
		if err := attempt.Remove(); err != nil {
			return attempt.Client.Token(), &session.LoginCleanupError{Cause: err}
		}
		return attempt.Client.Token(), nil
	}
}

// prepare 在验证码有效期开始之前完成下载和模型加载；拒绝安装时转入人工输入。
func (f *captchaLogin) prepare(ctx context.Context) (captcha.Recognizer, bool, error) {
	manager, config, err := session.ModelResources(f.options)
	if err != nil {
		return nil, false, err
	}
	defer manager.Close()
	f.policy, err = config.Captcha.Retry.Policy()
	if err != nil {
		return nil, false, err
	}
	spec, err := models.Selected(config.Models.Use, models.CaptchaPurpose)
	if err != nil {
		return nil, false, err
	}
	state, err := manager.Inspect(spec.Ref())
	if err != nil {
		return nil, false, err
	}
	if !state.Installed || !state.RuntimeInstalled {
		if f.streams.InIsTerminal {
			if _, err := fmt.Fprintf(f.streams.Err, i18n.T("model.install_prompt"), spec.Ref()); err != nil {
				return nil, false, err
			}
			yes, err := f.confirm(ctx)
			if err != nil {
				return nil, false, err
			}
			if !yes {
				return nil, true, nil
			}
		}
		if _, err := fmt.Fprintf(f.streams.Diagnostics(slog.LevelInfo), i18n.T("model.installing"), spec.Ref()); err != nil {
			return nil, false, err
		}
		state, err = manager.Install(ctx, spec.Ref())
		if err != nil {
			return nil, false, err
		}
	}
	recognizer, err := f.loader.Open(ctx, state)
	return recognizer, false, err
}

// run 自动阶段结束后仅向交互用户询问一次，人工输入不占用重试次数。
func (f *captchaLogin) run(ctx context.Context, username, password string, manual, allowRecovery bool) (*session.LoginAttempt, error) {
	if manual {
		return f.manual(ctx, nil, username, password)
	}
	recognizer, manual, err := f.prepare(ctx)
	if manual {
		if !allowRecovery {
			return nil, errors.New(i18n.T("model.install_declined"))
		}
		return f.manual(ctx, nil, username, password)
	}
	var attempt *session.LoginAttempt
	if err == nil {
		var recoverable bool
		attempt, err, recoverable = f.automatic(ctx, recognizer, username, password)
		recognizer.Close()
		if err == nil || !recoverable {
			return attempt, err
		}
	}
	if !allowRecovery || !f.streams.InIsTerminal || canceled(ctx, err) {
		return attempt, err
	}
	return f.recoverManual(ctx, attempt, username, password, err)
}

// canceled 识别操作自身和调用方的取消信号。
func canceled(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// captchaRejected 只对明确的验证码拒绝重新取题，其他登录错误原样返回。
func captchaRejected(err error) bool {
	// HTTP 状态错误和清理错误与业务错误并列返回，只有单一验证码错误可继续。
	switch e := err.(type) {
	case *session.LoginError:
		if e.Key == "auth.challenge_expired" {
			return e.Cause == nil
		}
		return captchaRejected(e.Cause)
	case interface{ Unwrap() []error }:
		causes := e.Unwrap()
		return len(causes) == 1 && captchaRejected(causes[0])
	case *apierror.AuthRequired:
		return false
	case interface{ Unwrap() error }:
		return captchaRejected(e.Unwrap())
	case *apierror.Error:
		switch e.Action {
		case "InvalidCaptcha", "CaptchaInvalid", "CaptchaExpired":
			return true
		case "", "BadRequest", "ValidationError":
			switch strings.ToLower(strings.TrimSpace(e.Message)) {
			case "invalid captcha", "incorrect captcha", "验证码错误", "驗證碼錯誤":
				return true
			}
		}
	}
	return false
}

// automatic 每轮使用新挑战；最后一个未提交的有效挑战留给人工流程。
func (f *captchaLogin) automatic(ctx context.Context, r captcha.Recognizer, username, password string) (*session.LoginAttempt, error, bool) {
	var attempt *session.LoginAttempt
	var recoverable bool
	operation := func() error {
		var err error
		attempt, err = session.BeginLogin(ctx, f.options)
		if err != nil {
			return err
		}
		answer, err := r.Recognize(ctx, attempt.Image())
		if err != nil {
			recoverable = true
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		_, err = attempt.Submit(ctx, username, password, answer)
		if err != nil {
			// Submit 已负责清理提交失败或过期的挑战。
			attempt = nil
			recoverable = captchaRejected(err)
		}
		return err
	}
	retryable := func(err error) bool {
		return recoverable && !canceled(ctx, err)
	}
	before := func(n int, delay time.Duration) error {
		recoverable = false
		if attempt != nil {
			err := attempt.Remove()
			attempt = nil
			if err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(f.streams.Diagnostics(slog.LevelInfo), i18n.T("auth.ocr_retry"), delay, n, f.policy.MaxRetries)
		return err
	}
	err := retry.Do(ctx, f.policy, operation, retryable, before)
	if err != nil && attempt != nil && (canceled(ctx, err) || !attempt.CanResume()) {
		if cleanup := attempt.Remove(); cleanup != nil {
			return nil, errors.Join(err, cleanup), false
		}
		attempt = nil
	}
	return attempt, err, recoverable && !canceled(ctx, err)
}

// recoverManual 在用户同意后复用未提交的挑战，保留两阶段错误。
func (f *captchaLogin) recoverManual(ctx context.Context, a *session.LoginAttempt, username, password string, cause error) (*session.LoginAttempt, error) {
	if err := f.offerManual(ctx, cause); err != nil {
		if a != nil {
			if cleanup := a.Remove(); cleanup != nil {
				return nil, errors.Join(err, cleanup)
			}
		}
		return nil, err
	}
	a, err := f.manual(ctx, a, username, password)
	if err != nil {
		return a, &session.LoginError{Key: "auth.recovery_failed", Cause: errors.Join(cause, err)}
	}
	return a, nil
}

// manual 只提交一次人工答案，已消耗的挑战须重新获取。
func (f *captchaLogin) manual(ctx context.Context, a *session.LoginAttempt, username, password string) (*session.LoginAttempt, error) {
	if a != nil && !a.CanResume() {
		if err := a.Remove(); err != nil {
			return nil, err
		}
		a = nil
	}
	if a == nil {
		var err error
		a, err = session.BeginLogin(ctx, f.options)
		if err != nil {
			return nil, err
		}
	}
	answer, err := f.prompt(ctx, a)
	if err != nil {
		return nil, errors.Join(err, a.Remove())
	}
	_, err = a.Submit(ctx, username, password, answer)
	return a, err
}

// offerManual 保留失败原因，用户拒绝恢复或输入失败时返回完整错误链。
func (f *captchaLogin) offerManual(ctx context.Context, cause error) error {
	if _, err := fmt.Fprint(f.streams.Err, i18n.T("auth.ocr_manual_prompt")); err != nil {
		return errors.Join(cause, err)
	}
	yes, err := f.confirm(ctx)
	if err != nil {
		return errors.Join(cause, err)
	}
	if !yes {
		return cause
	}
	return nil
}

// confirm 读取明确的肯定回答，EOF 及其他文本均视为拒绝。
func (f *captchaLogin) confirm(ctx context.Context) (bool, error) {
	line, err := readCaptchaLine(ctx, f.input)
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes", "是":
		return true, nil
	default:
		return false, nil
	}
}

// prompt 展示当前挑战并读取人工答案。
func (f *captchaLogin) prompt(ctx context.Context, a *session.LoginAttempt) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := fmt.Fprintf(f.streams.Err, i18n.T("auth.captcha_prompt"), a.Prepared.ImagePath, int(time.Until(a.Prepared.ExpiresAt).Seconds())); err != nil {
		return "", err
	}
	answer, err := readCaptchaLine(ctx, f.input)
	if err != nil {
		return "", err
	}
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return "", errors.New(i18n.T("auth.captcha_required"))
	}
	return answer, ctx.Err()
}

// recoveryError 为自动化补登保留人工入口，未提交挑战可直接恢复。
func recoveryError(a *session.LoginAttempt, cause error) error {
	if a != nil && a.CanResume() {
		return &session.LoginError{Key: "auth.ocr_failed", Cause: fmt.Errorf(i18n.T("auth.ocr_resume"), cause, a.Prepared.ChallengeID, a.Prepared.ImagePath, a.Prepared.ExpiresAt.Format(time.RFC3339))}
	}
	return &session.LoginError{Key: "auth.ocr_failed", Cause: fmt.Errorf(i18n.T("auth.ocr_restart"), cause)}
}
