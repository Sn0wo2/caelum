//go:build windows && arm64

package native

import _ "embed"

const libraryName = "acta_ffi.dll"

//go:embed windows_arm64/acta_ffi.dll
var library []byte
