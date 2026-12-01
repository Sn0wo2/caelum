//go:build (linux || darwin) && (amd64 || arm64)

package native

import (
	"fmt"

	"github.com/ebitengine/purego"
)

func open(path string) (func(name string) (uintptr, error), error) {
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("open shared library: %w", err)
	}

	return func(name string) (uintptr, error) { return purego.Dlsym(handle, name) }, nil
}
