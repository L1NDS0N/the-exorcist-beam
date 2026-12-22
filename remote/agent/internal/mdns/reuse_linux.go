//go:build linux

package mdns

import "syscall"

// O Android já tem o mdnsd ouvindo na 5353; compartilha a porta com ele.
func reuse(network, address string, c syscall.RawConn) error {
	var serr error
	err := c.Control(func(fd uintptr) {
		serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
		if serr == nil {
			serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, 15 /* SO_REUSEPORT */, 1)
		}
	})
	if err != nil {
		return err
	}
	return serr
}
