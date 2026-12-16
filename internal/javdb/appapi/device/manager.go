// Package device 管理已登记设备凭据的加载、登记与跨请求共享。
package device

import (
	"context"
	"sync"

	sdkdevice "github.com/FlanChanXwO/javdb-cli/sdk/device"
)

// RegisterFunc 向服务端登记一台新设备并返回服务端签发的凭据。
type RegisterFunc func(ctx context.Context) (sdkdevice.Credentials, error)

// Manager 串行化设备凭据的加载和登记，同一实例的并发请求共享一次登记结果。
type Manager struct {
	mu          sync.Mutex
	creds       sdkdevice.Credentials
	valid       bool
	stale       bool // 当前存储中的设备已被服务端判定失效，需重新登记后覆盖
	store       sdkdevice.Store
	registering bool
	done        chan struct{}
}

// NewManager 返回使用给定持久化存储与预置凭据的管理器；预置凭据非空时不再读取存储或登记。
func NewManager(store sdkdevice.Store, preset sdkdevice.Credentials) *Manager {
	return &Manager{creds: preset, valid: preset.DeviceID != "" && preset.DeviceSecret != "", store: store}
}

// Credentials 返回有效设备凭据。首次调用先读取存储，缺失时执行 register 并保存结果；
// 并发调用共享同一次加载或登记，等待方可在自己的 ctx 取消时返回。register 返回不完整凭据时
// 显式失败，不进入重试循环。
func (m *Manager) Credentials(ctx context.Context, register RegisterFunc) (sdkdevice.Credentials, error) {
	for {
		m.mu.Lock()
		if m.valid {
			creds := m.creds
			m.mu.Unlock()
			return creds, nil
		}
		if m.registering {
			done := m.done
			m.mu.Unlock()
			select {
			case <-ctx.Done():
				return sdkdevice.Credentials{}, ctx.Err()
			case <-done:
			}
			continue
		}
		m.registering = true
		m.done = make(chan struct{})
		stale := m.stale
		m.mu.Unlock()

		creds, err := m.loadOrRegister(ctx, stale, register)
		if err == nil && (creds.DeviceID == "" || creds.DeviceSecret == "") {
			err = &missingCredentialsError{}
		}

		m.mu.Lock()
		if err == nil {
			m.creds = creds
			m.valid = true
			m.stale = false
		}
		close(m.done)
		m.registering = false
		m.mu.Unlock()

		if err != nil {
			return sdkdevice.Credentials{}, err
		}
		return creds, nil
	}
}

// Invalidate 让与给定凭据相同的当前设备失效；下次 Credentials 跳过存储读取并重新登记。
func (m *Manager) Invalidate(credentials sdkdevice.Credentials) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.valid && m.creds == credentials {
		m.valid = false
		m.creds = sdkdevice.Credentials{}
		m.stale = true
	}
}

// loadOrRegister 先读取持久化凭据；stale、存储缺失或缺失字段时登记并写回存储。
func (m *Manager) loadOrRegister(ctx context.Context, stale bool, register RegisterFunc) (sdkdevice.Credentials, error) {
	if m.store != nil && !stale {
		creds, err := m.store.Load(ctx)
		if err != nil {
			return sdkdevice.Credentials{}, err
		}
		if creds.DeviceID != "" && creds.DeviceSecret != "" {
			return creds, nil
		}
	}
	creds, err := register(ctx)
	if err != nil {
		return sdkdevice.Credentials{}, err
	}
	if creds.DeviceID == "" || creds.DeviceSecret == "" {
		return sdkdevice.Credentials{}, &missingCredentialsError{}
	}
	if m.store != nil {
		if err := m.store.Save(ctx, creds); err != nil {
			return sdkdevice.Credentials{}, err
		}
	}
	return creds, nil
}

// missingCredentialsError 表示登记响应缺少 device_id 或 device_secret。
type missingCredentialsError struct{}

func (*missingCredentialsError) Error() string {
	return "device registration returned incomplete credentials"
}
