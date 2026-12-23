package ccall

import (
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

// A pointer NewCallback returns is a C function, so these tests call it as one,
// through a Func, and need no C of their own: abi_cgo_test.go has compiled C
// call one.

// Every argument arrives in its place at every count, those past C's registers
// and past Go's too, and so does the result.
func TestCallbackArgs(t *testing.T) {
	var got []uintptr
	keep := func(a ...uintptr) uintptr { got = slices.Clone(a); return uintptr(len(a)) + 1<<40 }
	fns := []any{
		func() uintptr { return keep() },
		func(a uintptr) uintptr { return keep(a) },
		func(a, b uintptr) uintptr { return keep(a, b) },
		func(a, b, c uintptr) uintptr { return keep(a, b, c) },
		func(a, b, c, d uintptr) uintptr { return keep(a, b, c, d) },
		func(a, b, c, d, e uintptr) uintptr { return keep(a, b, c, d, e) },
		func(a, b, c, d, e, f uintptr) uintptr { return keep(a, b, c, d, e, f) },
		func(a, b, c, d, e, f, g uintptr) uintptr { return keep(a, b, c, d, e, f, g) },
		func(a, b, c, d, e, f, g, h uintptr) uintptr { return keep(a, b, c, d, e, f, g, h) },
		func(a, b, c, d, e, f, g, h, i uintptr) uintptr { return keep(a, b, c, d, e, f, g, h, i) },
		func(a, b, c, d, e, f, g, h, i, j uintptr) uintptr { return keep(a, b, c, d, e, f, g, h, i, j) },
		func(a, b, c, d, e, f, g, h, i, j, k uintptr) uintptr { return keep(a, b, c, d, e, f, g, h, i, j, k) },
		func(a, b, c, d, e, f, g, h, i, j, k, l uintptr) uintptr {
			return keep(a, b, c, d, e, f, g, h, i, j, k, l)
		},
		func(a, b, c, d, e, f, g, h, i, j, k, l, m uintptr) uintptr {
			return keep(a, b, c, d, e, f, g, h, i, j, k, l, m)
		},
		func(a, b, c, d, e, f, g, h, i, j, k, l, m, n uintptr) uintptr {
			return keep(a, b, c, d, e, f, g, h, i, j, k, l, m, n)
		},
		func(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o uintptr) uintptr {
			return keep(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o)
		},
	}
	all := make([]uintptr, maxCallbackArgs)
	for i := range all {
		all[i] = uintptr(i+1)<<56 | uintptr(i+1)*0x0101
	}
	for n, fn := range fns {
		got = nil
		r := callN(Func{Addr: NewCallback(fn)}, all[:n])
		if !slices.Equal(got, all[:n]) || r != uintptr(n)+1<<40 {
			t.Errorf("%d arguments: Go got %#x and C got back %#x, want %#x and %#x", n, got, r, all[:n], n+1<<40)
		}
	}
}

// callN calls f with as many arguments as a has.
func callN(f Func, a []uintptr) uintptr {
	args := []reflect.Value{}
	for _, v := range a {
		args = append(args, reflect.ValueOf(v))
	}
	return uintptr(reflect.ValueOf(f).MethodByName(fmt.Sprintf("Call%d", len(a))).Call(args)[0].Uint())
}

// Narrow arguments keep their value and sign wherever they arrive, on the stack
// too, where Apple's arm64 packs them, and with junk above them in a register.
func TestCallbackNarrowArgs(t *testing.T) {
	const junk = 0xdeadbeef << 32
	want := "-5 4000000000 -300 60000 -7 200 true -9 false 11 -12 13 -14"
	var got string
	cb := NewCallback(func(a int32, b uint32, c int16, d uint16, e int8, f uint8, g bool, h int32,
		i bool, j uint8, k int16, l uint32, m int64) uintptr {
		got = fmt.Sprint(a, b, c, d, e, f, g, h, i, j, k, l, m)
		return 0
	})
	neg := func(v int64) uintptr { return uintptr(v) }
	kinds := Int32 | Int32<<4 | Int16<<8 | Int16<<12 | Int8<<16 | Int8<<20 | Int8<<24 | Int32<<28 |
		Int8<<32 | Int8<<36 | Int16<<40 | Int32<<44
	Func{Addr: cb, Kinds: uint64(kinds)}.Call13(junk|neg(-5)&0xffffffff, junk|4000000000, neg(-300), junk|60000,
		neg(-7), 0xff00|200, 1, neg(-9), 0, 11, neg(-12), 13, neg(-14))
	if got != want {
		t.Errorf("Go got %s, want %s", got, want)
	}

	// Six or nine of them: the ones the fast path passes on.
	cb = NewCallback(func(a uintptr, b, c int32, d uint32, e *int64, f int32, g int32, h uint32, i int32) uintptr {
		got = fmt.Sprint(a, b, c, d, *e, f, g, h, i)
		return 0
	})
	v := new(int64)
	*v = 77
	Func{Addr: cb, Kinds: uint64(Int32<<4 | Int32<<8 | Int32<<12 | Int32<<20 | Int32<<24 | Int32<<28 | Int32<<32)}.
		Call9(1, neg(-2), neg(-3), 4, uintptr(unsafe.Pointer(v)), neg(-6), neg(-7), 8, neg(-9))
	if want := "1 -2 -3 4 77 -6 -7 8 -9"; got != want {
		t.Errorf("Go got %s, want %s", got, want)
	}
}

// Floats arrive among integers in any order, in registers and on the stack.
func TestCallbackFloatArgs(t *testing.T) {
	if !callbackFloats {
		t.Skip("no floats on this system")
	}
	var got string
	mixed := NewCallback(func(a float32, b int32, c float64, d uintptr, e float32) uintptr {
		got = fmt.Sprint(a, b, c, d, e)
		return 1
	})
	f := Func{Addr: mixed, Kinds: Float32 | Int32<<4 | Float64<<8 | Float32<<16}
	if r := f.Call5(F32(1.5), ^uintptr(1), F64(-2.25), 7, F32(0.125)); r != 1 || got != "1.5 -2 -2.25 7 0.125" {
		t.Errorf("Go got %s and C got back %d", got, r)
	}
	// Ten floats and four integers: two floats on the stack, all in Go's
	// registers but for the ten floats, which go by reflection.
	many := NewCallback(func(a, b float32, i int32, c, d, e, f float64, j int32, g, h, k float32, l float64, m, n int32) uintptr {
		got = fmt.Sprint(a, b, i, c, d, e, f, j, g, h, k, l, m, n)
		return 2
	})
	kinds := uint64(Float32 | Float32<<4 | Int32<<8 | Float64<<12 | Float64<<16 | Float64<<20 | Float64<<24 | Int32<<28 |
		Float32<<32 | Float32<<36 | Float32<<40 | Float64<<44 | Int32<<48 | Int32<<52)
	Func{Addr: many, Kinds: kinds}.Call14(F32(1), F32(2), 3, F64(4), F64(5), F64(6), F64(7), 8, F32(9), F32(10), F32(11.5), F64(12.25), 13, 14)
	if want := "1 2 3 4 5 6 7 8 9 10 11.5 12.25 13 14"; got != want {
		t.Errorf("Go got %s, want %s", got, want)
	}
	// Eight floats, the last integers on the stack on amd64.
	eight := NewCallback(func(a, b, c, d, e, f, g, h float64, i, j, k, l, m, n, o uint8) uintptr {
		got = fmt.Sprint(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o)
		return 3
	})
	kinds = 0
	for i := range 8 {
		kinds |= Float64 << (4 * i)
	}
	for i := 8; i < 15; i++ {
		kinds |= Int8 << (4 * i)
	}
	Func{Addr: eight, Kinds: kinds}.Call15(F64(1), F64(2), F64(3), F64(4), F64(5), F64(6), F64(7), F64(8), 9, 10, 11, 12, 13, 14, 255)
	if want := "1 2 3 4 5 6 7 8 9 10 11 12 13 14 255"; got != want {
		t.Errorf("Go got %s, want %s", got, want)
	}
}

var (
	allocFrame Frame
	allocHits  uintptr
)

// A callback of up to nine arguments allocates nothing.
func TestCallbackDoesNotAllocate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("syscall.NewCallback makes it there")
	}
	allocHits = 0
	cb := NewCallback(func(a uintptr, b int32, c, d, e, f, g, h, i uintptr) uintptr { allocHits += a + i; return 1 })
	if n := testing.AllocsPerRun(1000, func() { allocFrame.Call9(cb, 1, 2, 3, 4, 5, 6, 7, 8, 9) }); n != 0 {
		t.Errorf("a callback allocates %v per call, want 0", n)
	}
	if allocHits != 1001*10 {
		t.Errorf("the callback saw %d, want %d", allocHits, 1001*10)
	}
}

