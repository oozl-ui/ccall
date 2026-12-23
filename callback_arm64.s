//go:build darwin || freebsd || linux || netbsd

#include "textflag.h"

// callbackTable has one entry for each callback, two instructions long: it
// leaves its own address in R12, which C lets a called function change, and
// goes to the common part. Which callback it was follows from the address.
#define E1 ADR 0(PC), R12; JMP callback<>(SB)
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
	MOVD	$callbackTable<>(SB), R0
	MOVD	R0, ret+0(FP)
	RET

// callback is what C reaches: its arguments are in R0 to R7, F0 to F7 and on
// the stack, as they are for any C function. It keeps the registers C expects
// back, puts a callbackCall and the argument registers in its frame and has the
// runtime run
// dispatch on it, on the goroutine that made the C call or on one made for the
// thread. runtime·cgocallback is what cgo's own crosscall2 calls.
//
// Frame: 0 its return address slot and the three arguments of cgocallback;
// 32 R19 to R28; 112 F8 to F15; 176 R0 to R7; 240 F0 to F7; 304 the
// callbackCall; 336 R29 R30.
TEXT callback<>(SB), NOSPLIT|NOFRAME, $0
	SUB	$352, RSP
	STP	(R29, R30), 336(RSP)
	ADD	$336, RSP, R29
	STP	(R19, R20), 32(RSP)
	STP	(R21, R22), 48(RSP)
	STP	(R23, R24), 64(RSP)
	STP	(R25, R26), 80(RSP)
	STP	(R27, g), 96(RSP)
	FSTPD	(F8, F9), 112(RSP)
	FSTPD	(F10, F11), 128(RSP)
	FSTPD	(F12, F13), 144(RSP)
	FSTPD	(F14, F15), 160(RSP)
	STP	(R0, R1), 176(RSP)
	STP	(R2, R3), 192(RSP)
	STP	(R4, R5), 208(RSP)
	STP	(R6, R7), 224(RSP)
	FSTPD	(F0, F1), 240(RSP)
	FSTPD	(F2, F3), 256(RSP)
	FSTPD	(F4, F5), 272(RSP)
	FSTPD	(F6, F7), 288(RSP)

	MOVD	$callbackTable<>(SB), R9
	SUB	R9, R12
	LSR	$3, R12
	ADD	$176, RSP, R9
	ADD	$352, RSP, R10
	STP	(R12, R9), 304(RSP)
	STP	(R10, ZR), 320(RSP)

	MOVD	·dispatchFunc(SB), R9
	MOVD	(R9), R9
	ADD	$304, RSP, R10
	STP	(R9, R10), 8(RSP)
	MOVD	ZR, 24(RSP)
	BL	runtime·cgocallback(SB)
	MOVD	328(RSP), R0

	FLDPD	160(RSP), (F14, F15)
	FLDPD	144(RSP), (F12, F13)
	FLDPD	128(RSP), (F10, F11)
	FLDPD	112(RSP), (F8, F9)
	LDP	96(RSP), (R27, g)
	LDP	80(RSP), (R25, R26)
	LDP	64(RSP), (R23, R24)
	LDP	48(RSP), (R21, R22)
	LDP	32(RSP), (R19, R20)
	LDP	336(RSP), (R29, R30)
	ADD	$352, RSP
	RET
