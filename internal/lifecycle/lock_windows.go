//go:build windows

package lifecycle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/windows"
)

type windowsLockFile interface {
	Fd() uintptr
	Truncate(size int64) error
	WriteString(value string) (int, error)
	Close() error
}

var (
	globalLock   windowsLockFile
	openLockFile = func(lockPath string) (windowsLockFile, error) {
		return os.OpenFile(filepath.Clean(lockPath), os.O_CREATE|os.O_RDWR, 0o600)
	}
	lockFileEx   = windows.LockFileEx
	unlockFileEx = windows.UnlockFileEx
)

func TryLock(lockPath string) (returnErr error) {
	f, err := openLockFile(lockPath)
	if err != nil {
		return fmt.Errorf("open lock file: %w", err)
	}
	defer func() {
		if returnErr != nil {
			returnErr = errors.Join(returnErr, f.Close())
		}
	}()

	var overlapped windows.Overlapped
	if err := lockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped); err != nil {
		return fmt.Errorf("acquire lock: %w", err)
	}
	if err := f.Truncate(0); err != nil {
		return fmt.Errorf("truncate lock file: %w", err)
	}
	if _, err := f.WriteString(strconv.Itoa(os.Getpid())); err != nil {
		return fmt.Errorf("write lock file: %w", err)
	}

	globalLock = f
	return nil
}

func Unlock() error {
	if globalLock == nil {
		return nil
	}
	f := globalLock
	globalLock = nil
	var overlapped windows.Overlapped
	unlockErr := unlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &overlapped)
	closeErr := f.Close()
	if unlockErr != nil {
		unlockErr = fmt.Errorf("release lock: %w", unlockErr)
	}
	if closeErr != nil {
		closeErr = fmt.Errorf("close lock file: %w", closeErr)
	}
	return errors.Join(unlockErr, closeErr)
}
