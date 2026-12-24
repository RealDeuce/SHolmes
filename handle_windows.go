package main

import "syscall"

func isSocket(handle uintptr) bool {
	var data syscall.WSAData
	if syscall.WSAStartup(0x202, &data) != nil {
		return false
	}
	defer syscall.WSACleanup()
	const soType = 0x1008
	kind, err := syscall.GetsockoptInt(syscall.Handle(handle), syscall.SOL_SOCKET, soType)
	return err == nil && kind == syscall.SOCK_STREAM
}
