#include "textflag.h"
#include "go_asm.h"

// trampolineABI0 is trampoline's address, for frame.go's trampolineABI0.
GLOBL ·trampolineABI0(SB), NOPTR|RODATA, $8
DATA ·trampolineABI0(SB)/8, $trampoline<>(SB)

// trampoline is a Windows x64 C function, int trampoline(Frame *f), which
// asmcgocall calls on the system stack with f in CX. It calls f->fn with a1..a4
// in CX, DX, R8 and R9 and in X0-X3 too, where a float is read from, and a
// variadic function reads either, and a5..a15 on the stack above the 32 bytes
// the called function may use. Then it does what the others do with the result;
// see trampoline_amd64.s. The thread's last error is in its TEB, at 0x30(GS).
//
// The frame is 144 bytes, which with the return address and the BP the
// assembler pushes keeps SP 16-byte aligned at the call. From SP up: the 32
// bytes, eleven stack slots, f and Kinds.
TEXT trampoline<>(SB), NOSPLIT, $144
	MOVQ	CX, R10
	MOVQ	CX, 120(SP)
	MOVQ	Frame_Kinds(R10), AX
	MOVQ	AX, 128(SP)
	BTQ	$61, AX
	JCC	load
	MOVQ	0x30(GS), AX
	MOVL	$0, 0x68(AX)
load:
	MOVQ	(Frame_a1+4*8)(R10), AX
	MOVQ	AX, 32(SP)
	MOVQ	(Frame_a1+5*8)(R10), AX
	MOVQ	AX, 40(SP)
	MOVQ	(Frame_a1+6*8)(R10), AX
	MOVQ	AX, 48(SP)
	MOVQ	(Frame_a1+7*8)(R10), AX
	MOVQ	AX, 56(SP)
	MOVQ	(Frame_a1+8*8)(R10), AX
	MOVQ	AX, 64(SP)
	MOVQ	(Frame_a1+9*8)(R10), AX
	MOVQ	AX, 72(SP)
	MOVQ	(Frame_a1+10*8)(R10), AX
	MOVQ	AX, 80(SP)
	MOVQ	(Frame_a1+11*8)(R10), AX
	MOVQ	AX, 88(SP)
	MOVQ	(Frame_a1+12*8)(R10), AX
	MOVQ	AX, 96(SP)
	MOVQ	(Frame_a1+13*8)(R10), AX
	MOVQ	AX, 104(SP)
	MOVQ	(Frame_a1+14*8)(R10), AX
	MOVQ	AX, 112(SP)
	MOVQ	(Frame_a1+0*8)(R10), CX
	MOVQ	(Frame_a1+1*8)(R10), DX
	MOVQ	(Frame_a1+2*8)(R10), R8
	MOVQ	(Frame_a1+3*8)(R10), R9
	MOVQ	CX, X0
	MOVQ	DX, X1
	MOVQ	R8, X2
	MOVQ	R9, X3
	MOVQ	Frame_fn(R10), AX
	CALL	AX

	MOVQ	120(SP), CX
	MOVQ	128(SP), DX
	BTQ	$61, DX
	JCS	errno
	BTQ	$60, DX
	JCS	done
	MOVQ	AX, Frame_a1(CX)
	MOVQ	X0, Frame_floats(CX)
done:
	RET
errno:
	MOVQ	AX, Frame_a1(CX)
	MOVQ	X0, Frame_floats(CX)
	MOVQ	0x30(GS), AX
	MOVL	0x68(AX), AX
	MOVL	AX, Frame_errno(CX)
	RET
