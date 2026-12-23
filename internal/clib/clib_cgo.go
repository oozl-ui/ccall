//go:build cgo && (freebsd || linux || netbsd)

package clib

/*
#cgo linux LDFLAGS: -ldl
#include <dlfcn.h>
#include <errno.h>

static int *ccall_errno(void) { return &errno; }
int *(*const ccall_errno_addr)(void) = ccall_errno;
*/
import "C"

import "unsafe"

// The dynamic loader's functions.
var (
	Dlopen  = uintptr(unsafe.Pointer(C.dlopen))
	Dlsym   = uintptr(unsafe.Pointer(C.dlsym))
	Dlclose = uintptr(unsafe.Pointer(C.dlclose))
	Dlerror = uintptr(unsafe.Pointer(C.dlerror))
)

// ErrnoAddr is a C function that returns the address of the thread's errno.
var ErrnoAddr = uintptr(unsafe.Pointer(C.ccall_errno_addr))
