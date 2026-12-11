package settings

import (
	"os"

	"golang.org/x/sys/windows"
)

// lockConfig 排他锁定锁文件首字节，进程退出时由系统释放。
func lockConfig(file *os.File) error {
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{})
}

// unlockConfig 结束本次配置事务。
func unlockConfig(file *os.File) error {
	return windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, &windows.Overlapped{})
}
