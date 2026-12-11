// Package client 持有签名 App API 的 HTTP transport 与公共请求处理。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	stdhttp "net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	http "github.com/bogdanfinn/fhttp"

	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/appapi/model"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/protocol/httpx"
	"github.com/FlanChanXwO/javdb-cli/internal/sources/javdb/protocol/signature"
	contractapierror "github.com/FlanChanXwO/javdb-cli/sdk/apierror"
	"github.com/FlanChanXwO/javdb-cli/sdk/auth"
	native "github.com/FlanChanXwO/javdb-cli/sdk/javdb"
)

const (
	AppVersion       = model.AppVersion
	AppVersionNumber = model.AppVersionNumber
	UserAgent        = model.UserAgent
	HostMirror       = model.HostMirror
	HostMain         = model.HostMain

	// defaultRetries 是普通业务请求的默认重试次数。
	defaultRetries = 2
)

// Auth actions that mean the bearer token is missing/invalid.
var authActions = map[string]bool{
	"JWTVerificationError": true,
	"Unauthorized":         true,
	"LoginRequired":        true,
	"TokenInvalid":         true,
	"TokenExpired":         true,
}

// Client talks to /api/v1..v4 with jdsignature.
type Client struct {
	http       *httpx.Client
	host       string
	token      string
	tokenMu    sync.RWMutex
	deviceUUID string
	lang       string
	public     map[string]string
	retries    int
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
		opts.Host = HostMirror
	}
	opts.Host = strings.TrimRight(opts.Host, "/")
	if opts.Lang == "" {
		opts.Lang = "en"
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
	return &Client{
		http:       hc,
		host:       opts.Host,
		token:      opts.Token,
		deviceUUID: opts.DeviceUUID,
		lang:       opts.Lang,
		retries:    retries,
		public: map[string]string{
			"app_channel":        opts.AppChannel,
			"app_version":        AppVersion,
			"app_version_number": AppVersionNumber,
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
	resp, err := c.http.GetWithContext(ctx, rawURL, map[string]string{"user-agent": UserAgent})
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

func (c *Client) headers(ts int64) http.Header {
	h := http.Header{}
	h.Set("jdsignature", signature.Sign(ts))
	h.Set("accept-language", c.Language())
	h.Set("connection", "keep-alive")
	h.Set("user-agent", UserAgent)
	if token := c.Token(); token != "" {
		h.Set("authorization", "Bearer "+token)
	}
	// Order-ish: fhttp uses http.Header map; ok for this API.
	return h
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
func (c *Client) doRawContext(ctx context.Context, method, path string, extra map[string]string, retries int) (json.RawMessage, native.RawResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var data json.RawMessage
	var raw native.RawResponse
	err := auth.RecoverRequest(ctx, func() error {
		var err error
		data, raw, err = c.request(ctx, method, path, extra, retries)
		return err
	})
	return data, raw, err
}

// request 执行签名请求及既有传输重试，认证恢复由外层按请求处理。
func (c *Client) request(ctx context.Context, method, path string, extra map[string]string, retries int) (json.RawMessage, native.RawResponse, error) {
	var last error
	for attempt := 0; attempt <= retries; attempt++ {
		ts := time.Now().Unix()
		params := c.mergeParams(extra)
		u := c.host + path
		var resp *http.Response
		var err error
		hdrs := c.headers(ts)
		if lang, ok := ctx.Value(requestLanguageKey{}).(string); ok && lang != "" {
			hdrs.Set("accept-language", lang)
		}
		// Convert header to map for httpx helpers when needed
		hm := map[string]string{}
		for k, vs := range hdrs {
			if len(vs) > 0 {
				hm[k] = vs[0]
			}
		}

		switch method {
		case http.MethodGet, http.MethodDelete:
			full := u
			if enc := params.Encode(); enc != "" {
				full = u + "?" + enc
			}
			if method == http.MethodGet {
				resp, err = c.http.GetWithContext(ctx, full, hm)
			} else {
				resp, err = c.http.DeleteWithContext(ctx, full, hm)
			}
		default: // POST form
			resp, err = c.http.PostFormWithContext(ctx, u, params, hm)
		}
		if err != nil {
			last = err
			if attempt < retries {
				select {
				case <-ctx.Done():
					return nil, native.RawResponse{}, ctx.Err()
				case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
				}
				continue
			}
			return nil, native.RawResponse{}, err
		}
		return decodeRawResponse(resp)
	}
	return nil, native.RawResponse{}, last
}

// decodeResponse 读取响应信封并保留上游认证错误与原有解码语义。
func decodeResponse(resp *http.Response) (json.RawMessage, error) {
	data, _, err := decodeRawResponse(resp)
	return objectData(data), err
}

// decodeRawResponse 在业务信封解码前保存响应字节和完整 header。
func decodeRawResponse(resp *http.Response) (json.RawMessage, native.RawResponse, error) {
	raw := native.RawResponse{StatusCode: resp.StatusCode, Header: stdhttp.Header(resp.Header).Clone()}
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
		if readErr != nil && len(env.Data) == 0 {
			env.Data = receivedEnvelopeData(body)
		}
		return env.Data, raw, errors.Join(statusErr, readErr, closeErr, fmt.Errorf("decode: %w", decodeErr))
	}
	var businessErr error
	if !successTruthy(env.Success) {
		ae := contractapierror.Error{Action: env.Action, Message: env.Message}
		if authActions[env.Action] {
			businessErr = &contractapierror.AuthRequired{API: ae}
		} else {
			businessErr = &ae
		}
	}
	return env.Data, raw, errors.Join(statusErr, readErr, closeErr, businessErr)
}

// receivedEnvelopeData 提取截断位置前完整解析的 data 字段，保留原始 JSON。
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
func (c *Client) GetRawContext(ctx context.Context, path string, params map[string]string) (json.RawMessage, native.RawResponse, error) {
	return c.doRawContext(ctx, http.MethodGet, path, params, c.retries)
}

// PostMultipartJSONContext 提交签名 multipart 请求，复用公共参数和响应错误解析。
// 验证码随挑战消费，本次提交只发送一次，避免网络重试重放同一个答案。
func (c *Client) PostMultipartJSONContext(ctx context.Context, path string, form map[string]string, dest any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	// 1. 合并公共字段并完整编码 multipart，再生成对应的请求头。
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, values := range c.mergeParams(form) {
		for _, value := range values {
			if err := writer.WriteField(key, value); err != nil {
				return err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}

	// 2. 验证码只提交一次，保留取消和传输错误。
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+path, &body)
	if err != nil {
		return err
	}
	req.Header = c.headers(time.Now().Unix())
	req.Header.Set("content-type", writer.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}

	// 3. 复用信封与认证错误解码，再按调用方需要解析结果。
	raw, err := decodeResponse(resp)
	if err != nil {
		return err
	}
	if dest == nil {
		return nil
	}
	return json.Unmarshal(raw, dest)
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
