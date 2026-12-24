//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd

package gamefile

import "syscall"

func lockFD(fd uintptr) error {
	return syscall.Flock(int(fd), syscall.LOCK_EX|syscall.LOCK_NB)
}
