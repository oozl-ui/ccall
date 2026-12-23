//go:build !cgo && ((darwin && !ios) || (linux && !android))

#include "textflag.h"
#include "start.h"

// These follow the System V calling convention: arguments in DI, SI, DX and CX,
// the result in AX, BX, BP and R12 to R15 kept, and the stack 16-byte aligned
// at a call, so 8 off at a function's first instruction.
//
// start_arm64.s has the same functions in the same order and says what each is
// for.

TEXT ccallNothing(SB), NOSPLIT|NOFRAME, $0
	RET

TEXT ccallInit(SB), NOSPLIT|NOFRAME, $0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	ADJSP	$24
	MOVQ	DI, BX
	MOVQ	SI, setg<>(SB)
	LEAQ	0(SP), DI
	CALL	ccallStackBound(SB)
	MOVQ	0(SP), AX
	MOVQ	AX, 0(BX)
	ADJSP	$-24
	POPQ	BX
	POPQ	BP
	RET

TEXT ccallStackBound(SB), NOSPLIT|NOFRAME, $0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	ADJSP	$80 // 0 address, size; 16 the attributes
	MOVQ	DI, BX
	MOVQ	$0, 0(BX)
	MOVQ	$0, 8(BX)
#ifdef GOOS_darwin
	CALL	ccall_pthread_self(SB)
	MOVQ	AX, R12
	MOVQ	AX, DI
	CALL	ccall_pthread_get_stackaddr_np(SB)
	MOVQ	AX, 8(BX)
	MOVQ	R12, DI
	CALL	ccall_pthread_get_stacksize_np(SB)
	MOVQ	8(BX), CX
	SUBQ	AX, CX
	MOVQ	CX, 0(BX)
#else
	LEAQ	16(SP), DI
	CALL	ccall_pthread_attr_init(SB)
	CALL	ccall_pthread_self(SB)
	MOVQ	AX, DI
	LEAQ	16(SP), SI
	CALL	ccall_pthread_getattr_np(SB)
	TESTL	AX, AX
	JNZ	unknown
	LEAQ	16(SP), DI
	LEAQ	0(SP), SI
	LEAQ	8(SP), DX
	CALL	ccall_pthread_attr_getstack(SB)
	MOVQ	0(SP), AX
	MOVQ	AX, 0(BX)
	ADDQ	8(SP), AX
	MOVQ	AX, 8(BX)
unknown:
	LEAQ	16(SP), DI
	CALL	ccall_pthread_attr_destroy(SB)
#endif
	ADJSP	$-80
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET

// Frame: 0 stack size, thread; 16 the attributes; 80 a timespec; 96 all
// signals; 224 the thread's own.
TEXT ccallThreadStart(SB), NOSPLIT|NOFRAME, $0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	PUSHQ	R13
	ADJSP	$360
	MOVQ	DI, BX
	MOVQ	$24, DI
	CALL	ccall_malloc(SB)
	TESTQ	AX, AX
	JZ	fail
	MOVQ	0(BX), CX
	MOVQ	CX, 0(AX)
	MOVQ	8(BX), CX
	MOVQ	CX, 8(AX)
	MOVQ	16(BX), CX
	MOVQ	CX, 16(AX)
	MOVQ	AX, BX

	LEAQ	96(SP), DI
	CALL	ccall_sigfillset(SB)
	MOVL	$SIG_SETMASK, DI
	LEAQ	96(SP), SI
	LEAQ	224(SP), DX
	CALL	ccall_pthread_sigmask(SB)

	LEAQ	16(SP), DI
	CALL	ccall_pthread_attr_init(SB)
	LEAQ	16(SP), DI
	MOVL	$DETACHED, SI
	CALL	ccall_pthread_attr_setdetachstate(SB)
#ifdef GOOS_darwin
	CALL	ccall_pthread_self(SB)
	MOVQ	AX, DI
	CALL	ccall_pthread_get_stacksize_np(SB)
	MOVQ	AX, 0(SP)
	LEAQ	16(SP), DI
	MOVQ	AX, SI
	CALL	ccall_pthread_attr_setstacksize(SB)
