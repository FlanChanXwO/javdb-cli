// Package client 持有签名 App API 的 HTTP transport 与公共请求处理。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	http "github.com/bogdanfinn/fhttp"

	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/device"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/protocol/httpx"
	"github.com/FlanChanXwO/javdb-cli/internal/javdb/protocol/signature"
	"github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	"github.com/FlanChanXwO/javdb-cli/sdk/auth"
	sdkdevice "github.com/FlanChanXwO/javdb-cli/sdk/device"
	javdbapi "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

// defaultRetries 是普通业务请求的默认重试次数。
const defaultRetries = 2

// Auth actions that mean the bearer token is missing/invalid.
var authActions = map[string]bool{
	"JWTVerificationError": true,
	"Unauthorized":         true,
	"LoginRequired":        true,
	"TokenInvalid":         true,
	"TokenExpired":         true,
}

// Client talks to /api/v1..v4 with X-JD v2 request signatures.
type Client struct {
	http       *httpx.Client
	host       string
	token      string
	tokenMu    sync.RWMutex
	deviceUUID string
	devices    *device.Manager
	lang       string
	public     map[string]string
	retries    int
	// deviceRecovery 让零传输重试的请求也能在 DeviceExpired 后重放一次。
	deviceRecovery bool
}

// New constructs a signed API client.
func New(opts model.Options) (*Client, error) {
	// nil 表示默认重试 2 次；显式 0 表示零重试（测速/探测场景）。负值会让请求循环
	// 跳过所有尝试，必须在分配 HTTP transport 前拒绝。
	retries := defaultRetries
	if opts.Retries != nil {
		if *opts.Retries < 0 {
			return nil, fmt.Errorf("retries must be non-negative")
		}
		retries = *opts.Retries
	}
	if opts.Host == "" {
		opts.Host = model.HostMirror
	}
	opts.Host = strings.TrimRight(opts.Host, "/")
	if opts.Language == "" {
		opts.Language = "en"
	}
	if opts.AppChannel == "" {
		opts.AppChannel = "official"
	}
	if opts.SystemVersion == "" {
		opts.SystemVersion = "13"
	}
	if opts.DeviceModel == "" {
		opts.DeviceModel = "Pixel 6"
	}
	if opts.DeviceName == "" {
		opts.DeviceName = "Pixel"
	}
	if opts.DeviceUUID == "" {
		opts.DeviceUUID = newDeviceUUID()
	}
	hc, err := httpx.New(httpx.Options{Proxy: opts.Proxy, Timeout: opts.Timeout})
	if err != nil {
		return nil, err
	}
	devices := opts.DeviceManager
	if devices == nil {
		devices = device.NewManager(opts.DeviceStore, sdkdevice.Credentials{
			DeviceID:     opts.DeviceID,
			DeviceSecret: opts.DeviceSecret,
		})
	}
	return &Client{
		http:           hc,
		host:           opts.Host,
		token:          opts.Token,
		deviceUUID:     opts.DeviceUUID,
		devices:        devices,
		lang:           opts.Language,
		retries:        retries,
		deviceRecovery: opts.DeviceRecovery,
		public: map[string]string{
			"app_channel":        opts.AppChannel,
			"app_version":        model.AppVersion,
			"app_version_number": model.AppVersionNumber,
			"platform":           "android",
			"system_version":     opts.SystemVersion,
			"device_model":       opts.DeviceModel,
			"device_name":        opts.DeviceName,
			"device_uuid":        opts.DeviceUUID,
		},
	}, nil
}

// SetToken updates the bearer token.
func (c *Client) SetToken(token string) { c.tokenMu.Lock(); defer c.tokenMu.Unlock(); c.token = token }

// Token returns the current bearer token.
func (c *Client) Token() string { c.tokenMu.RLock(); defer c.tokenMu.RUnlock(); return c.token }

// DeviceUUID returns the device id used in public params.
func (c *Client) DeviceUUID() string { return c.deviceUUID }

// Language returns the language used by request headers.
func (c *Client) Language() string { return c.lang }

// CloseIdleConnections 释放短生命周期 client 的空闲连接。
func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

