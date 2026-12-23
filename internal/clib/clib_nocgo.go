//go:build !cgo && linux && !android && (amd64 || arm64)

package clib

// The dynamic loader's functions, by dl.s.
var Dlopen, Dlsym, Dlclose, Dlerror uintptr

// ErrnoAddr is the C function that returns the address of the thread's errno.
var ErrnoAddr uintptr
