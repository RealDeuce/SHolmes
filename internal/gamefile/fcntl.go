//go:build aix || (solaris && !illumos)

package gamefile

import "syscall"

func lockFD(fd uintptr) error {
	// A zero length locks from offset zero through the end of the file.
	lock := syscall.Flock_t{Type: syscall.F_WRLCK}
	err := syscall.FcntlFlock(fd, syscall.F_SETLK, &lock)
	if err == syscall.EAGAIN || err == syscall.EACCES {
		return syscall.EWOULDBLOCK
	}
	return err
}
