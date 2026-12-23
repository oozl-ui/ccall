//go:build cgo

package cprobe

/*
#include <stdarg.h>
#include <stdint.h>

uint64_t ccall_sum15(uint64_t a1, uint64_t a2, uint64_t a3, uint64_t a4, uint64_t a5,
	uint64_t a6, uint64_t a7, uint64_t a8, uint64_t a9, uint64_t a10,
	uint64_t a11, uint64_t a12, uint64_t a13, uint64_t a14, uint64_t a15) {
	return 1*a1 + 2*a2 + 3*a3 + 4*a4 + 5*a5 + 6*a6 + 7*a7 + 8*a8 + 9*a9 + 10*a10 +
		11*a11 + 12*a12 + 13*a13 + 14*a14 + 15*a15;
}

double ccall_mixed_ints(uint8_t a1, int16_t a2, uint32_t a3, uint64_t a4, int8_t a5,
	uint16_t a6, int32_t a7, uint8_t a8, float a9, int16_t a10, uint32_t a11,
	int8_t a12, double a13, uint16_t a14, int32_t a15) {
	return 1*(double)a1 + 2*(double)a2 + 3*(double)a3 + 4*(double)a4 + 5*(double)a5 +
		6*(double)a6 + 7*(double)a7 + 8*(double)a8 + 9*(double)a9 + 10*(double)a10 +
		11*(double)a11 + 12*(double)a12 + 13*(double)a13 + 14*(double)a14 + 15*(double)a15;
}

double ccall_mixed_floats(float a1, int32_t a2, double a3, float a4, float a5, uint8_t a6,
	double a7, float a8, double a9, float a10, int16_t a11, float a12, double a13,
	float a14, float a15) {
	return 1*(double)a1 + 2*(double)a2 + 3*(double)a3 + 4*(double)a4 + 5*(double)a5 +
		6*(double)a6 + 7*(double)a7 + 8*(double)a8 + 9*(double)a9 + 10*(double)a10 +
		11*(double)a11 + 12*(double)a12 + 13*(double)a13 + 14*(double)a14 + 15*(double)a15;
}

__attribute__((noinline)) uintptr_t ccall_frame_align(void) {
	return (uintptr_t)__builtin_frame_address(0) & 15;
}

__attribute__((noinline)) uintptr_t ccall_frame_align15(uint64_t a1, uint64_t a2, uint64_t a3,
	uint64_t a4, uint64_t a5, uint64_t a6, uint64_t a7, uint64_t a8, uint64_t a9,
	uint64_t a10, uint64_t a11, uint64_t a12, uint64_t a13, uint64_t a14, uint64_t a15) {
	return (uintptr_t)__builtin_frame_address(0) & 15;
}

double ccall_vsum(const char *types, ...) {
	va_list ap;
	double s = 0;
	va_start(ap, types);
	for (int i = 0; types[i]; i++) {
		double v = types[i] == 'd' ? va_arg(ap, double) : (double)va_arg(ap, long long);
		s += (i + 1) * v;
	}
	va_end(ap);
	return s;
}

// cgo cannot name a variadic function, so Go takes its address from here.
double (*const ccall_vsum_addr)(const char *, ...) = ccall_vsum;

// Values C holds over a call of fn, in registers a called function must keep:
// more of each kind than either ABI has such registers, so all are in use.
double ccall_held_over(uint64_t (*fn)(uint64_t, int32_t), uint64_t n) {
	double a = n + 0.5, b = n + 1.5, c = n + 2.5, d = n + 3.5, e = n + 4.5, f = n + 5.5,
		g = n + 6.5, h = n + 7.5, k = n + 8.5;
	uint64_t p = n * 3, q = n * 5, r = n * 7, s = n * 11, t = n * 13, u = n * 17, v = n * 19,
		w = n * 23, x = n * 29, y = n * 31, z = n * 37;
	uint64_t sum = 0;
	for (uint64_t i = 0; i < n; i++) {
		sum += fn(i, -(int32_t)i);
		a += 1; b += 2; c += 3; d += 4; e += 5; f += 6; g += 7; h += 8; k += 9;
		p += 1; q += p; r += q; s += r; t += s; u += t; v += u; w += v; x += w; y += x; z += y;
	}
	return sum + a + b * 2 + c * 3 + d * 4 + e * 5 + f * 6 + g * 7 + h * 8 + k * 9 + (double)(z % 1000003);
}

static uint64_t ccall_plain(uint64_t i, int32_t neg) { return i * 2 - (int64_t)neg; }

// The same with a C function called back, for the answer.
double ccall_held_over_plain(uint64_t n) { return ccall_held_over(ccall_plain, n); }

int32_t ccall_minus_one(void) {
	return -1;
}

int32_t ccall_int32_of(int64_t x) {
	return (int32_t)x;
}
*/
import "C"

import "unsafe"

// The probes' addresses, for a Frame to call.
var (
	// Sum15 is uint64_t ccall_sum15(uint64_t a1, ..., uint64_t a15), which
	// returns Σ i·a_i, wrapping.
	Sum15 = uintptr(unsafe.Pointer(C.ccall_sum15))

	// MixedInts is double ccall_mixed_ints(uint8_t a1, int16_t a2, uint32_t a3,
	// uint64_t a4, int8_t a5, uint16_t a6, int32_t a7, uint8_t a8, float a9,
	// int16_t a10, uint32_t a11, int8_t a12, double a13, uint16_t a14,
	// int32_t a15), which returns Σ i·(double)a_i.
	MixedInts = uintptr(unsafe.Pointer(C.ccall_mixed_ints))

	// MixedFloats is double ccall_mixed_floats(float a1, int32_t a2, double a3,
	// float a4, float a5, uint8_t a6, double a7, float a8, double a9,
	// float a10, int16_t a11, float a12, double a13, float a14, float a15),
	// which returns Σ i·(double)a_i.
	MixedFloats = uintptr(unsafe.Pointer(C.ccall_mixed_floats))

	// FrameAlign is uintptr_t ccall_frame_align(void), which returns its own
	// frame address mod 16.
	FrameAlign = uintptr(unsafe.Pointer(C.ccall_frame_align))

	// FrameAlign15 is uintptr_t ccall_frame_align15(uint64_t a1, ...,
	// uint64_t a15), which ignores its arguments and returns its own frame
	// address mod 16.
	FrameAlign15 = uintptr(unsafe.Pointer(C.ccall_frame_align15))

	// VSum is double ccall_vsum(const char *types, ...), a variadic function
	// that reads one argument for each byte of the NUL-terminated types, a
	// double for 'd' and a long long otherwise, and returns Σ i·(double)a_i.
	VSum = uintptr(unsafe.Pointer(C.ccall_vsum_addr))

	// MinusOne is int32_t ccall_minus_one(void), which returns -1.
	MinusOne      = uintptr(unsafe.Pointer(C.ccall_minus_one))
	HeldOver      = uintptr(unsafe.Pointer(C.ccall_held_over))
	HeldOverPlain = uintptr(unsafe.Pointer(C.ccall_held_over_plain))

	// Int32Of is int32_t ccall_int32_of(int64_t x), which returns x's low 32
	// bits as an int32_t.
	Int32Of = uintptr(unsafe.Pointer(C.ccall_int32_of))
)