// A callback calls C that calls back, on and on, growing the stack and
// collecting on the way.
func TestCallbackNested(t *testing.T) {
	var cb uintptr
	cb = NewCallback(func(n, sum uintptr) uintptr {
		if n == 0 {
			return sum
		}
		if n%16 == 0 {
			grownSink = growStack(2_000)
			runtime.GC()
		}
		return Func{Addr: cb}.Call2(n-1, sum+n) + 1
	})
	if got := (Func{Addr: cb}).Call2(64, 0); got != 64*65/2+64 {
		t.Errorf("64 callbacks deep gave %d, want %d", got, 64*65/2+64)
	}
}

// A panic in a callback goes through the C below it to a recover in Go, and C
// can be called again after.
func TestCallbackPanic(t *testing.T) {
	cb := NewCallback(func(n uintptr) uintptr {
		if n == 0 {
			panic("from a callback")
		}
		return n
	})
	for range 3 {
		func() {
			defer func() {
				if r := recover(); r != "from a callback" {
					t.Errorf("recovered %v", r)
				}
			}()
			Func{Addr: cb}.Call1(0)
			t.Error("the panic did not come through")
		}()
		if got := (Func{Addr: cb}).Call1(5); got != 5 {
			t.Errorf("after a panic a callback returns %d, want 5", got)
		}
	}
}

