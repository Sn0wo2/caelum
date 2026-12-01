//go:build linux && amd64

package native

import _ "embed"

const libraryName = "libacta_ffi.so"

//go:embed linux_amd64/libacta_ffi.so
var library []byte
