package models

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Manager 在指定本机根目录中准备受信资源，网络仅用于清单声明的固定来源。
type Manager struct {
	root     string
	http     *http.Client
	platform string
	proxy    string
	httpOnce sync.Once
	httpErr  error
}

// 下载期限覆盖响应体读取；错误响应超过预算时明确报告超限及已读取的诊断。
const modelDownloadTimeout = 10 * time.Minute
const maxDownloadErrorBytes = 1 << 20

// State 展示模型与共享运行库分别是否已安装。
type State struct {
	Model            Spec   `json:"model"`
	Installed        bool   `json:"installed"`
	RuntimeInstalled bool   `json:"runtime_installed"`
	Path             string `json:"path"`
	RuntimePath      string `json:"runtime_path"`
	Library          string `json:"library"`
}

type receipt struct {
	Reference string     `json:"reference"`
	Resources []Resource `json:"resources"`
}

// New 构造模型资源管理器；代理沿用调用方解析后的配置。
func New(root, proxy string) (*Manager, error) {
	return &Manager{root: root, proxy: proxy, platform: runtime.GOOS + "-" + runtime.GOARCH}, nil
}

// downloadClient 只在需要网络下载时解析代理，保留本地查询、删除与推理的可用性。
func (m *Manager) downloadClient() (*http.Client, error) {
	m.httpOnce.Do(func() {
		if m.http == nil {
			m.http, m.httpErr = newDownloadClient(m.proxy)
		}
	})
	return m.http, m.httpErr
}

// newDownloadClient 创建覆盖响应体读取期限的下载客户端。
func newDownloadClient(proxy string) (*http.Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxy != "" {
		u, err := url.Parse(proxy)
		if err != nil || u.Host == "" {
			return nil, errors.New("invalid model download proxy URL")
		}
		switch u.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return nil, fmt.Errorf("unsupported model download proxy scheme %q", u.Scheme)
		}
		transport.Proxy = http.ProxyURL(u)
	}
	return &http.Client{Transport: transport, Timeout: modelDownloadTimeout}, nil
}

// Close 释放下载连接；不会影响已安装资源。
func (m *Manager) Close() {
	if m.http != nil {
		m.http.CloseIdleConnections()
	}
}

// Inspect 读取安装状态，损坏或不完整的现有资源保留并返回错误。
func (m *Manager) Inspect(ref string) (State, error) {
	s, err := Lookup(ref)
	if err != nil {
		return State{}, err
	}
	r, err := runtimeFor(s, m.platform)
	if err != nil {
		return State{}, err
	}
	state := State{Model: s, Path: m.modelPath(s), RuntimePath: m.runtimePath(r)}
	state.Library = filepath.Join(state.RuntimePath, filepath.FromSlash(r.Library))
	names := make([]string, len(s.Resources))
	for i, resource := range s.Resources {
		names[i] = resource.Name
	}
	state.Installed, err = inspectBundle(state.Path, s.Ref(), s.Resources, names)
	if err != nil {
		return state, err
	}
	state.RuntimeInstalled, err = inspectBundle(state.RuntimePath, s.Runtime+"/"+m.platform, []Resource{r.Resource}, []string{r.Library})
	return state, err
}

// inspectBundle 校验安装记录与当前清单一致，并检查调用所需的真实文件。
func inspectBundle(dir, reference string, resources []Resource, names []string) (bool, error) {
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return false, fmt.Errorf("read installed resource %s: %w", reference, err)
	}
	var installed receipt
	if err := json.Unmarshal(data, &installed); err != nil {
		return false, fmt.Errorf("decode installed resource %s: %w", reference, err)
	}
	if installed.Reference != reference || !sameResources(installed.Resources, resources) {
		return false, fmt.Errorf("installed resource %s differs from the trusted catalog", reference)
	}
	for _, name := range names {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return false, fmt.Errorf("inspect resource %s: %w", name, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return false, fmt.Errorf("resource %s is not a non-empty regular file", name)
		}
		expected := ""
		for _, resource := range resources {
			if resource.Archive == "" && resource.Name == name {
				expected = resource.SHA256
			} else if digest, ok := resource.Files[name]; ok {
				expected = digest
			}
		}
		if expected == "" {
			return false, fmt.Errorf("resource %s has no trusted installed-file digest", name)
		}
		if err := verifyInstalledFile(filepath.Join(dir, filepath.FromSlash(name)), expected); err != nil {
			return false, err
		}
	}
	return true, nil
}

// sameResources 比较不可变的资源身份，旧安装记录可省略后来补齐的大小和解包摘要。
func sameResources(installed, trusted []Resource) bool {
	if len(installed) != len(trusted) {
		return false
	}
	for i, resource := range trusted {
		previous := installed[i]
		if previous.Name != resource.Name || previous.URL != resource.URL || previous.SHA256 != resource.SHA256 || previous.Archive != resource.Archive {
			return false
		}
	}
	return true
}

