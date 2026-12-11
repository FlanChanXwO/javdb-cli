//go:build !windows

package settings

import (
	"os"

	"golang.org/x/sys/unix"
)

// lockConfig 排他锁定稳定的配置锁文件，进程退出时由系统释放。
func lockConfig(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX)
}

// unlockConfig 结束本次配置事务。
func unlockConfig(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_UN)
}
