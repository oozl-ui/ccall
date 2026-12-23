//go:build !cgo && ((darwin && !ios) || (linux && !android))

#include "textflag.h"
#include "start.h"

// These follow C's calling convention, which AAPCS64 and Apple's arm64 share
// for what is passed here: arguments and result in R0 to R7, R19 to R29 and F8
// to F15 kept, the stack 16-byte aligned. R27 is also the assembler's scratch
// register for a symbol's address, so a function that names data saves it.

TEXT ccallNothing(SB), NOSPLIT|NOFRAME, $0
	RET

// void ccallInit(G *g, void (*setg)(void*)): rt0_go calls it on the main thread
// before anything else of the runtime runs. It keeps setg for the threads to
// come and sets g's stack.lo, the first word of a G. When the bounds are not to
// be had, as without /proc on linux, it is 0, and no stack is ever found to be
// too deep.
TEXT ccallInit(SB), NOSPLIT|NOFRAME, $0
	SUB	$48, RSP
	STP	(R29, R30), 0(RSP)
	STP	(R19, R27), 16(RSP)
	MOVD	R0, R19
	MOVD	R1, setg<>(SB)
	ADD	$32, RSP, R0
	BL	ccallStackBound(SB)
	MOVD	32(RSP), R0
	MOVD	R0, 0(R19)
	LDP	16(RSP), (R19, R27)
	LDP	0(RSP), (R29, R30)
	ADD	$48, RSP
	RET

// void ccallStackBound(uintptr bounds[2]): the calling thread's stack, low
// address first, or zeros when it is not known.
TEXT ccallStackBound(SB), NOSPLIT|NOFRAME, $0
	SUB	$128, RSP
	STP	(R29, R30), 0(RSP)
	STP	(R19, R20), 16(RSP)
	MOVD	R0, R19
	STP	(ZR, ZR), 0(R19)
#ifdef GOOS_darwin
	BL	ccall_pthread_self(SB)
	MOVD	R0, R20
	BL	ccall_pthread_get_stackaddr_np(SB)
	MOVD	R0, 8(R19)
	MOVD	R20, R0
	BL	ccall_pthread_get_stacksize_np(SB)
	MOVD	8(R19), R1
	SUB	R0, R1
	MOVD	R1, 0(R19)
#else
	// The attributes are 64 bytes, at 64(RSP). glibc before 2.32 did not
	// always initialize them in pthread_getattr_np.
	ADD	$64, RSP, R0
	BL	ccall_pthread_attr_init(SB)
	BL	ccall_pthread_self(SB)
	ADD	$64, RSP, R1
	BL	ccall_pthread_getattr_np(SB)
	CBNZW	R0, unknown
	ADD	$64, RSP, R0
	ADD	$32, RSP, R1
	ADD	$40, RSP, R2
	BL	ccall_pthread_attr_getstack(SB)
	LDP	32(RSP), (R0, R1)
	ADD	R0, R1
	STP	(R0, R1), 0(R19)
unknown:
	ADD	$64, RSP, R0
	BL	ccall_pthread_attr_destroy(SB)
#endif
	LDP	16(RSP), (R19, R20)
	LDP	0(RSP), (R29, R30)
	ADD	$128, RSP
	RET

// void ccallThreadStart(ThreadStart *ts): starts a thread that runs ts->fn as
// ts->g. The three words of ts, g, tls and fn, are gone when this returns, so
// the thread gets a copy, which it frees. Signals stay blocked in the thread
// until the runtime has given it a signal stack.
//
// Frame: 0 R29 R30; 16 R19 R20; 32 R21 R27; 48 stack size, thread;
// 64 attributes; 128 a timespec; 144 all signals; 272 the thread's own.
TEXT ccallThreadStart(SB), NOSPLIT|NOFRAME, $0
	SUB	$400, RSP
	STP	(R29, R30), 0(RSP)
	STP	(R19, R20), 16(RSP)
	STP	(R21, R27), 32(RSP)
	MOVD	R0, R19
	MOVD	$24, R0
	BL	ccall_malloc(SB)
	CBZ	R0, fail
	LDP	0(R19), (R1, R2)
	MOVD	16(R19), R3
	STP	(R1, R2), 0(R0)
	MOVD	R3, 16(R0)
	MOVD	R0, R19

	ADD	$144, RSP, R0
	BL	ccall_sigfillset(SB)
	MOVD	$SIG_SETMASK, R0
	ADD	$144, RSP, R1
	ADD	$272, RSP, R2
	BL	ccall_pthread_sigmask(SB)

	ADD	$64, RSP, R0
	BL	ccall_pthread_attr_init(SB)
	ADD	$64, RSP, R0
	MOVD	$DETACHED, R1
	BL	ccall_pthread_attr_setdetachstate(SB)
#ifdef GOOS_darwin
	// As large as the starting thread's, not the 512 KiB darwin gives others.
	BL	ccall_pthread_self(SB)
	BL	ccall_pthread_get_stacksize_np(SB)
	MOVD	R0, 48(RSP)
	MOVD	R0, R1
	ADD	$64, RSP, R0
	BL	ccall_pthread_attr_setstacksize(SB)
#else
	ADD	$64, RSP, R0
	ADD	$48, RSP, R1
	BL	ccall_pthread_attr_getstacksize(SB)
#endif
	// stack.hi is the size and stack.lo stays 0: mstart does the rest.
	MOVD	0(R19), R1
	MOVD	48(RSP), R2
	MOVD	R2, 8(R1)

	// A system short of threads for a moment gets twenty tries, each a
	// millisecond longer after the last.
	MOVD	$1000000, R21