// verifyInstalledFile 按受信清单校验实际安装文件，归档摘要与动态库摘要分别使用。
func verifyInstalledFile(path, expected string) (resultErr error) {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return err
	}
	if hex.EncodeToString(digest.Sum(nil)) != expected {
		return fmt.Errorf("installed resource %s SHA-256 does not match the trusted catalog", filepath.Base(path))
	}
	return nil
}

// Install 准备一个模型修订及其共享运行库，已安装的完整资源保持原样。
func (m *Manager) Install(ctx context.Context, ref string) (State, error) {
	state, err := m.Inspect(ref)
	if err != nil {
		return state, err
	}
	r, err := runtimeFor(state.Model, m.platform)
	if err != nil {
		return state, err
	}
	if !state.RuntimeInstalled {
		if err := m.installBundle(ctx, state.RuntimePath, state.Model.Runtime+"/"+m.platform, []Resource{r.Resource}, []string{r.Library}); err != nil {
			return state, err
		}
	}
	if !state.Installed {
		names := make([]string, len(state.Model.Resources))
		for i, resource := range state.Model.Resources {
			names[i] = resource.Name
		}
		if err := m.installBundle(ctx, state.Path, ref, state.Model.Resources, names); err != nil {
			return state, err
		}
	}
	state, err = m.Inspect(ref)
	if err == nil && (!state.Installed || !state.RuntimeInstalled) {
		err = fmt.Errorf("resources for %s disappeared during installation (model=%t runtime=%t)", ref, state.Installed, state.RuntimeInstalled)
	}
	return state, err
}

// Remove 删除受信身份对应的模型目录，保留共享运行库和用途绑定。
func (m *Manager) Remove(ref string) error {
	s, err := Lookup(ref)
	if err != nil {
		return err
	}
	return os.RemoveAll(m.modelPath(s))
}

// installBundle 在同文件系统的下载缓存中校验全部内容后一次发布整个资源目录。
func (m *Manager) installBundle(ctx context.Context, target, reference string, resources []Resource, names []string) (resultErr error) {
	cache := filepath.Join(m.root, "cache", "model-downloads")
	if err := os.MkdirAll(cache, 0700); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(cache, "install-")
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, os.RemoveAll(staging)) }()
	dataDir := filepath.Join(staging, "content")
	if err := os.Mkdir(dataDir, 0700); err != nil {
		return err
	}
	for _, resource := range resources {
		file := filepath.Join(staging, resource.Name)
		if err := m.download(ctx, resource, file); err != nil {
			return fmt.Errorf("prepare %s: %w", resource.Name, err)
		}
		if resource.Archive == "" {
			if err := os.Rename(file, filepath.Join(dataDir, resource.Name)); err != nil {
				return err
			}
		} else if err := extract(ctx, file, resource.Archive, dataDir); err != nil {
			return err
		}
	}
	manifest, err := json.MarshalIndent(receipt{Reference: reference, Resources: resources}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dataDir, "manifest.json"), append(manifest, '\n'), 0600); err != nil {
		return err
	}
	if _, err := inspectBundle(dataDir, reference, resources, names); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return err
	}
	if err := os.Rename(dataDir, target); err != nil {
		// 并发进程可以先完成同一不可变修订；只接受与受信清单匹配的完整赢家。
		if complete, checkErr := inspectBundle(target, reference, resources, names); checkErr == nil && complete {
			return nil
		}
		return fmt.Errorf("publish %s: %w", reference, err)
	}
	return nil
}

// download 在解包或加载原生代码前核对嵌入清单中的 SHA-256；摘要仅用于资源完整性。
func (m *Manager) download(ctx context.Context, resource Resource, target string) (resultErr error) {
	var source io.ReadCloser
	if name, ok := strings.CutPrefix(resource.URL, "embedded:"); ok {
		file, err := bundled.Open(name)
		if err != nil {
			return err
		}
		source = file
	} else {
		client, err := m.downloadClient()
		if err != nil {
			return err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, resource.URL, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		source = response.Body
		if response.StatusCode != http.StatusOK {
			body, readErr := io.ReadAll(io.LimitReader(source, maxDownloadErrorBytes+1))
			if len(body) > maxDownloadErrorBytes {
				readErr = errors.Join(readErr, fmt.Errorf("download error response exceeds %d bytes; diagnostic body is incomplete", maxDownloadErrorBytes))
				body = body[:maxDownloadErrorBytes]
			}
			return errors.Join(fmt.Errorf("download %s: %s: %s", resource.Name, response.Status, string(body)), readErr, source.Close())
		}
	}
	defer func() { resultErr = errors.Join(resultErr, source.Close()) }()
	file, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, digest), io.LimitReader(source, resource.Size+1))
	if err != nil {
		return err
	}
	if size != resource.Size {
		return fmt.Errorf("resource %s downloaded %d bytes, expected %d", resource.Name, size, resource.Size)
	}
	if hex.EncodeToString(digest.Sum(nil)) != resource.SHA256 {
		return fmt.Errorf("resource %s SHA-256 does not match the trusted catalog", resource.Name)
	}
	return file.Sync()
}
