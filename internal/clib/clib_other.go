//go:build !cgo && (freebsd || netbsd || android) && (amd64 || arm64)

package clib

// Without cgo there is no start-up code for this system here, so say so at
// compile time: set CGO_ENABLED=1.
var Dlopen, Dlsym, Dlclose, Dlerror, ErrnoAddr uintptr = ccall_needs_cgo_on_this_system
