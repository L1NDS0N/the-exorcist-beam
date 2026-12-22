//go:build !linux

package mdns

import "syscall"

func reuse(network, address string, c syscall.RawConn) error { return nil }
