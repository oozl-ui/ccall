package clib

// The dynamic loader's functions, by dl.s. They are imported under names of this
// package's own with cgo too: C.dlopen would make a symbol called dlopen, and
// purego has one, so a program with both would not link.
var Dlopen, Dlsym, Dlclose, Dlerror uintptr

// ErrnoAddr is the C function that returns the address of the thread's errno.
var ErrnoAddr uintptr

//go:cgo_import_dynamic ccall_dlopen dlopen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_dlsym dlsym "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_dlclose dlclose "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_dlerror dlerror "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_errno __error "/usr/lib/libSystem.B.dylib"
