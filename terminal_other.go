//go:build !(windows || linux || darwin || dragonfly || freebsd || netbsd || openbsd)

package caelum

func terminalSupportsColor(uintptr) bool {
	return false
}
