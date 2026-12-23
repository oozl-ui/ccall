#include "textflag.h"
#include "go_asm.h"

// trampolineABI0 is trampoline's address, for frame.go's trampolineABI0.
GLOBL ·trampolineABI0(SB), NOPTR|RODATA, $8
DATA ·trampolineABI0(SB)/8, $trampoline<>(SB)

// trampoline is a C function, int trampoline(Frame *f), which asmcgocall calls
// on the system stack with f in R0. It calls f->fn with a1..a8 in R0-R7, floats
// in F0-F7 and a9..a15 as the first seven stack slots, then stores R0 to a1 and
// D0 to floats[0], unless Kinds has Result32, and returns R0, whose low half
// cgocall hands on. The same code serves Apple's ABI, AAPCS64 and Windows':
// place has already put each argument where the platform reads it.
//
// The frame is 96 bytes, so RSP, 16-byte aligned on entry, stays aligned at the
// call. From RSP up: the seven outgoing stack slots, f, Kinds, a spare slot,
// then the frame record of the caller's R29 and R30. Kinds is kept there since f
// may be gone after the call. It is NOFRAME so the assembler adds no LR save of
// its own at 0(RSP), where the first stack argument goes. R18 is the platform's
// and is never written. $·errnoAddr(SB) takes no scratch register, where the
// variable's value would take R27, which is C's.
TEXT trampoline<>(SB), NOSPLIT|NOFRAME, $0
	SUB	$96, RSP
	STP	(R29, R30), 80(RSP)
	ADD	$80, RSP, R29
	MOVD	Frame_Kinds(R0), R10
	STP	(R0, R10), 56(RSP)
	TBZ	$61, R10, load
#ifdef GOOS_windows
	MOVW	ZR, 0x68(R18_PLATFORM) // the thread's last error, in its TEB
#else
	MOVD	$·errnoAddr(SB), R9
	MOVD	(R9), R9
	BL	(R9)
	MOVW	ZR, (R0)
#endif
load:
	MOVD	56(RSP), R9

	LDP	(Frame_a1+8*8)(R9), (R10, R11)
	STP	(R10, R11), 0(RSP)
	LDP	(Frame_a1+10*8)(R9), (R12, R13)
	STP	(R12, R13), 16(RSP)
	LDP	(Frame_a1+12*8)(R9), (R14, R15)
	STP	(R14, R15), 32(RSP)
	MOVD	(Frame_a1+14*8)(R9), R10
	MOVD	R10, 48(RSP)

	FLDPD	(Frame_floats+0*8)(R9), (F0, F1)
	FLDPD	(Frame_floats+2*8)(R9), (F2, F3)
	FLDPD	(Frame_floats+4*8)(R9), (F4, F5)
	FLDPD	(Frame_floats+6*8)(R9), (F6, F7)

	LDP	(Frame_a1+0*8)(R9), (R0, R1)
	LDP	(Frame_a1+2*8)(R9), (R2, R3)
	LDP	(Frame_a1+4*8)(R9), (R4, R5)
	LDP	(Frame_a1+6*8)(R9), (R6, R7)
	MOVD	Frame_fn(R9), R9
	BL	(R9)

	LDP	56(RSP), (R9, R10)
	TBNZ	$61, R10, errno
	TBNZ	$60, R10, done
	MOVD	R0, Frame_a1(R9)
	FMOVD	F0, Frame_floats(R9)
done:
	LDP	80(RSP), (R29, R30)
	ADD	$96, RSP
	RET
errno:
	MOVD	R0, Frame_a1(R9)
	FMOVD	F0, Frame_floats(R9)
#ifdef GOOS_windows
	MOVWU	0x68(R18_PLATFORM), R1
#else
	MOVD	$·errnoAddr(SB), R9
	MOVD	(R9), R9
	BL	(R9)
	MOVWU	(R0), R1
	MOVD	56(RSP), R9
#endif
	MOVW	R1, Frame_errno(R9)
	B	done
