package web

import (
	"sync"
	"testing"
)

// TestTaskRequestKeySeparatesAccounts 验证去重键包含账号身份：两个账号导出同一
// 清单时不能共用同一个任务，否则一个账号会拿到另一个账号的结果。
func TestTaskRequestKeySeparatesAccounts(t *testing.T) {
	params := map[string]string{"id": "abc", "kind": "list"}
	a := taskRequestKey("list-all", params, 11)
	b := taskRequestKey("list-all", params, 22)
	if a == b {
		t.Fatalf("keys for different accounts collide: %q", a)
	}
	if a != taskRequestKey("list-all", map[string]string{"kind": "list", "id": "abc"}, 11) {
		t.Fatal("key must not depend on map iteration order")
	}
}

// TestAddOrGetIsAtomic 验证并发重试只会登记一个任务。查找与登记若分两次加锁，
// 两个同参数请求会同时未命中并各自启动一次抓取。
func TestAddOrGetIsAtomic(t *testing.T) {
	m := newTaskManager()
	const attempts = 32
	var wg sync.WaitGroup
	var mu sync.Mutex
	created := 0
	ids := map[string]bool{}
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snap, existing := m.addOrGet("same-key", &Task{Type: "list-all", Status: "queued", key: "same-key"})
			mu.Lock()
			defer mu.Unlock()
			if !existing {
				created++
			}
			ids[snap.ID] = true
		}()
	}
	wg.Wait()
	if created != 1 {
		t.Fatalf("registered %d tasks for one key, want 1", created)
	}
	if len(ids) != 1 {
		t.Fatalf("attempts observed %d distinct task ids, want 1", len(ids))
	}
	if got := len(m.list()); got != 1 {
		t.Fatalf("manager holds %d tasks, want 1", got)
	}
}

// TestEvictRunsWhenTaskFinishes 验证保留上限在任务进入终态时生效，而不是只在下一次
// 创建任务时才清理。
func TestEvictRunsWhenTaskFinishes(t *testing.T) {
	m := newTaskManager()
	tasks := make([]*Task, 0, taskMaxRetained+5)
	for i := 0; i < taskMaxRetained+5; i++ {
		task := &Task{Type: "list-all", Status: "queued"}
		m.addOrGet("", task)
		tasks = append(tasks, task)
	}
	// Queued tasks are never evicted, so all of them are still retained.
	if got := len(m.list()); got != len(tasks) {
		t.Fatalf("queued tasks retained %d, want %d", got, len(tasks))
	}
	for _, task := range tasks {
		m.update(task, "done", 100, 1, 1, "完成")
	}
	if got := len(m.list()); got > taskMaxRetained {
		t.Fatalf("retained %d finished tasks, want at most %d", got, taskMaxRetained)
	}
}
