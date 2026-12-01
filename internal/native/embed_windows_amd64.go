//go:build windows && amd64

package native

import _ "embed"

const libraryName = "acta_ffi.dll"

//go:embed windows_amd64/acta_ffi.dll
var library []byte
