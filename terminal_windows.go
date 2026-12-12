package caelum

import "golang.org/x/sys/windows"

func terminalSupportsColor(fd uintptr) bool {
	handle := windows.Handle(fd)
	var mode uint32
	if windows.GetConsoleMode(handle, &mode) != nil {
		return false
	}

	const required = windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	return mode&required == required || windows.SetConsoleMode(handle, mode|required) == nil
}
