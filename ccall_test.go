//go:build !windows

package ccall

import (
	"runtime"
	"testing"
	"unsafe"
)

// A Frame calls strlen, which must return the length Go knows.
func TestCallsStrlen(t *testing.T) {
	fn := sym(t, "strlen")
	for _, s := range []string{"", "a", "ccall", "a rather longer string than the others"} {
		b := append([]byte(s), 0)
		arg := uintptr(unsafe.Pointer(&b[0]))
		want := uintptr(len(s))

		if got := new(Frame).Call1(fn, arg); got != want {
			t.Errorf("Frame.Call1(%q) = %d, want %d", s, got, want)
		}
		runtime.KeepAlive(b)
	}
}

// Floats go to CallN in C order with Kinds marking them, and land where each
// ABI wants them: ldexp(x, e) takes x in the first float register and e in the
// first integer one, and jn(n, x) the other way round.
func TestFloatArgsReachC(t *testing.T) {
	lib := libm()
	ldexp, ldexpf := symIn(t, lib, "ldexp"), symIn(t, lib, "ldexpf")
	fmaf, pow, jn, j1 := symIn(t, lib, "fmaf"), symIn(t, lib, "pow"), symIn(t, lib, "jn"), symIn(t, lib, "j1")

	f := &Frame{Kinds: Float64}
	f.Call2(ldexp, F64(1.5), 3)
	if got := f.Float64Result(); got != 12 {
		t.Errorf("ldexp(1.5, 3) = %v, want 12", got)
	}
	f = &Frame{Kinds: Float32}
	f.Call2(ldexpf, F32(-0.75), 4)
	if got := f.Float32Result(); got != -12 {
		t.Errorf("ldexpf(-0.75, 4) = %v, want -12", got)
	}
	f = &Frame{Kinds: Float32 | Float32<<4 | Float32<<8}
	f.Call3(fmaf, F32(1.5), F32(2), F32(0.25))
	if got := f.Float32Result(); got != 3.25 {
		t.Errorf("fmaf(1.5, 2, 0.25) = %v, want 3.25", got)
	}
	f = &Frame{Kinds: Float64 | Float64<<4}
	f.Call2(pow, F64(3), F64(2))
	if got := f.Float64Result(); got != 9 {
		t.Errorf("pow(3, 2) = %v, want 9", got)
	}
	f = &Frame{Kinds: Float64}
	f.Call1(j1, F64(2.5))
	want := f.Float64Result()
	f = &Frame{Kinds: Float64 << 4}
	f.Call2(jn, 1, F64(2.5))
	if got := f.Float64Result(); got != want || want == 0 {
		t.Errorf("jn(1, 2.5) = %v, want j1(2.5) = %v", got, want)
	}
}

// A renderer makes thousands of calls a frame, and its steady state is zero
// allocations.
func TestRawCallDoesNotAllocate(t *testing.T) {
	fn := sym(t, "strlen")
	b := []byte("ccall\x00")
	arg := uintptr(unsafe.Pointer(&b[0]))

	if n := testing.AllocsPerRun(1000, func() { new(Frame).Call1(fn, arg) }); n != 0 {
		t.Errorf("Frame.Call1 allocates %v per call, want 0", n)
	}
	ldexp := symIn(t, libm(), "ldexp")
	float := func() {
		f := &Frame{Kinds: Float64}
		f.Call2(ldexp, F64(1.5), 3)
		_ = f.Float64Result()
	}
	if n := testing.AllocsPerRun(1000, float); n != 0 {
		t.Errorf("a float call allocates %v per call, want 0", n)
	}
}

func benchVariant(b *testing.B, call func(fn, arg uintptr) uintptr) {
	fn := sym(b, "strlen")
	buf := []byte("ccall\x00")
	arg := uintptr(unsafe.Pointer(&buf[0]))
	b.ReportAllocs()
	for b.Loop() {
		call(fn, arg)
	}
	runtime.KeepAlive(buf)
}

func BenchmarkCallStack(b *testing.B) {
	benchVariant(b, func(fn, arg uintptr) uintptr { return new(Frame).Call1(fn, arg) })
}
func BenchmarkCallFunc(b *testing.B) {
	benchVariant(b, func(fn, arg uintptr) uintptr { return Func{Addr: fn}.Call1(arg) })
}
