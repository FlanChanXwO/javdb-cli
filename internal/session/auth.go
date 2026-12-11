package session

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"

	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/FlanChanXwO/javdb-cli/internal/logging"
	"github.com/FlanChanXwO/javdb-cli/internal/session/authstore"
	"github.com/FlanChanXwO/javdb-cli/internal/storage/auth"
	javdb "github.com/FlanChanXwO/javdb-cli/sdk"
	sdkapierror "github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	sdkauth "github.com/FlanChanXwO/javdb-cli/sdk/auth"
)

// Options 持有单次 CLI 调用的参数与认证状态。
type Options struct {
	Logger *slog.Logger
	Proxy  string
	Host   string
	// CaptchaLogin 由 CLI 注入，负责资源准备、一次识别以及显式人工恢复。
	CaptchaLogin func(context.Context, string, string) (string, error)
	mu           sync.Mutex
	state        *authState
}

type authState struct {
	logger       *slog.Logger
	mu           sync.Mutex
	account      auth.Account
	store        *auth.Store
	file         *auth.FileStore
	auto         bool
	newClient    func() (*Client, error)
	started      bool
	recovered    bool
	done         chan struct{}
	token        string
	err          error
	captchaLogin func(context.Context, string, string) (string, error)
}

// Client 在公共 SDK 上管理 CLI 认证生命周期，恢复后仅重放被拒绝的操作一次。
type Client struct {
	*javdb.Client
	state *authState
}

// LoginError 保留用户操作提示键与完整上游原因。
type LoginError struct {
	Key   string
	Cause error
}

func (e *LoginError) MessageKey() string { return e.Key }
func (e *LoginError) Error() string {
	if e.Cause != nil {
		return i18n.T(e.Key) + " " + e.Cause.Error()
	}
	return i18n.T(e.Key)
}
func (e *LoginError) Unwrap() error { return e.Cause }

// accountState 加载本次调用共享的默认账号和恢复状态。
func (o *Options) accountState() (*authState, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.state != nil {
		return o.state, nil
	}
	file, store, err := authstore.Open()
	if err != nil {
		return nil, err
	}
	account, err := store.Default()
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		return nil, err
	}
	rt, err := resolveRuntime(o)
	if err != nil {
		return nil, err
	}
	logger := o.Logger
	if logger == nil {
		logger, _ = logging.New(io.Discard, "info", "text")
	}
	o.state = &authState{logger: logger, account: account, file: file, store: store, auto: rt.AutoRelogin, token: account.Token, captchaLogin: o.CaptchaLogin, newClient: func() (*Client, error) { return New(o, "") }}
	return o.state, nil
}

// NewWithDefaultToken builds a client using the default account of this invocation.
func NewWithDefaultToken(options *Options) (*Client, error) {
	state, err := options.accountState()
	if err != nil {
		return nil, err
	}
	state.mu.Lock()
	token := state.token
	state.mu.Unlock()
	c, err := New(options, token)
	if err != nil {
		return nil, err
	}
	c.state = state
	return c, nil
}

func (c *Client) requireAccount() error {
	if c.Auth().Token() == "" {
		return &LoginError{Key: "auth.required"}
	}
	return nil
}

// requestContext 将恢复策略附在请求上下文，保留未附策略的登录上下文。
func (c *Client) requestContext(ctx context.Context) context.Context {
	return sdkauth.WithRequestRecovery(ctx, func(send func() error) error { return c.execute(ctx, send) })
}

