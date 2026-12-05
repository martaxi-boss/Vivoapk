// Package folderlock keeps a second Polyfin off a data folder: Polyfin
// Desktop, and polyfin serve when it runs its own database, hold the lock
// of the folder's lock file while they run. Two of them on one folder
// would run one PostgreSQL cluster, each setting the server role's
// password of its own start and locking the other out.
package folderlock

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ErrHeld is a data folder another Polyfin runs on.
var ErrHeld = errors.New("another Polyfin runs on this data folder")

// File is the lock file of the data folder dir. Its name is the one
// Polyfin Desktop gave it first: an app and a server on one folder keep
// each other off it.
func File(dir string) string { return filepath.Join(dir, "desktop.lock") }

// Lock takes the lock of path, which the system releases when the
// process ends, however it ends: ErrHeld while another holds it, and a
// release otherwise.
func Lock(path string) (release func(), err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(file); err != nil {
		file.Close()
		return nil, err
	}
	var once sync.Once
	return func() { once.Do(func() { file.Close() }) }, nil
}

// Free tells whether no process holds the lock of path, taking it for a
// moment. A missing file, or data folder, is held by none.
func Free(path string) (bool, error) {
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer file.Close()
	err = lockFile(file)
	if errors.Is(err, ErrHeld) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// At once, for a process starting meanwhile: Windows may release the
	// lock of a closed file later.
	return true, unlockFile(file)
}
