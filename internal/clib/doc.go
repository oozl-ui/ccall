// Package clib is the C library's side of ccall: the addresses of the dynamic
// loader's functions, and, in a program built without cgo, what the Go runtime
// needs before it can call C at all.
//
// With cgo that is runtime/cgo, which this package imports by using cgo itself.
// Without cgo it is the assembly here. The runtime makes a C call
// only when it was started as a program with C in it: when threads are made by
// the C library, which gives each its thread-local storage, and the runtime
// knows where each thread's C stack is. It takes the functions that do so from
// variables that runtime/cgo fills in: _cgo_init, _cgo_thread_start and a few
// more. hooks.s fills in the same ones. It does what runtime/cgo's C
// does, and is written in assembly because some of it runs before the Go
// runtime does, or on a thread that has no goroutine yet, where compiled Go
// has no stack check, no race detector and no write barrier to stand on.
//
// runtime/cgo is the reference: gcc_unix.c, gcc_libinit_unix.c, pthread_unix.c,
// gcc_setenv.c and linux_syscall.c. A new Go release that changes what the
// runtime asks of it changes this package too; TestRuntimeAsks lists what that
// is and fails when it is something new.
//
// A program has room for one such package. One that also imports
// github.com/ebitengine/purego, which brings its own, does not link without
// cgo: "duplicated definition of symbol", naming both. The build tag
// ccall_purego leaves these variables to purego then. With cgo there is only
// runtime/cgo, and no such choice to make.
package clib
