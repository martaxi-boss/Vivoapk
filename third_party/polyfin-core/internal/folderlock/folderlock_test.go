package folderlock

import (
	"errors"
	"runtime"
	"testing"
)

// A second holder is refused while the first holds the lock, and Free
// tells it; once released, the lock is free and can be taken again.
func TestLock(t *testing.T) {
	t.Parallel()
	path := File(t.TempDir())
	if free, err := Free(path); err != nil || !free {
		t.Fatalf("Free before any lock = %v, %v", free, err)
	}
	release, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		// flock locks belong to the open file: a second open is a second
		// holder, as another process's would be.
		if _, err := Lock(path); !errors.Is(err, ErrHeld) {
			t.Errorf("second Lock = %v", err)
		}
		if free, err := Free(path); err != nil || free {
			t.Errorf("Free while held = %v, %v", free, err)
		}
	}
	release()
	if free, err := Free(path); err != nil || !free {
		t.Errorf("Free after release = %v, %v", free, err)
	}
	again, err := Lock(path)
	if err != nil {
		t.Fatalf("Lock after release: %v", err)
	}
	again()
}
