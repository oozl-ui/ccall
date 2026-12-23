//go:build !cgo && !ccall_purego && ((darwin && !ios) || (linux && !android)) && (amd64 || arm64)

#include "textflag.h"

// The variables the runtime takes its C functions from, as runtime/cgo's Go
// files fill them in: the linker takes a definition with a value over the
// runtime's own, which has none.
#define HOOK(name, fn) \
	DATA	name+0(SB)/8, $fn(SB) \
	GLOBL	name(SB), NOPTR, $8

DATA	runtime·iscgo+0(SB)/1, $1
GLOBL	runtime·iscgo(SB), NOPTR, $1

HOOK(_cgo_init, ccallInit)
HOOK(_cgo_thread_start, ccallThreadStart)
HOOK(_cgo_getstackbound, ccallStackBound)
HOOK(runtime·_cgo_setenv, ccallSetenv)
HOOK(runtime·_cgo_unsetenv, ccallUnsetenv)

// Only code cmd/cgo generates waits for the runtime, and there is none here.
HOOK(_cgo_notify_runtime_init_done, ccallNothing)

// No pthread key is made, so a thread C started gives its M back after each
// callback, rather than when it ends, and nothing calls through crosscall2.
GLOBL	keyCreated<>(SB), NOPTR, $8
HOOK(_cgo_pthread_key_created, keyCreated<>)
DATA	nothing<>+0(SB)/8, $ccallNothing(SB)
GLOBL	nothing<>(SB), RODATA, $8
HOOK(runtime·set_crosscall2, nothing<>)

#ifdef GOOS_linux
HOOK(runtime·_cgo_clearenv, ccallClearenv)
HOOK(syscall·cgo_libc_setegid, ccallSetegid)
HOOK(syscall·cgo_libc_seteuid, ccallSeteuid)
HOOK(syscall·cgo_libc_setgid, ccallSetgid)
HOOK(syscall·cgo_libc_setgroups, ccallSetgroups)
HOOK(syscall·cgo_libc_setregid, ccallSetregid)
HOOK(syscall·cgo_libc_setresgid, ccallSetresgid)
HOOK(syscall·cgo_libc_setresuid, ccallSetresuid)
HOOK(syscall·cgo_libc_setreuid, ccallSetreuid)
HOOK(syscall·cgo_libc_setuid, ccallSetuid)
#endif
