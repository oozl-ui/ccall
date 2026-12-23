//go:build cgo

package ccall

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/oozl-ui/ccall/internal/cprobe"
)

// cArg is one argument to a probe: its kind in Frame.Kinds, the word CallN
// takes, and the value C reads it as.
type cArg struct {
	kind uint64
	word uintptr
	val  float64
}

// The constructors take each value as a typed variable, so a negative one
// reaches its word sign-extended to 64 bits.
func u8(v uint8) cArg    { return cArg{Int8, uintptr(v), float64(v)} }
func i8(v int8) cArg     { return cArg{Int8, uintptr(v), float64(v)} }
func u16(v uint16) cArg  { return cArg{Int16, uintptr(v), float64(v)} }
func i16(v int16) cArg   { return cArg{Int16, uintptr(v), float64(v)} }
func u32(v uint32) cArg  { return cArg{Int32, uintptr(v), float64(v)} }
func i32(v int32) cArg   { return cArg{Int32, uintptr(v), float64(v)} }
func u64(v uint64) cArg  { return cArg{Int, uintptr(v), float64(v)} }
func f32(v float32) cArg { return cArg{Float32, F32(v), float64(v)} }
func f64(v float64) cArg { return cArg{Float64, F64(v), v} }

// kindsOf marks every argument's kind in a Kinds, or only the floats'.
func kindsOf(args [15]cArg, floatsOnly bool) uint64 {
	var k uint64
	for i, a := range args {
		if !floatsOnly || a.kind >= Float32 {
			k |= a.kind << (4 * i)
		}
	}
	return k
}

// weightedSum is the mixed probes' formula, Σ i·(double)a_i from i = 1. The
// values given to it are exact in a double, as is every product and partial
// sum, so neither the order of the additions nor a fused multiply-add can make
// Go and C disagree.
func weightedSum(args [15]cArg) float64 {
	var s float64
	for i, a := range args {
		s += float64(i+1) * a.val
	}
	return s
}

// callMixed calls a probe that returns a double.
func callMixed(fn uintptr, kinds uint64, a [15]cArg) float64 {
	f := &Frame{Kinds: kinds}
	f.Call15(fn, a[0].word, a[1].word, a[2].word, a[3].word, a[4].word, a[5].word, a[6].word, a[7].word,
		a[8].word, a[9].word, a[10].word, a[11].word, a[12].word, a[13].word, a[14].word)
	return f.Float64Result()
}

// Each probe is C built by the platform's compiler, takes fifteen arguments,
// so some are stack arguments on every ABI, and folds them into one number
// weighted by position. An argument read from the wrong register or stack
// offset, at the wrong width or with the wrong extension changes the result.
// What C reads is what its compiler made of the signature: nothing here
// restates an ABI.
func TestArgsMatchCompiledC(t *testing.T) {
	var w [15]uintptr
	var want uint64
	for i := range w {
		w[i] = 0x0101010101010101 * uintptr(i+1)
		want += uint64(i+1) * uint64(w[i])
	}
	got := new(Frame).Call15(cprobe.Sum15, w[0], w[1], w[2], w[3], w[4], w[5], w[6], w[7], w[8], w[9], w[10], w[11], w[12], w[13], w[14])
	if uint64(got) != want {
		t.Errorf("ccall_sum15 = %#x, want %#x", got, want)
	}

	// Integers of every width and signedness with two floats among them; on
	// arm64 a10, a11, a12, a14 and a15 are past the registers.
	ints := [15]cArg{u8(200), i16(-300), u32(3_000_000_000), u64(1<<40 + 3), i8(-5),
		u16(60_000), i32(-2_000_000_000), u8(7), f32(1.5), i16(-12_345),
		u32(4_000_000_000), i8(-100), f64(-2.25), u16(40_000), i32(-123_456)}
	if got, want := callMixed(cprobe.MixedInts, kindsOf(ints, false), ints), weightedSum(ints); got != want {
		t.Errorf("ccall_mixed_ints = %v, want %v", got, want)
	}

	// Twelve floats of both widths, more than any of these ABIs passes in
	// registers, with integers between them. On arm64 a12 to a15 are past the
	// registers: float, double, float, float, which Apple packs at offsets 0,
	// 8, 16 and 20, and 8-byte slots put at 0, 8, 16 and 24.
	floats := [15]cArg{f32(1.5), i32(-7), f64(-2.25), f32(0.125), f32(-3.5),
		u8(250), f64(1024.75), f32(-0.375), f64(6.5), f32(10.25),
		i16(-32_768), f32(-11.5), f64(12.0625), f32(-13.75), f32(-15.125)}
	if got, want := callMixed(cprobe.MixedFloats, kindsOf(floats, false), floats), weightedSum(floats); got != want {
		t.Errorf("ccall_mixed_floats = %v, want %v", got, want)
	}

	// An unmarked integer is an 8-byte one. Where every stack argument takes an
	// 8-byte slot, that changes nothing; Apple's arm64 ABI packs a10, a11, a12,
	// a14 and a15 into 16 bytes, so there the same call comes out wrong.
	// If it does not, this probe no longer tells packing apart.
	got2 := callMixed(cprobe.MixedInts, kindsOf(ints, true), ints)
	want2 := weightedSum(ints)
	if runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "ios") {
		if got2 == want2 {
			t.Errorf("ccall_mixed_ints with only its floats marked = %v, the right sum; Apple packs its narrow stack arguments, so it should not be", got2)
		}
	} else if got2 != want2 {
		t.Errorf("ccall_mixed_ints with only its floats marked = %v, want %v: an 8-byte stack slot holds a narrow integer as well", got2, want2)
	}
}

