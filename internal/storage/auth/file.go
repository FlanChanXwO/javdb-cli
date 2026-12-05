package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Load 读取认证文件；文件不存在时返回空 store。
func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Store{}, nil
		}
		return nil, err
	}
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	return &store, nil
}

// pathMu 串行化同一进程内对认证文件的写入。单次 Save 本身是原子的（临时文件 +
// rename），但"读-改-写"整体不是：两个调用方各自 Load 后各自 Save，后提交的会
// 静默丢掉前一个的改动。Update 与 Save/Commit 共用这把锁，保证这一点。
var pathMu sync.Mutex

// Update 在 path 的最新磁盘内容上执行 fn 并提交结果，整个过程持有写锁。
// 与直接 Open 后 Commit 相比，它不会用调用方手里的旧快照覆盖磁盘上更新的内容。
func Update(path string, fn func(*Store) error) error {
	pathMu.Lock()
	defer pathMu.Unlock()
	store, err := Load(path)
	if err != nil {
		return err
	}
	if err := fn(store); err != nil {
		return err
	}
	return save(path, store)
}

// Save 以原有的临时文件 + rename 方式保存 0600 认证文件。
func Save(path string, store *Store) error {
	pathMu.Lock()
	defer pathMu.Unlock()
	return save(path, store)
}

// save 是 Save 去掉加锁后的实现，供已持锁的 Update 调用。
func save(path string, store *Store) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	temporaryPath := path + ".tmp"
	if err := os.WriteFile(temporaryPath, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

// FileStore 将文件路径与互斥提交操作绑定，供 CLI 使用。
type FileStore struct {
	Path string
}

// Open 加载指定路径的 store；不存在时返回空 store 与已绑定的 FileStore。
func Open(path string) (*FileStore, *Store, error) {
	store, err := Load(path)
	if err != nil {
		return nil, nil, err
	}
	return &FileStore{Path: path}, store, nil
}

// Commit 将 store 保存到绑定路径。提交锁由 pathMu 统一持有，因此同一文件上的
// 多个 FileStore 实例（CLI 与会话各自 Open）不会并发写。
func (f *FileStore) Commit(store *Store) error {
	return Save(f.Path, store)
}
