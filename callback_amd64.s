//go:build darwin || freebsd || linux || netbsd

#include "textflag.h"

// callbackTable has one entry for each callback, a five-byte call of the common
// part: which callback it was follows from the return address the call leaves.
#define E1 CALL callback<>(SB)
#define E8 E1; E1; E1; E1; E1; E1; E1; E1
#define E64 E8; E8; E8; E8; E8; E8; E8; E8
#define E512 E64; E64; E64; E64; E64; E64; E64; E64

TEXT callbackTable<>(SB), NOSPLIT|NOFRAME, $0
	E512
	E512
	E512
	E512

// func callbackBase() uintptr
TEXT ·callbackBase(SB), NOSPLIT, $0-8
	LEAQ	callbackTable<>(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

// callback is what C reaches, with its arguments in DI, SI, DX, CX, R8 and R9,
// in X0 to X7 and on the stack; callback_arm64.s says what it does. The table's return
// address is at 8(BP), C's own at 16(BP) and C's stack arguments from 24(BP).
//
// Frame: 0 the three arguments of cgocallback; 32 the callbackCall; 64 the
// argument registers, the integers and then the floats.
TEXT callback<>(SB), NOSPLIT|NOFRAME, $0
	PUSHQ	BP
	MOVQ	SP, BP
	PUSHQ	BX
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	ADJSP	$176
	MOVQ	DI, 64(SP)
	MOVQ	SI, 72(SP)
	MOVQ	DX, 80(SP)
	MOVQ	CX, 88(SP)
	MOVQ	R8, 96(SP)
	MOVQ	R9, 104(SP)
	MOVSD	X0, 112(SP)
	MOVSD	X1, 120(SP)
	MOVSD	X2, 128(SP)
	MOVSD	X3, 136(SP)
	MOVSD	X4, 144(SP)
	MOVSD	X5, 152(SP)
	MOVSD	X6, 160(SP)
	MOVSD	X7, 168(SP)

	MOVQ	8(BP), AX
	LEAQ	callbackTable<>+5(SB), CX
	SUBQ	CX, AX
	XORL	DX, DX
	MOVL	$5, CX
	DIVQ	CX
	MOVQ	AX, 32(SP)
	LEAQ	64(SP), AX
	MOVQ	AX, 40(SP)
	LEAQ	24(BP), AX
	MOVQ	AX, 48(SP)
	MOVQ	$0, 56(SP)

	MOVQ	·dispatchFunc(SB), AX
	MOVQ	(AX), AX
	MOVQ	AX, 0(SP)
	LEAQ	32(SP), AX
	MOVQ	AX, 8(SP)
	MOVQ	$0, 16(SP)
	CALL	runtime·cgocallback(SB)
	MOVQ	56(SP), AX

	ADJSP	$-176
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	BX
	POPQ	BP
	ADDQ	$8, SP // the table's return address; ADJSP would count it as unbalanced
	RET
