//go:build unix

package gamefile

import (
	"os"
	"syscall"
)

// A nil file and nil error mean another node currently holds the lock.
func tryLock() (*os.File, error) {
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = lockFD(f.Fd()); err != nil {
		f.Close()
		if err == syscall.EWOULDBLOCK || err == syscall.EINTR {
			return nil, nil
		}
		return nil, err
	}
	return f, nil
}

func rename(from, to string) error { return os.Rename(from, to) }