// C calls back on many threads at once.
func TestCallbackParallel(t *testing.T) {
	cb := NewCallback(func(a, b uintptr) uintptr { return a*3 + b })
	var wg sync.WaitGroup
	for g := range uintptr(16) {
		wg.Go(func() {
			f := Func{Addr: cb}
			for i := range uintptr(2000) {
				if r := f.Call2(g, i); r != g*3+i {
					t.Errorf("callback(%d, %d) = %d", g, i, r)
					return
				}
			}
		})
	}
	wg.Wait()
}

// onOwnStack runs f on a goroutine that has made nothing of its stack yet, so
// that a callback that wants some makes it grow, and gives what f panicked with.
func onOwnStack(f func()) any {
	got := make(chan any)
	go func() {
		defer func() { got <- recover() }()
		f()
	}()
	return <-got
}

// A callback that moves the stack under a Frame there would lose the result:
// that panics, where it would be a wrong value and a write into freed memory.
func TestFrameOnMovedStackPanics(t *testing.T) {
	cb := NewCallback(func(n uintptr) uintptr {
		if growStack(int(n)) == 1 {
			return 0
		}
		return 1 << 40
	})
	r := onOwnStack(func() { new(Frame).Call1(cb, 5_000) })
	if msg, _ := r.(string); !strings.Contains(msg, "the stack moved") {
		t.Errorf("a Frame on the stack that moved gives %v, want the panic that says so", r)
	}
	if r := onOwnStack(func() {
		if got := (Func{Addr: cb}).Call1(5_000); got != 1<<40 {
			t.Errorf("through a Func the result is %#x", got)
		}
	}); r != nil {
		t.Errorf("a Func panics with %v", r)
	}
}

// With Result32 a Frame on the stack does for a call that moves it: the result
// comes another way, and nothing is written to the Frame.
func TestResult32(t *testing.T) {
	cb := NewCallback(func(n uintptr, v int32) uintptr {
		if growStack(int(n)) == 1 {
			return 0
		}
		return uintptr(int(v)) // all 64 bits of a negative one set
	})
	for _, want := range []int32{0, 1, -4, 1 << 30, -1 << 31} {
		if r := onOwnStack(func() {
			f := &Frame{Kinds: Result32 | Int32<<4}
			if got := f.Call2(cb, 5_000, uintptr(int(want))); int32(got) != want || got>>32 != 0 {
				t.Errorf("the result is %#x, want %d in its low 32 bits alone", got, want)
			}
		}); r != nil {
			t.Errorf("a Frame with Result32 panics with %v", r)
		}
	}
	// Its other results are as they were.
	f := &Frame{Kinds: Result32}
	f.Call1(cb, 0)
	if f.floats[0] != 0 || f.a1 != 0 {
		t.Errorf("a call with Result32 left %#x and %#x in the Frame", f.a1, f.floats[0])
	}
}

func TestCallbackRefuses(t *testing.T) {
	for want, fn := range map[string]any{
		"needs a function":             nil,
		"a function ":                  7,
		"function ":                    (func() uintptr)(nil),
		"argument 1 of":                func(uintptr, complex64) uintptr { return 0 },
		"argument 0 of":                func(string) uintptr { return 0 },
		"one result":                   func() {},
		"a pointer of eight bytes":     func() int32 { return 0 },
		"(int, int) does not have one": func() (int, int) { return 0, 0 },
		"is variadic":                  func(...uintptr) uintptr { return 0 },
		"more than 15 arguments":       func(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p uintptr) uintptr { return 0 },
	} {
		func() {
			defer func() {
				if r, _ := recover().(string); !strings.HasPrefix(r, "ccall: NewCallback") || !strings.Contains(r, strings.TrimSpace(want)) {
					t.Errorf("NewCallback(%T) panics with %q, want %q in it", fn, r, want)
				}
			}()
			NewCallback(fn)
		}()
	}
}

func BenchmarkCallback(b *testing.B) {
	cb := NewCallback(func(a, c uintptr, d int32) uintptr { return a })
	for b.Loop() {
		allocFrame.Call3(cb, 1, 2, 3)
	}
}