again:
	ADD	$56, RSP, R0
	ADD	$64, RSP, R1
	MOVD	$cgoThread<>(SB), R2
	MOVD	R19, R3
	BL	ccall_pthread_create(SB)
	MOVW	R0, R20
	CMPW	$EAGAIN, R20
	BNE	made
	STP	(ZR, R21), 128(RSP)
	ADD	$128, RSP, R0
	MOVD	ZR, R1
	BL	ccall_nanosleep(SB)
	ADD	$1000000, R21
	MOVD	$20000000, R1
	CMP	R1, R21
	BLE	again
made:
	ADD	$64, RSP, R0
	BL	ccall_pthread_attr_destroy(SB)
	MOVD	$SIG_SETMASK, R0
	ADD	$272, RSP, R1
	MOVD	ZR, R2
	BL	ccall_pthread_sigmask(SB)
	CBNZW	R20, failed

	LDP	32(RSP), (R21, R27)
	LDP	16(RSP), (R19, R20)
	LDP	0(RSP), (R29, R30)
	ADD	$400, RSP
	RET
fail:
	MOVD	$ENOMEM, R20
failed:
	MOVD	$2, R0
	MOVD	$noThread<>(SB), R1
	MOVD	$30, R2
	BL	ccall_write(SB)
	MOVW	R20, R0
	BL	ccall_strerror(SB)
	MOVD	R0, R19
	BL	ccall_strlen(SB)
	MOVD	R0, R2
	MOVD	$2, R0
	MOVD	R19, R1
	BL	ccall_write(SB)
	MOVD	$2, R0
	MOVD	$noThread<>+30(SB), R1
	MOVD	$1, R2
	BL	ccall_write(SB)
	BL	ccall_abort(SB)
	RET

// void *cgoThread(void *ts) is the thread's first function. fn is Go, which
// keeps none of C's registers, so all of them are saved for the C library.
TEXT cgoThread<>(SB), NOSPLIT|NOFRAME, $0
	SUB	$176, RSP
	STP	(R29, R30), 0(RSP)
	STP	(R19, R20), 16(RSP)
	STP	(R21, R22), 32(RSP)
	STP	(R23, R24), 48(RSP)
	STP	(R25, R26), 64(RSP)
	STP	(R27, g), 80(RSP)
	FSTPD	(F8, F9), 96(RSP)
	FSTPD	(F10, F11), 112(RSP)
	FSTPD	(F12, F13), 128(RSP)
	FSTPD	(F14, F15), 144(RSP)
	MOVD	0(R0), R19
	MOVD	16(R0), R20
	BL	ccall_free(SB)
	MOVD	setg<>(SB), R1
	MOVD	R19, R0
	BL	(R1)
	BL	(R20)
	MOVD	ZR, R0
	FLDPD	144(RSP), (F14, F15)
	FLDPD	128(RSP), (F12, F13)
	FLDPD	112(RSP), (F10, F11)
	FLDPD	96(RSP), (F8, F9)
	LDP	80(RSP), (R27, g)
	LDP	64(RSP), (R25, R26)
	LDP	48(RSP), (R23, R24)
	LDP	32(RSP), (R21, R22)
	LDP	16(RSP), (R19, R20)
	LDP	0(RSP), (R29, R30)
	ADD	$176, RSP
	RET

// void ccallSetenv(char *arg[2]), and the like for the other two: os.Setenv is to
// be seen by C's getenv.
TEXT ccallSetenv(SB), NOSPLIT|NOFRAME, $0
	LDP	0(R0), (R0, R1)
	MOVD	$1, R2
	JMP	ccall_setenv(SB)

TEXT ccallUnsetenv(SB), NOSPLIT|NOFRAME, $0
	MOVD	0(R0), R0
	JMP	ccall_unsetenv(SB)

#ifdef GOOS_linux
TEXT ccallClearenv(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_clearenv(SB)

// void name(struct { uintptr *args, ret; } *a): syscall.Setuid and its like
// through the C library, which applies them to every thread, as the kernel does
// not. args holds as many words as the function takes; ret is 0 or errno.
#define ARGS1 MOVD 0(R3), R0
#define ARGS2 LDP 0(R3), (R0, R1)
#define ARGS3 LDP 0(R3), (R0, R1); MOVD 16(R3), R2
#define SET(name, args, fn) \
TEXT name(SB), NOSPLIT|NOFRAME, $0 \
	SUB	$32, RSP \
	STP	(R29, R30), 0(RSP) \
	MOVD	R19, 16(RSP) \
	MOVD	R0, R19 \
	MOVD	0(R19), R3 \
	args \
	BL	fn(SB) \
	CMNW	$1, R0 \
	BNE	3(PC) \
	BL	ccall_errno(SB) \
	MOVW	(R0), R0 \
	MOVWU	R0, R0 \
	MOVD	R0, 8(R19) \
	MOVD	16(RSP), R19 \
	LDP	0(RSP), (R29, R30) \
	ADD	$32, RSP \
	RET

SET(ccallSetegid, ARGS1, ccall_setegid)
SET(ccallSeteuid, ARGS1, ccall_seteuid)
SET(ccallSetgid, ARGS1, ccall_setgid)
SET(ccallSetuid, ARGS1, ccall_setuid)
SET(ccallSetgroups, ARGS2, ccall_setgroups)
SET(ccallSetregid, ARGS2, ccall_setregid)
SET(ccallSetreuid, ARGS2, ccall_setreuid)
SET(ccallSetresgid, ARGS3, ccall_setresgid)
SET(ccallSetresuid, ARGS3, ccall_setresuid)
#endif
