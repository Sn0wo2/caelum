//go:build !((windows || linux || darwin) && (amd64 || arm64))

package native

import (
	"fmt"
	"runtime"
)

func loadEmbedded() (*API, error) {
	return nil, fmt.Errorf("caelum: no embedded acta library for %s/%s", runtime.GOOS, runtime.GOARCH)
}
