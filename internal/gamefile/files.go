// Package gamefile coordinates the game's shared files across BBS nodes.
package gamefile

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Replace writes a sibling temporary file before attempting to rename it.
// Never unlink the destination on failure.
func Replace(path string, data []byte, mode os.FileMode) error {
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".sherlock-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return rename(f.Name(), path)
}

// The lock must outlive a native hangup. OpenDoors session reservations
// have already expired when ReadInput reports that the caller disconnected.
// Use a stable sibling instead of locking the PLR inode replaced at commit.
const lockPath = "sherlock.lck"

// POSIX record locks are process-wide. A second goroutine must not open
// and close the same lock file while the first holds the lock.
var local sync.Mutex

// WithPlayers serializes a short read or update of player-related files.
func WithPlayers(work func() error) error {
	local.Lock()
	defer local.Unlock()
	deadline := time.Now().Add(10 * time.Second)
	for {
		lock, err := tryLock()
		if err != nil {
			return err
		}
		if lock != nil {
			defer lock.Close()
			return work()
		}
		if time.Now().After(deadline) {
			return errors.New("timed out locking SHERLOCK.PLR")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
