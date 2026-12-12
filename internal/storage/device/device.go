// Package device 持久化稳定设备标识。
package device

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// newUUID 创建随机 UUID。
func newUUID() string { return uuid.NewString() }

// LoadOrCreate returns a stable device uuid from path, creating if missing.
func LoadOrCreate(path string) (string, error) {
	if data, err := os.ReadFile(path); err == nil {
		s := strings.TrimSpace(string(data))
		if s != "" {
			return s, nil
		}
	}
	id := newUUID()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return id, err
	}
	if err := os.WriteFile(path, []byte(id+"\n"), 0o600); err != nil {
		return id, err
	}
	return id, nil
}