// FetchMedia 获取未经过 App envelope 包装的媒体资源,供 media 包通过 callback 使用。
// ctx 贯穿媒体请求，取消时立即中断网络读取。成功时由调用方负责关闭返回的 body；
// transport 不把媒体响应一次性读入内存,由上层按用途流式消费。
func (c *Client) FetchMedia(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid media URL")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("unsupported media URL scheme %q", u.Scheme)
	}
	resp, err := c.http.GetWithContext(ctx, rawURL, map[string]string{"user-agent": model.UserAgent})
	if err != nil {
		return nil, fmt.Errorf("request media: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		statusErr := fmt.Errorf("media request returned HTTP %d", resp.StatusCode)
		if closeErr := resp.Body.Close(); closeErr != nil {
			return nil, errors.Join(statusErr, fmt.Errorf("close media response after HTTP %d: %w", resp.StatusCode, closeErr))
		}
		return nil, statusErr
	}
	return resp.Body, nil
}

// headers 构造一次 X-JD v2 请求头。deviceID 非空表示已登记设备，使用 x-jd-device
// 与 device_secret 签名；为空表示登记新设备，使用 x-jd-key 与 AppKey 签名。
// body 必须与实际发送的字节一致。
func (c *Client) headers(ctx context.Context, deviceID, secret, method, path, query string, body []byte) (http.Header, error) {
	ts := time.Now().Unix()
	nonce, err := signature.Nonce()
	if err != nil {
		return nil, fmt.Errorf("generate request nonce: %w", err)
	}
	id := deviceID
	if id == "" {
		id = signature.AppKeyID
	}
	h := http.Header{}
	h.Set(signature.HeaderTimestamp, fmt.Sprintf("%d", ts))
	h.Set(signature.HeaderNonce, nonce)
	h.Set(signature.HeaderSign, signature.Sign(id, secret, method, path, query, body, ts, nonce))
	if deviceID == "" {
		h.Set(signature.HeaderKey, signature.AppKeyID)
	} else {
		h.Set(signature.HeaderDevice, deviceID)
	}
	h.Set("accept-language", c.Language())
	if lang, ok := ctx.Value(requestLanguageKey{}).(string); ok && lang != "" {
		h.Set("accept-language", lang)
	}
	h.Set("connection", "keep-alive")
	h.Set("user-agent", model.UserAgent)
	if deviceID != "" {
		if token := c.Token(); token != "" {
			h.Set("authorization", "Bearer "+token)
		}
	}
	return h, nil
}

// registerDevice 向当前 host 登记一台设备并返回服务端签发的凭据。
func (c *Client) registerDevice(ctx context.Context) (sdkdevice.Credentials, error) {
	const path = "/api/v2/devices"
	hdrs, err := c.headers(ctx, "", signature.AppKey, http.MethodPost, path, "", nil)
	if err != nil {
		return sdkdevice.Credentials{}, err
	}
	hm := headerMap(hdrs)
	resp, err := c.http.PostFormWithContext(ctx, c.host+path, nil, hm)
	if err != nil {
		// 登记与其他请求一样属于发送阶段失败，分类后由 request 按传输重试预算处理。
		return sdkdevice.Credentials{}, &requestTransportError{err: err}
	}
	raw, err := decodeResponse(resp)
	if err != nil {
		return sdkdevice.Credentials{}, err
	}
	var data sdkdevice.Credentials
	if err := json.Unmarshal(raw, &data); err != nil {
		return sdkdevice.Credentials{}, fmt.Errorf("decode device registration: %w", err)
	}
	if data.DeviceID == "" || data.DeviceSecret == "" {
		return sdkdevice.Credentials{}, fmt.Errorf("device registration returned incomplete credentials")
	}
	return data, nil
}

// deviceCredentials 返回当前设备凭据，进程内并发请求共享同一组登记结果。
func (c *Client) deviceCredentials(ctx context.Context) (sdkdevice.Credentials, error) {
	return c.devices.Credentials(ctx, c.registerDevice)
}

func headerMap(h http.Header) map[string]string {
	hm := make(map[string]string, len(h))
	for k, vs := range h {
		if len(vs) > 0 {
			hm[k] = vs[0]
		}
	}
	return hm
}

func (c *Client) mergeParams(extra map[string]string) url.Values {
	q := url.Values{}
	for k, v := range c.public {
		q.Set(k, v)
	}
	for k, v := range extra {
		if v == "" {
			continue
		}
		q.Set(k, v)
	}
	return q
}

