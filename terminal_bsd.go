//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package caelum

import "golang.org/x/sys/unix"

func terminalSupportsColor(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TIOCGETA)
	return err == nil
}
