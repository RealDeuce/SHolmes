//go:build unix

package main

import "syscall"

func isSocket(handle uintptr) bool {
	kind, err := syscall.GetsockoptInt(int(handle), syscall.SOL_SOCKET, syscall.SO_TYPE)
	return err == nil && kind == syscall.SOCK_STREAM
}