// C code may rely on its stack pointer being 16-byte aligned at a call, for
// aligned spills of vector registers, so the probe returns its own frame
// address mod 16, which is 0 when the stack pointer was aligned at the call:
// with no arguments, and with fifteen, some of them on the stack.
func TestCStackAligned(t *testing.T) {
	if got := new(Frame).Call0(cprobe.FrameAlign); got != 0 {
		t.Errorf("C frame address mod 16 = %d with no arguments, want 0", got)
	}
	if got := new(Frame).Call15(cprobe.FrameAlign15, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15); got != 0 {
		t.Errorf("C frame address mod 16 = %d with fifteen arguments, want 0", got)
	}
}

// A variadic C function reads its variadic arguments with va_arg from where
// its ABI puts them, and on System V amd64, AAPCS64 on Linux and Windows amd64
// that is where a fixed argument of the same type goes. The probe reads
// ten doubles and four long longs after its fixed string: eight doubles fill
// the float registers and two go on the stack. A System V variadic function's
// prologue saves the float argument registers only when AL is not zero, so on
// amd64 this also checks the AL the trampoline sets.
func TestVariadicArgsMatchCompiledC(t *testing.T) {
	switch {
	case runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "ios"):
		t.Skip("Apple's arm64 ABI passes variadic arguments on the stack, and a Frame puts them in registers")
	case runtime.GOARCH == "arm64" && runtime.GOOS == "windows":
		t.Skip("windows/arm64 passes a variadic function's floats in integer registers, and a Frame puts them in float registers")
	}
	types := []byte("dldddldddlddld\x00")
	args := [14]cArg{f64(1.5), u64(1<<40 + 3), f64(-2.25), f64(0.125), f64(1024.75),
		u64(7), f64(-3.5), f64(6.5), f64(-0.375), u64(3_000_000_000),
		f64(10.25), f64(-11.5), u64(65_537), f64(12.0625)}
	kinds := uint64(Int) // types, a pointer
	var want float64
	for i, a := range args {
		if (a.kind == Float64) != (types[i] == 'd') {
			t.Fatalf("argument %d is kind %d, and types says %q", i+1, a.kind, types[i])
		}
		kinds |= a.kind << (4 * (i + 1))
		want += float64(i+1) * a.val
	}
	f := &Frame{Kinds: kinds}
	f.Call15(cprobe.VSum, uintptr(unsafe.Pointer(&types[0])), args[0].word, args[1].word, args[2].word,
		args[3].word, args[4].word, args[5].word, args[6].word, args[7].word, args[8].word,
		args[9].word, args[10].word, args[11].word, args[12].word, args[13].word)
	runtime.KeepAlive(types)
	if got := f.Float64Result(); got != want {
		t.Errorf("ccall_vsum(%q, ...) = %v, want %v", types[:len(types)-1], got, want)
	}
}

// CallN returns the whole integer result register, and a C function whose
// result is narrower sets only that many bits of it, so the test reads each
// result through its C type. The register itself is logged.
func TestNarrowResults(t *testing.T) {
	r := new(Frame).Call0(cprobe.MinusOne)
	t.Logf("ccall_minus_one() left %#x", r)
	if int32(r) != -1 {
		t.Errorf("int32 of ccall_minus_one() = %d, want -1", int32(r))
	}
	// -1 in the low 32 bits, with bits above them set as well.
	const wide = 0x12345678_ffffffff
	r = new(Frame).Call1(cprobe.Int32Of, wide)
	t.Logf("ccall_int32_of(%#x) left %#x", uint64(wide), r)
	if int32(r) != -1 {
		t.Errorf("int32 of ccall_int32_of(%#x) = %d, want -1", uint64(wide), int32(r))
	}
}

// Compiled C holds floats and integers over a callback, in the registers a
// called function has to leave as they were, and finds them again though Go
// used them all.
func TestCallbackKeepsRegisters(t *testing.T) {
	cb := NewCallback(func(i uintptr, neg int32) uintptr {
		if i%64 == 0 && growStack(1_000) == 1 {
			t.Error("the stack grew into nonsense")
		}
		x := float64(i)
		for range 20 {
			x = x*1.0000001 + 1
		}
		if x < 0 {
			return 0
		}
		return i*2 - uintptr(int(neg))
	})
	for _, n := range []uintptr{1, 10, 1000} {
		got, want := &Frame{}, &Frame{}
		heldOver = got
		got.Call2(cprobe.HeldOver, cb, n)
		want.Call1(cprobe.HeldOverPlain, n)
		if got.Float64Result() != want.Float64Result() {
			t.Errorf("%d callbacks: C is left with %v, want %v", n, got.Float64Result(), want.Float64Result())
		}
	}
}

// heldOver keeps a Frame off the stack.
var heldOver *Frame
