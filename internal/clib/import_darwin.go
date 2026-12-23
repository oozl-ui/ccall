//go:build !cgo && !ios && (amd64 || arm64)

package clib

//go:cgo_import_dynamic ccall_abort abort "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_free free "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_malloc malloc "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_nanosleep nanosleep "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_setenv setenv "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_sigfillset sigfillset "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_strerror strerror "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_strlen strlen "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_unsetenv unsetenv "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_write write "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_attr_destroy pthread_attr_destroy "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_attr_init pthread_attr_init "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_attr_setdetachstate pthread_attr_setdetachstate "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_attr_setstacksize pthread_attr_setstacksize "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_create pthread_create "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_get_stackaddr_np pthread_get_stackaddr_np "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_get_stacksize_np pthread_get_stacksize_np "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_self pthread_self "/usr/lib/libSystem.B.dylib"
//go:cgo_import_dynamic ccall_pthread_sigmask pthread_sigmask "/usr/lib/libSystem.B.dylib"

//go:cgo_import_dynamic _ _ "/usr/lib/libSystem.B.dylib"
