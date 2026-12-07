//go:build windows

package lifecycle

import (
	"errors"
	"os"
	"strconv"
	"testing"

	"golang.org/x/sys/windows"
)

type fakeWindowsLock struct {
	openErr      error
	lockErr      error
	truncateErr  error
	writeErr     error
	unlockErr    error
	closeErr     error
	closeCalls   int
	writtenValue string
}

func (f *fakeWindowsLock) Fd() uintptr          { return 1 }
func (f *fakeWindowsLock) Truncate(int64) error { return f.truncateErr }
func (f *fakeWindowsLock) WriteString(value string) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	f.writtenValue = value
	return len(value), nil
}
func (f *fakeWindowsLock) Close() error {
	f.closeCalls++
	return f.closeErr
}

func TestWindowsLockErrors(t *testing.T) {
	openFailure := errors.New("open")
	lockFailure := errors.New("lock")
	truncateFailure := errors.New("truncate")
	writeFailure := errors.New("write")
	closeFailure := errors.New("close")
	unlockFailure := errors.New("unlock")

	for _, tc := range []struct {
		name string
		fake *fakeWindowsLock
		want []error
	}{
		{name: "open", fake: &fakeWindowsLock{openErr: openFailure}, want: []error{openFailure}},
		{name: "lock and cleanup", fake: &fakeWindowsLock{lockErr: lockFailure, closeErr: closeFailure}, want: []error{lockFailure, closeFailure}},
		{name: "truncate and cleanup", fake: &fakeWindowsLock{truncateErr: truncateFailure, closeErr: closeFailure}, want: []error{truncateFailure, closeFailure}},
		{name: "write and cleanup", fake: &fakeWindowsLock{writeErr: writeFailure, closeErr: closeFailure}, want: []error{writeFailure, closeFailure}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := tc.fake
			oldOpen, oldLock := openLockFile, lockFileEx
			t.Cleanup(func() {
				openLockFile, lockFileEx = oldOpen, oldLock
				globalLock = nil
			})
			globalLock = nil
			openLockFile = func(string) (windowsLockFile, error) {
				if fake.openErr != nil {
					return nil, fake.openErr
				}
				return fake, nil
			}
			lockFileEx = func(windows.Handle, uint32, uint32, uint32, uint32, *windows.Overlapped) error {
				return fake.lockErr
			}
			err := TryLock("test.lock")
			for _, want := range tc.want {
				if !errors.Is(err, want) {
					t.Errorf("TryLock error=%v, want cause %v", err, want)
				}
			}
			if globalLock != nil {
				t.Error("failed setup retained globalLock")
			}
			wantCloses := 1
			if fake.openErr != nil {
				wantCloses = 0
			}
			if fake.closeCalls != wantCloses {
				t.Errorf("close calls=%d, want %d", fake.closeCalls, wantCloses)
			}
		})
	}

	t.Run("success and release errors", func(t *testing.T) {
		fake := &fakeWindowsLock{unlockErr: unlockFailure, closeErr: closeFailure}
		oldOpen, oldLock, oldUnlock := openLockFile, lockFileEx, unlockFileEx
		t.Cleanup(func() {
			openLockFile, lockFileEx, unlockFileEx = oldOpen, oldLock, oldUnlock
			globalLock = nil
		})
		globalLock = nil
		openLockFile = func(string) (windowsLockFile, error) { return fake, nil }
		lockFileEx = func(windows.Handle, uint32, uint32, uint32, uint32, *windows.Overlapped) error { return nil }
		unlockFileEx = func(windows.Handle, uint32, uint32, uint32, *windows.Overlapped) error { return fake.unlockErr }
		if err := TryLock("test.lock"); err != nil {
			t.Fatal(err)
		}
		if globalLock != fake || fake.writtenValue != strconv.Itoa(os.Getpid()) {
			t.Fatalf("setup: global=%v written=%q", globalLock, fake.writtenValue)
		}
		err := Unlock()
		for _, want := range []error{unlockFailure, closeFailure} {
			if !errors.Is(err, want) {
				t.Errorf("Unlock error=%v, want cause %v", err, want)
			}
		}
		if globalLock != nil || fake.closeCalls != 1 {
			t.Fatalf("release: global=%v closes=%d", globalLock, fake.closeCalls)
		}
		if err := Unlock(); err != nil || fake.closeCalls != 1 {
			t.Fatalf("second release: err=%v closes=%d", err, fake.closeCalls)
		}
	})
}