// execute 执行一个签名请求，并按显式配置共享一次认证恢复。
func (c *Client) execute(ctx context.Context, fn func() error) error {
	hadRecovery := false
	if c.state != nil {
		c.state.mu.Lock()
		hadRecovery = c.state.recovered
		current := c.state.token
		c.state.mu.Unlock()
		if hadRecovery {
			c.Auth().SetToken(current)
		}
	}
	token := c.Auth().Token()
	err := fn()
	if err == nil {
		return nil
	}
	var presented *LoginError
	if errors.As(err, &presented) {
		return err
	}
	var rejected *sdkapierror.AuthRequired
	if !errors.As(err, &rejected) {
		return err
	}
	if token == "" {
		return &LoginError{Key: "auth.required", Cause: err}
	}
	if c.state == nil || !c.state.auto || hadRecovery {
		return &LoginError{Key: "auth.invalid", Cause: err}
	}
	if c.state.account.Password == "" {
		return &LoginError{Key: "auth.no_password", Cause: err}
	}
	if refreshErr := c.refresh(ctx); refreshErr != nil {
		key := "auth.retry_failed"
		var cleanup *LoginCleanupError
		c.state.mu.Lock()
		persisted := c.state.recovered
		c.state.mu.Unlock()
		if persisted && errors.As(refreshErr, &cleanup) {
			key = "auth.cleanup_failed"
		} else if captchaLoginRequired(refreshErr) {
			key = "auth.captcha_required"
		}
		return &LoginError{Key: key, Cause: errors.Join(err, refreshErr)}
	}
	c.state.mu.Lock()
	fresh := c.state.token
	c.state.mu.Unlock()
	c.Auth().SetToken(fresh)
	if retryErr := fn(); retryErr != nil {
		if errors.As(retryErr, &rejected) {
			return &LoginError{Key: "auth.invalid", Cause: retryErr}
		}
		return retryErr
	}
	return nil
}

// refresh 共享同次补登结果，持久化成功后发布新 token；验证码登录由 CLI 回调完成。
func (c *Client) refresh(ctx context.Context) error {
	s := c.state
	s.mu.Lock()
	if s.started {
		done := s.done
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-done:
		}
		s.mu.Lock()
		err := s.err
		s.mu.Unlock()
		return err
	}
	s.started = true
	s.done = make(chan struct{})
	s.mu.Unlock()
	// Login uses a separate client, so no shared request observes a transient empty token.
	logErr := logging.Emit(s.logger, slog.LevelInfo, i18n.T("auth.retry"))
	login, err := s.newClient()
	if logErr != nil {
		err = logErr
	}
	token := ""
	var cleanupErr error
	if err == nil {
		token, err = login.Auth().Login(ctx, s.account.Username, s.account.Password)
		if captchaLoginRequired(err) && s.captchaLogin != nil {
			passwordErr := err
			token, err = s.captchaLogin(ctx, s.account.Username, s.account.Password)
			var cleanup *LoginCleanupError
			if token != "" && errors.As(err, &cleanup) {
				cleanupErr, err = err, nil
			}
			if err != nil {
				err = errors.Join(passwordErr, err)
			}
		}
	}
	if err == nil {
		err = s.store.UpdateToken(s.account.UserID, token)
		if err == nil {
			err = s.file.Commit(s.store)
		}
	}
	s.mu.Lock()
	s.err = errors.Join(err, cleanupErr)
	if err == nil {
		s.token = token
		s.recovered = true
	}
	close(s.done)
	s.mu.Unlock()
	return errors.Join(err, cleanupErr)
}

// captchaLoginRequired 根据上游明确动作识别验证码登录要求。
func captchaLoginRequired(err error) bool {
	var upstream *sdkapierror.Error
	return errors.As(err, &upstream) && upstream.Action == "UpgradeRequired"
}

// WithRequiredAuth performs the local account check before the operation.
func WithRequiredAuth(options *Options, errOut io.Writer, fn func(*Client) error) error {
	if options.Logger == nil && errOut != nil {
		options.Logger, _ = logging.New(errOut, "info", "text")
	}
	c, err := NewRequired(options)
	if err != nil {
		return err
	}
	return fn(c)
}

// WithOptionalAuth permits anonymous requests and honors explicit auto-relogin.
func WithOptionalAuth(options *Options, errOut io.Writer, fn func(*Client) error) error {
	if options.Logger == nil && errOut != nil {
		options.Logger, _ = logging.New(errOut, "info", "text")
	}
	c, err := NewWithDefaultToken(options)
	if err != nil {
		return err
	}
	return fn(c)
}

// NewRequired checks local credentials before network route selection.
func NewRequired(options *Options) (*Client, error) {
	state, err := options.accountState()
	if err != nil {
		return nil, err
	}
	if state.account.Token == "" {
		return nil, &LoginError{Key: "auth.required"}
	}
	return NewWithDefaultToken(options)
}
