//go:build !cgo && linux && !android && (amd64 || arm64)

package clib

// The dynamic linker resolves these before the program starts. libdl and
// libpthread are part of libc since glibc 2.34, which keeps both as empty
// libraries of the old names, so the old names serve every glibc.

//go:cgo_import_dynamic ccall_dlopen dlopen "libdl.so.2"
//go:cgo_import_dynamic ccall_dlsym dlsym "libdl.so.2"
//go:cgo_import_dynamic ccall_dlclose dlclose "libdl.so.2"
//go:cgo_import_dynamic ccall_dlerror dlerror "libdl.so.2"
//go:cgo_import_dynamic ccall_abort abort "libc.so.6"
//go:cgo_import_dynamic ccall_clearenv clearenv "libc.so.6"
//go:cgo_import_dynamic ccall_errno __errno_location "libc.so.6"
//go:cgo_import_dynamic ccall_free free "libc.so.6"
//go:cgo_import_dynamic ccall_malloc malloc "libc.so.6"
//go:cgo_import_dynamic ccall_nanosleep nanosleep "libc.so.6"
//go:cgo_import_dynamic ccall_setenv setenv "libc.so.6"
//go:cgo_import_dynamic ccall_sigfillset sigfillset "libc.so.6"
//go:cgo_import_dynamic ccall_strerror strerror "libc.so.6"
//go:cgo_import_dynamic ccall_strlen strlen "libc.so.6"
//go:cgo_import_dynamic ccall_unsetenv unsetenv "libc.so.6"
//go:cgo_import_dynamic ccall_write write "libc.so.6"
//go:cgo_import_dynamic ccall_setegid setegid "libc.so.6"
//go:cgo_import_dynamic ccall_seteuid seteuid "libc.so.6"
//go:cgo_import_dynamic ccall_setgid setgid "libc.so.6"
//go:cgo_import_dynamic ccall_setgroups setgroups "libc.so.6"
//go:cgo_import_dynamic ccall_setregid setregid "libc.so.6"
//go:cgo_import_dynamic ccall_setresgid setresgid "libc.so.6"
//go:cgo_import_dynamic ccall_setresuid setresuid "libc.so.6"
//go:cgo_import_dynamic ccall_setreuid setreuid "libc.so.6"
//go:cgo_import_dynamic ccall_setuid setuid "libc.so.6"
//go:cgo_import_dynamic ccall_pthread_attr_destroy pthread_attr_destroy "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_attr_getstack pthread_attr_getstack "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_attr_getstacksize pthread_attr_getstacksize "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_attr_init pthread_attr_init "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_attr_setdetachstate pthread_attr_setdetachstate "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_create pthread_create "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_getattr_np pthread_getattr_np "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_self pthread_self "libpthread.so.0"
//go:cgo_import_dynamic ccall_pthread_sigmask pthread_sigmask "libpthread.so.0"

//go:cgo_import_dynamic _ _ "libc.so.6"
//go:cgo_import_dynamic _ _ "libdl.so.2"
//go:cgo_import_dynamic _ _ "libpthread.so.0"
