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
	"github.com/FlanChanXwO/javdb-cli/internal/session"
)

// captchaLoader 是登录流程所需的模型加载接口，具体适配器由 captcha 包选择。
type captchaLoader interface {
	Open(context.Context, models.State) (captcha.Recognizer, error)
}

var _ captchaLoader = captcha.Loader(captcha.Open)

// captchaLogin 在命令层协调模型准备、一次识别与用户主动选择的人工恢复。
type captchaLogin struct {
	options *session.Options
	streams *environment.Streams
	input   *bufio.Reader
	loader  captchaLoader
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
			return attempt.Client.Auth().Token(), &session.LoginCleanupError{Cause: err}
		}
		return attempt.Client.Auth().Token(), nil
	}
}

// prepare 在验证码有效期开始之前完成下载和模型加载；拒绝安装时转入人工输入。
func (f *captchaLogin) prepare(ctx context.Context) (captcha.Recognizer, bool, error) {
	manager, config, err := session.ModelResources(f.options)
	if err != nil {
		return nil, false, err
	}
	defer manager.Close()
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

// run 每次最多执行一次 OCR；人工重取挑战须由交互用户明确选择。
func (f *captchaLogin) run(ctx context.Context, username, password string, manual, allowRecovery bool) (result *session.LoginAttempt, resultErr error) {
	var recoveryCause error
	defer func() {
		if resultErr != nil && recoveryCause != nil {
			resultErr = errors.Join(recoveryCause, resultErr)
		}
	}()
	var recognizer captcha.Recognizer
	interactive := f.streams.InIsTerminal && allowRecovery
	if !manual {
		var err error
		recognizer, manual, err = f.prepare(ctx)
		if err != nil {
			if !interactive || ctx.Err() != nil {
				return nil, err
			}
			if recoverErr := f.offerManual(ctx, err); recoverErr != nil {
				return nil, recoverErr
			}
			recoveryCause = err
			manual = true
		}
		if recognizer != nil {
			defer recognizer.Close()
		}
		if manual && !allowRecovery {
			return nil, errors.New(i18n.T("model.install_declined"))
		}
	}
	attempt, err := session.BeginLogin(ctx, f.options)
	if err != nil {
		return nil, err
	}
	var answer string
	if manual {
		answer, err = f.prompt(ctx, attempt)
	} else {
		answer, err = recognizer.Recognize(ctx, attempt.Image())
		if err != nil && interactive && ctx.Err() == nil {
			if recoverErr := f.offerManual(ctx, err); recoverErr != nil {
				return attempt, recoverErr
			}
			recoveryCause = err
			answer, err = f.prompt(ctx, attempt)
			manual = true
		}
	}
	if err != nil {
		return attempt, err
	}
	_, err = attempt.Submit(ctx, username, password, answer)
	if err == nil || manual || !interactive || ctx.Err() != nil {
		return attempt, err
	}
	if recoverErr := f.offerManual(ctx, err); recoverErr != nil {
		return attempt, recoverErr
	}
	recoveryCause = err
	if err := attempt.Remove(); err != nil {
		return nil, err
	}
	attempt, err = session.BeginLogin(ctx, f.options)
	if err != nil {
		return nil, err
	}
	answer, err = f.prompt(ctx, attempt)
	if err != nil {
		return attempt, err
	}
	_, err = attempt.Submit(ctx, username, password, answer)
	return attempt, err
}

// offerManual 保留失败原因，用户拒绝恢复或输入失败时返回完整错误链。
func (f *captchaLogin) offerManual(ctx context.Context, cause error) error {
	if _, err := fmt.Fprintf(f.streams.Err, i18n.T("auth.ocr_manual_prompt"), cause); err != nil {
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

// prompt 展示已经持久化的挑战，保留图片供独立两阶段调用继续使用。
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
