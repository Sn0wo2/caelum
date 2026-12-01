//go:build linux && arm64

package native

import _ "embed"

const libraryName = "libacta_ffi.so"

//go:embed linux_arm64/libacta_ffi.so
var library []byte
