package device

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	sdkdevice "github.com/FlanChanXwO/javdb-cli/sdk/device"
)

// credentialsFileMu 防止 Windows 在读取持有句柄时拒绝原子替换，并串行化并发替换。
var credentialsFileMu sync.RWMutex

// credentialsDocument 是 device.json 的磁盘 schema。
type credentialsDocument struct {
	DeviceID     string `json:"device_id"`
	DeviceSecret string `json:"device_secret"`
}

// FileStore 把已登记设备凭据保存为私有 JSON 文件，并实现 SDK 的设备存储接口。
type FileStore struct {
	Path string
}

// Load 读取设备凭据；缺失文件返回零值，损坏、未知字段或空字段显式报错。
func (s *FileStore) Load(_ context.Context) (sdkdevice.Credentials, error) {
	credentialsFileMu.RLock()
	data, err := os.ReadFile(s.Path)
	credentialsFileMu.RUnlock()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return sdkdevice.Credentials{}, nil
		}
		return sdkdevice.Credentials{}, fmt.Errorf("device credentials: read %s: %w", s.Path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var doc credentialsDocument
	if err := decoder.Decode(&doc); err != nil {
		return sdkdevice.Credentials{}, fmt.Errorf("device credentials: decode %s: %w", s.Path, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return sdkdevice.Credentials{}, fmt.Errorf("device credentials: trailing data in %s", s.Path)
	}
	if doc.DeviceID == "" || doc.DeviceSecret == "" {
		return sdkdevice.Credentials{}, fmt.Errorf("device credentials: %s is missing device_id or device_secret", s.Path)
	}
	return sdkdevice.Credentials{DeviceID: doc.DeviceID, DeviceSecret: doc.DeviceSecret}, nil
}

// Save 以同目录私有临时文件写入、同步后原子替换设备凭据文件；失败清理临时文件。
func (s *FileStore) Save(_ context.Context, credentials sdkdevice.Credentials) error {
	if credentials.DeviceID == "" || credentials.DeviceSecret == "" {
		return fmt.Errorf("device credentials: device_id and device_secret are required")
	}
	directory := filepath.Dir(s.Path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("device credentials: mkdir %s: %w", directory, err)
	}
	data, err := json.Marshal(credentialsDocument{DeviceID: credentials.DeviceID, DeviceSecret: credentials.DeviceSecret})
	if err != nil {
		return fmt.Errorf("device credentials: marshal: %w", err)
	}
	file, err := os.CreateTemp(directory, ".device-*.tmp")
	if err != nil {
		return fmt.Errorf("device credentials: create temp in %s: %w", directory, err)
	}
	temporaryPath := file.Name()
	complete := false
	defer func() {
		if complete {
			return
		}
		_ = file.Close()
		_ = os.Remove(temporaryPath)
	}()
	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("device credentials: chmod temp: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("device credentials: write temp: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("device credentials: sync temp: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("device credentials: close temp: %w", err)
	}
	credentialsFileMu.Lock()
	err = os.Rename(temporaryPath, s.Path)
	credentialsFileMu.Unlock()
	if err != nil {
		return fmt.Errorf("device credentials: replace %s: %w", s.Path, err)
	}
	complete = true
	return nil
}
