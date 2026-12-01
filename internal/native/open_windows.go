//go:build amd64 || arm64

package native

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func open(path string) (func(name string) (uintptr, error), error) {
	handle, err := windows.LoadLibraryEx(path, 0, windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR|windows.LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)
	if err != nil {
		return nil, fmt.Errorf("LoadLibraryExW: %w", err)
	}

	return func(name string) (uintptr, error) { return windows.GetProcAddress(handle, name) }, nil
}