type envelope struct {
	Success any             `json:"success"`
	Action  string          `json:"action"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func successTruthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case string:
		return t == "1" || strings.EqualFold(t, "true")
	case json.Number:
		n, _ := t.Int64()
		return n != 0
	default:
		return v != nil
	}
}

// doContext 发送一次签名请求。retries 为 0 时单次尝试即返回，不会因退避睡眠污染测速样本；
// 退避期间观察 ctx 取消，避免重试在取消后继续空等。
func (c *Client) doContext(ctx context.Context, method, path string, extra map[string]string, retries int) (json.RawMessage, error) {
	data, _, err := c.doRawContext(ctx, method, path, extra, retries)
	return objectData(data), err
}

// doRawContext 在现有重试策略内保留本次响应及部分数据。
func (c *Client) doRawContext(ctx context.Context, method, path string, extra map[string]string, retries int) (json.RawMessage, javdbapi.RawResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var data json.RawMessage
	var raw javdbapi.RawResponse
	err := auth.RecoverRequest(ctx, func() error {
		var err error
		data, raw, err = c.request(ctx, method, path, extra, retries)
		return err
	})
	return data, raw, err
}

// request 执行签名请求及既有传输重试，认证恢复由外层按请求处理。
// 已登记设备被服务端判定 DeviceExpired 时重新登记一次并用新凭据重签请求，不占用传输重试次数。
func (c *Client) request(ctx context.Context, method, path string, extra map[string]string, retries int) (json.RawMessage, javdbapi.RawResponse, error) {
	deviceRetried := false
	for attempt := 0; ; attempt++ {
		raw, resp, creds, err := c.attempt(ctx, method, path, extra)
		if err == nil {
			return raw, resp, nil
		}
		var apiErr *apierror.Error
		if !deviceRetried && errors.As(err, &apiErr) && apiErr.Action == "DeviceExpired" {
			c.devices.Invalidate(creds)
			deviceRetried = true
			// 单次请求（验证码提交和写操作）不重放已发送的数据；下一请求会用新设备重签。
			// 选线探测靠 DeviceRecovery 重放，但不占用传输重试次数。
			if retries > 0 || c.deviceRecovery {
				attempt--
				continue
			}
			return raw, resp, err
		}
		var transportErr *requestTransportError
		if attempt >= retries || !errors.As(err, &transportErr) || ctx.Err() != nil {
			return raw, resp, err
		}
		select {
		case <-ctx.Done():
			return nil, javdbapi.RawResponse{}, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
		}
	}
}

// attempt 发起一次带设备签名和当前公共参数的请求，返回解码结果与本次使用的凭据。
func (c *Client) attempt(ctx context.Context, method, path string, extra map[string]string) (json.RawMessage, javdbapi.RawResponse, sdkdevice.Credentials, error) {
	params := c.mergeParams(extra)
	u := c.host + path
	query := ""
	var body []byte
	if method == http.MethodPost {
		body = []byte(params.Encode())
	} else {
		query = params.Encode()
	}
	creds, err := c.deviceCredentials(ctx)
	if err != nil {
		return nil, javdbapi.RawResponse{}, creds, fmt.Errorf("device credentials: %w", err)
	}
	hdrs, err := c.headers(ctx, creds.DeviceID, creds.DeviceSecret, method, path, query, body)
	if err != nil {
		return nil, javdbapi.RawResponse{}, creds, err
	}
	hm := headerMap(hdrs)
	var resp *http.Response
	switch method {
	case http.MethodGet, http.MethodDelete:
		full := u
		if query != "" {
			full = u + "?" + query
		}
		if method == http.MethodGet {
			resp, err = c.http.GetWithContext(ctx, full, hm)
		} else {
			resp, err = c.http.DeleteWithContext(ctx, full, hm)
		}
	default: // POST form，body 与签名输入使用同一份编码结果
		hm["content-type"] = "application/x-www-form-urlencoded"
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
		if reqErr != nil {
			return nil, javdbapi.RawResponse{}, creds, reqErr
		}
		for k, v := range hm {
			req.Header.Set(k, v)
		}
		resp, err = c.http.Do(req)
	}
	if err != nil {
		return nil, javdbapi.RawResponse{}, creds, &requestTransportError{err: err}
	}
	raw, rawResp, err := decodeRawResponse(resp)
	return raw, rawResp, creds, err
}

// requestTransportError 标记 HTTP 发送阶段失败，供 request 区分可重试的传输错误与响应解码错误。
type requestTransportError struct{ err error }

func (e *requestTransportError) Error() string { return e.err.Error() }
func (e *requestTransportError) Unwrap() error { return e.err }

// decodeResponse 读取响应信封并保留上游认证错误与原有解码语义。
func decodeResponse(resp *http.Response) (json.RawMessage, error) {
	data, _, err := decodeRawResponse(resp)
	return objectData(data), err
}

// decodeRawResponse 在业务信封解码前保存响应字节和完整 header。
func decodeRawResponse(resp *http.Response) (json.RawMessage, javdbapi.RawResponse, error) {
	raw := javdbapi.RawResponse{StatusCode: resp.StatusCode, Header: stdhttp.Header(resp.Header).Clone()}
	body, readErr := io.ReadAll(resp.Body)
	raw.Body = body
	closeErr := resp.Body.Close()
	var env envelope
	decodeErr := json.Unmarshal(body, &env)
	var statusErr error
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		statusErr = fmt.Errorf("http %d", resp.StatusCode)
	}
	if decodeErr != nil {
		if len(env.Data) == 0 {
			env.Data = receivedEnvelopeData(body)
		}
		return env.Data, raw, errors.Join(statusErr, readErr, closeErr, fmt.Errorf("decode: %w", decodeErr))
	}
	var businessErr error
	if !successTruthy(env.Success) {
		ae := apierror.Error{Action: env.Action, Message: env.Message}
		if authActions[env.Action] {
			businessErr = &apierror.AuthRequired{API: ae}
		} else {
			businessErr = &ae
		}
	}
	return env.Data, raw, errors.Join(statusErr, readErr, closeErr, businessErr)
}

// receivedEnvelopeData 提取非法或截断位置前已完整解析的 data 字段。
func receivedEnvelopeData(body []byte) json.RawMessage {
	decoder := json.NewDecoder(bytes.NewReader(body))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return nil
	}
	var data json.RawMessage
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			break
		}
		var field json.RawMessage
		if err := decoder.Decode(&field); err != nil {
			break
		}
		if strings.EqualFold(key.(string), "data") {
			data = field
		}
	}
	return data
}

// objectData 维持普通端点对缺失或 null 信封数据的空对象解码约定。
func objectData(data json.RawMessage) json.RawMessage {
	if len(data) == 0 || string(data) == "null" {
		return json.RawMessage("{}")
	}
	return data
}

// GetRawContext 返回签名请求的原始 HTTP 响应与信封 data，沿用现有重试策略。
func (c *Client) GetRawContext(ctx context.Context, path string, params map[string]string) (json.RawMessage, javdbapi.RawResponse, error) {
	return c.doRawContext(ctx, http.MethodGet, path, params, c.retries)
}

// GetJSONContext 执行签名 GET，解码已收到的数据并保留请求或响应错误。
func (c *Client) GetJSONContext(ctx context.Context, path string, params map[string]string, dest any) error {
	raw, _, err := c.GetRawContext(ctx, path, params)
	if dest == nil || (err != nil && len(raw) == 0) {
		return err
	}
	if err == nil {
		raw = objectData(raw)
	}
	if decodeErr := json.Unmarshal(raw, dest); decodeErr != nil {
		return errors.Join(err, decodeErr)
	}
	return err
}

// PostFormJSONContext performs a signed POST form with an explicit context.
func (c *Client) PostFormJSONContext(ctx context.Context, path string, form map[string]string, dest any) error {
	raw, err := c.doContext(ctx, http.MethodPost, path, form, c.retries)
	if err != nil {
		return err
	}
	if dest == nil {
		return nil
	}
	return json.Unmarshal(raw, dest)
}

// PostFormJSONOnceContext 提交单次签名 POST 表单，不在传输错误后自动重试。
func (c *Client) PostFormJSONOnceContext(ctx context.Context, path string, form map[string]string, dest any) error {
	raw, err := c.doContext(ctx, http.MethodPost, path, form, 0)
	if err != nil {
		return err
	}
	if dest == nil {
		return nil
	}
	return json.Unmarshal(raw, dest)
}

// DeleteOnceContext 发送签名 DELETE，传输失败时不重发。
func (c *Client) DeleteOnceContext(ctx context.Context, path string) error {
	_, err := c.doContext(ctx, http.MethodDelete, path, nil, 0)
	return err
}

// requestLanguageKey 把单次目录请求语言隔离于共享客户端状态。
type requestLanguageKey struct{}

// GetJSONLanguageContext 仅为本次请求选择语言，避免并发请求互相覆盖。
func GetJSONLanguageContext(c *Client, ctx context.Context, path string, params map[string]string, lang string, dest any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return c.GetJSONContext(context.WithValue(ctx, requestLanguageKey{}, lang), path, params, dest)
}
