//go:build darwin && amd64

package native

import _ "embed"

const libraryName = "libacta_ffi.dylib"

//go:embed darwin_amd64/libacta_ffi.dylib
var library []byte
