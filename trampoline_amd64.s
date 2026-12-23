//go:build !windows

#include "textflag.h"
#include "go_asm.h"

// trampolineABI0 is trampoline's address, for frame.go's trampolineABI0.
GLOBL ·trampolineABI0(SB), NOPTR|RODATA, $8
DATA ·trampolineABI0(SB)/8, $trampoline<>(SB)

// trampoline is a System V C function, int trampoline(Frame *f), which
// asmcgocall calls on the system stack with f in DI. It calls f->fn with a1..a6
// in DI, SI, DX, CX, R8 and R9, floats in X0-X7 and a7..a15 as the first nine
// stack slots, then stores AX to a1 and X0 to floats[0], unless Kinds has
// Result32, and returns AX, whose low half cgocall hands on.
//
// The frame is 96 bytes and the assembler pushes BP above it. The CALL that
// reached here left SP at 8 mod 16, the BP push makes that 0, and 96 keeps it,
// so SP is 16-byte aligned at the call. From SP up: the nine outgoing stack
// slots, f, Kinds, which is kept there since f may be gone after the call, and
// a spare slot. The only callee-saved register used is BP, which the assembler
// saves and restores.
TEXT trampoline<>(SB), NOSPLIT, $96
	MOVQ	DI, 72(SP)
	MOVQ	Frame_Kinds(DI), AX
	MOVQ	AX, 80(SP)
	BTQ	$61, AX
	JCC	load
	MOVQ	·errnoAddr(SB), AX
	CALL	AX
	MOVL	$0, (AX)
	MOVQ	72(SP), DI
load:

	MOVQ	(Frame_a1+6*8)(DI), AX
	MOVQ	AX, 0(SP)
	MOVQ	(Frame_a1+7*8)(DI), AX
	MOVQ	AX, 8(SP)
	MOVQ	(Frame_a1+8*8)(DI), AX
	MOVQ	AX, 16(SP)
	MOVQ	(Frame_a1+9*8)(DI), AX
	MOVQ	AX, 24(SP)
	MOVQ	(Frame_a1+10*8)(DI), AX
	MOVQ	AX, 32(SP)
	MOVQ	(Frame_a1+11*8)(DI), AX
	MOVQ	AX, 40(SP)
	MOVQ	(Frame_a1+12*8)(DI), AX
	MOVQ	AX, 48(SP)
	MOVQ	(Frame_a1+13*8)(DI), AX
	MOVQ	AX, 56(SP)
	MOVQ	(Frame_a1+14*8)(DI), AX
	MOVQ	AX, 64(SP)

	MOVQ	(Frame_floats+0*8)(DI), X0
	MOVQ	(Frame_floats+1*8)(DI), X1
	MOVQ	(Frame_floats+2*8)(DI), X2
	MOVQ	(Frame_floats+3*8)(DI), X3
	MOVQ	(Frame_floats+4*8)(DI), X4
	MOVQ	(Frame_floats+5*8)(DI), X5
	MOVQ	(Frame_floats+6*8)(DI), X6
	MOVQ	(Frame_floats+7*8)(DI), X7

	MOVQ	(Frame_a1+1*8)(DI), SI
	MOVQ	(Frame_a1+2*8)(DI), DX
	MOVQ	(Frame_a1+3*8)(DI), CX
	MOVQ	(Frame_a1+4*8)(DI), R8
	MOVQ	(Frame_a1+5*8)(DI), R9
	MOVQ	Frame_fn(DI), R10
	MOVQ	(Frame_a1+0*8)(DI), DI
	MOVL	$8, AX // a variadic callee reads AL as a bound on the vector registers used; 8 is always one
	CALL	R10

	MOVQ	72(SP), DI
	MOVQ	80(SP), CX
	BTQ	$61, CX
	JCS	errno
	BTQ	$60, CX
	JCS	done
	MOVQ	AX, Frame_a1(DI)
	MOVQ	X0, Frame_floats(DI)
done:
	RET
errno:
	MOVQ	AX, Frame_a1(DI)
	MOVQ	X0, Frame_floats(DI)
	MOVQ	·errnoAddr(SB), AX
	CALL	AX
	MOVL	(AX), AX
	MOVQ	72(SP), DI
	MOVL	AX, Frame_errno(DI)
	RET
