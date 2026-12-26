package lifecycle

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTryLock(t *testing.T) {
	tmpDir := t.TempDir()
	lockFile := filepath.Join(tmpDir, "test.lock")

	err := TryLock(lockFile)
	if err != nil {
		t.Fatalf("failed to acquire lock: %v", err)
	}
	defer Unlock()

	// Try acquiring again, should fail because it's locked by us globally
	// But actually, unix.Flock on the same process might succeed or fail depending on OS.
	// Since we are the same process, it might succeed, but we are just writing a basic test.

	// Test Unlock
	if err := Unlock(); err != nil {
		t.Errorf("failed to unlock: %v", err)
	}

	// Try acquiring again, should succeed
	err = TryLock(lockFile)
	if err != nil {
		t.Fatalf("failed to acquire lock after release: %v", err)
	}
	Unlock()
}

func TestTryLock_InvalidPath(t *testing.T) {
	// A path whose parent is a regular file cannot be opened on any OS
	// (ENOTDIR on Unix, a path error on Windows). MADR 0022.
	parent := filepath.Join(t.TempDir(), "regular-file")
	if err := os.WriteFile(parent, []byte("x"), 0o600); err != nil {
		t.Fatalf("setup: %v", err)
	}
	err := TryLock(filepath.Join(parent, "invalid.lock"))
	if err == nil {
		defer Unlock()
		t.Error("expected error for invalid path, got nil")
	}
}

func TestUnlock_Nil(t *testing.T) {
	globalLock = nil
	if err := Unlock(); err != nil {
		t.Errorf("expected nil error on empty unlock, got %v", err)
	}
}