#else
	LEAQ	16(SP), DI
	LEAQ	0(SP), SI
	CALL	ccall_pthread_attr_getstacksize(SB)
#endif
	MOVQ	0(BX), AX
	MOVQ	0(SP), CX
	MOVQ	CX, 8(AX)

	MOVL	$1000000, R13
again:
	LEAQ	8(SP), DI
	LEAQ	16(SP), SI
	LEAQ	cgoThread<>(SB), DX
	MOVQ	BX, CX
	CALL	ccall_pthread_create(SB)
	MOVL	AX, R12
	CMPL	R12, $EAGAIN
	JNE	made
	MOVQ	$0, 80(SP)
	MOVQ	R13, 88(SP)
	LEAQ	80(SP), DI
	XORL	SI, SI
	CALL	ccall_nanosleep(SB)
	ADDQ	$1000000, R13
	CMPQ	R13, $20000000
	JLE	again
made:
	LEAQ	16(SP), DI
	CALL	ccall_pthread_attr_destroy(SB)
	MOVL	$SIG_SETMASK, DI
	LEAQ	224(SP), SI
	XORL	DX, DX
	CALL	ccall_pthread_sigmask(SB)
	TESTL	R12, R12
	JNZ	failed

	ADJSP	$-360
	POPQ	R13
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET
fail:
	MOVL	$ENOMEM, R12
failed:
	MOVL	$2, DI
	LEAQ	noThread<>(SB), SI
	MOVL	$30, DX
	CALL	ccall_write(SB)
	MOVL	R12, DI
	CALL	ccall_strerror(SB)
	MOVQ	AX, BX
	MOVQ	AX, DI
	CALL	ccall_strlen(SB)
	MOVL	$2, DI
	MOVQ	BX, SI
	MOVQ	AX, DX
	CALL	ccall_write(SB)
	MOVL	$2, DI
	LEAQ	noThread<>+30(SB), SI
	MOVL	$1, DX
	CALL	ccall_write(SB)
	CALL	ccall_abort(SB)
	INT	$3

TEXT cgoThread<>(SB), NOSPLIT|NOFRAME, $0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	ADJSP	$8 // six pushes leave the stack 8 off
	MOVQ	0(DI), BX
	MOVQ	16(DI), R12
	CALL	ccall_free(SB)
	MOVQ	BX, DI
	MOVQ	setg<>(SB), AX
	CALL	AX
	CALL	R12
	XORL	AX, AX
	ADJSP	$-8
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	BX
	POPQ	BP
	RET

TEXT ccallSetenv(SB), NOSPLIT|NOFRAME, $0
	MOVQ	8(DI), SI
	MOVQ	0(DI), DI
	MOVL	$1, DX
	JMP	ccall_setenv(SB)

TEXT ccallUnsetenv(SB), NOSPLIT|NOFRAME, $0
	MOVQ	0(DI), DI
	JMP	ccall_unsetenv(SB)

#ifdef GOOS_linux
TEXT ccallClearenv(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_clearenv(SB)

#define ARGS1 MOVQ 0(AX), DI
#define ARGS2 MOVQ 0(AX), DI; MOVQ 8(AX), SI
#define ARGS3 MOVQ 0(AX), DI; MOVQ 8(AX), SI; MOVQ 16(AX), DX
#define SET(name, args, fn) \
TEXT name(SB), NOSPLIT|NOFRAME, $0 \
	PUSHQ	BX \
	MOVQ	DI, BX \
	MOVQ	0(BX), AX \
	args \
	CALL	fn(SB) \
	CMPL	AX, $-1 \
	JNE	3(PC) \
	CALL	ccall_errno(SB) \
	MOVL	(AX), AX \
	MOVL	AX, AX \
	MOVQ	AX, 8(BX) \
	POPQ	BX \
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
