package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/FlanChanXwO/javdb-cli/internal/i18n"
	"github.com/pelletier/go-toml/v2"
)

// Document 是 config.toml 的结构化树视图：保存时保留未修改的表、source 数组
// 与未知键的语义值，不再整体重编码 typed struct。
type Document struct {
	tree    map[string]any
	changes []documentChange
}

// documentChange 记录本次显式修改，保存时将它应用到锁内读取的最新配置。
type documentChange struct {
	key    string
	value  any
	remove bool
}

// LoadDocument 读取配置树；文件缺失时为直接写入配置的命令初始化语言。
func LoadDocument(path string) (*Document, error) {
	document := &Document{tree: map[string]any{}}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			document.tree["lang"] = i18n.System()
			return document, nil
		}
		return nil, err
	}
	if err := toml.Unmarshal(data, &document.tree); err != nil {
		return nil, err
	}
	return document, nil
}

// Set 通过点路径写入标量值，必要时创建中间表。
func (d *Document) Set(key string, value any) error {
	if d == nil {
		return errors.New("settings document is nil")
	}
	parts := strings.Split(key, ".")
	if len(parts) == 0 || parts[0] == "" {
		return fmt.Errorf("invalid config key %q", key)
	}
	current := d.tree
	for _, part := range parts[:len(parts)-1] {
		next, exists := current[part]
		if !exists {
			table := map[string]any{}
			current[part] = table
			current = table
			continue
		}
		table, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("config key %q traverses a non-table value", key)
		}
		current = table
	}
	current[parts[len(parts)-1]] = value
	d.changes = append(d.changes, documentChange{key: key, value: value})
	return nil
}

// Delete 通过点路径删除键；键不存在是 no-op。
func (d *Document) Delete(key string) error {
	if d == nil {
		return errors.New("settings document is nil")
	}
	parts := strings.Split(key, ".")
	if len(parts) == 0 || parts[0] == "" {
		return fmt.Errorf("invalid config key %q", key)
	}
	current := d.tree
	for _, part := range parts[:len(parts)-1] {
		next, exists := current[part]
		if !exists {
			d.changes = append(d.changes, documentChange{key: key, remove: true})
			return nil
		}
		table, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("config key %q traverses a non-table value", key)
		}
		current = table
	}
	delete(current, parts[len(parts)-1])
	d.changes = append(d.changes, documentChange{key: key, remove: true})
	return nil
}

// Save 在进程间锁内合并本次修改并原子写回，保留其他调用已保存的配置项。
func (d *Document) Save(path string) (resultErr error) {
	if d == nil {
		return errors.New("settings document is nil")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	// 锁文件保持固定 inode，避免配置原子替换后并发写者锁住不同对象。
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, lock.Close()) }()
	if err := lockConfig(lock); err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, unlockConfig(lock)) }()
	latest, err := LoadDocument(path)
	if err != nil {
		return err
	}
	for _, change := range d.changes {
		if change.remove {
			err = latest.Delete(change.key)
		} else {
			err = latest.Set(change.key, change.value)
		}
		if err != nil {
			return err
		}
	}
	data, err := toml.Marshal(latest.tree)
	if err != nil {
		return fmt.Errorf("encode settings document: %w", err)
	}
	// 在锁内校验最终组合，避免并发写入分别通过校验却产生无效的间隔范围。
	for _, change := range d.changes {
		if strings.HasPrefix(change.key, "captcha.retry.") {
			cfg := struct {
				Captcha CaptchaSettings `toml:"captcha"`
			}{Captcha: defaultCaptchaSettings()}
			if err := toml.Unmarshal(data, &cfg); err != nil {
				return err
			}
			if _, err := cfg.Captcha.Retry.Policy(); err != nil {
				return err
			}
			break
		}
	}
	if err := writeFileAtomic(path, data); err != nil {
		return err
	}
	d.tree, d.changes = latest.tree, nil
	return nil
}

// writeFileAtomic 以同目录临时文件 + rename 原子写 0600 文件。
func writeFileAtomic(path string, data []byte) (resultErr error) {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	closed := false
	defer func() {
		if !closed {
			resultErr = errors.Join(resultErr, temporary.Close())
		}
		if removeErr := os.Remove(temporaryPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) && resultErr == nil {
			resultErr = removeErr
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		closed = true
		return err
	}
	closed = true
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	return nil
}
