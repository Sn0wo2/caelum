//go:build darwin && arm64

package native

import _ "embed"

const libraryName = "libacta_ffi.dylib"

//go:embed darwin_arm64/libacta_ffi.dylib
var library []byte
