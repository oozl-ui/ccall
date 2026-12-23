package ccall

import (
	"runtime"
	"testing"
	"unsafe"
)

// A Func call puts its Frame on the heap, and go:uintptrescapes puts there the
// object of each address converted in its argument list: two allocations for
// a call that passes the address of a local, one for a call that passes none.
func TestFuncAllocations(t *testing.T) {
	memset, abs := sym(t, "memset"), sym(t, "abs")
	withPointer := func() {
		var x [64]byte
		Func{Addr: memset}.Call3(uintptr(unsafe.Pointer(&x)), 0, 64)
	}
	if n := testing.AllocsPerRun(1000, withPointer); n != 2 {
		t.Errorf("Func.Call3 with the address of a local allocates %v per call, want 2: the local and the Frame", n)
	}
	noPointer := func() { Func{Addr: abs, Kinds: Int32}.Call1(5) }
	if n := testing.AllocsPerRun(1000, noPointer); n != 1 {
		t.Errorf("Func.Call1 with no address allocates %v per call, want 1: the Frame", n)
	}

	// The same at every argument count, through abs, which reads only its
	// first argument, so the rest are harmless.
	f := Func{Addr: abs}
	calls := []func(){
		func() { f.Call0() },
		func() { f.Call1(uintptr(unsafe.Pointer(new(int64)))) },
		func() { f.Call2(uintptr(unsafe.Pointer(new(int64))), 2) },
		func() { f.Call3(uintptr(unsafe.Pointer(new(int64))), 2, 3) },
		func() { f.Call4(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4) },
		func() { f.Call5(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5) },
		func() { f.Call6(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6) },
		func() { f.Call7(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7) },
		func() { f.Call8(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8) },
		func() { f.Call9(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9) },
		func() { f.Call10(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10) },
		func() { f.Call11(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11) },
		func() { f.Call12(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12) },
		func() { f.Call13(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13) },
		func() { f.Call14(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14) },
		func() { f.Call15(uintptr(unsafe.Pointer(new(int64))), 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15) },
	}
	for n, call := range calls {
		want := 2.0 // the Frame and the int64
		if n == 0 {
			want = 1
		}
		if got := testing.AllocsPerRun(100, call); got != want {
			t.Errorf("Func.Call%d allocates %v per call, want %v", n, got, want)
		}
	}
}

//go:noinline
func funcMemsetAtDepth(fn uintptr, depth int) uint64 {
	if depth > 0 {
		return funcMemsetAtDepth(fn, depth-1)
	}
	var out uint64
	Func{Addr: fn}.Call3(uintptr(unsafe.Pointer(&out)), 0xab, 8)
	return out
}

// TestOutCellSurvivesStackGrowth's sweep through a Func: the out cell's address
// is a uintptr before Call3's prologue runs, and that prologue may grow the
// stack, so the cell must not be on it.
func TestFuncSurvivesStackGrowth(t *testing.T) {
	fn := sym(t, "memset")
	done := make(chan uint64)
	for d := range 2000 {
		go func() { done <- funcMemsetAtDepth(fn, d) }()
		if got := <-done; got != 0xabababababababab {
			t.Fatalf("depth %d: out cell = %#x after the call, want 0xabab...", d, got)
		}
	}
}

// searchKey is bsearch's key, and carries an out cell the comparator writes
// through when it finds the element it was looking for.
type searchKey struct {
	want int64
	seen int64
}

// growStack recurses depth frames deep, each holding 256 bytes, so a goroutine
// that calls it with a large depth grows its stack.
//
//go:noinline
func growStack(depth int) byte {
	var pad [256]byte
	pad[depth&255] = byte(depth)
	if depth == 0 {
		return pad[0]
	}
	return growStack(depth-1) ^ pad[depth&255]
}

// grownSink keeps growStack's result, so the recursion is not dead code.
var grownSink byte

//go:noinline
func funcSearch(bsearch, compare uintptr, elems []int64, want int64) (found uintptr, seen int64) {
	key := searchKey{want: want}
	found = Func{Addr: bsearch}.Call5(uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&elems[0])),
		uintptr(len(elems)), unsafe.Sizeof(elems[0]), compare)
	return found, key.seen
}

// A C function that calls back into Go runs the callback on the stack of the
// goroutine that made the call, and the callback may grow it, moving every
// frame below. bsearch's comparator grows it on its first call, three
// megabytes deep. The call must still return the element's address, which the
// trampoline stores into the Frame after bsearch returns, and the key's out
// cell, which the comparator writes through the address C was given, must read
// back.
func TestFuncSurvivesCallbackStackGrowth(t *testing.T) {
	bsearch := sym(t, "bsearch")
	elems := make([]int64, 1000)
	for i := range elems {
		elems[i] = int64(i) * 3
	}
	const at = 777 // not the middle, so the match is not the comparator's first call
	grown := false
	compare := NewCallback(func(key *searchKey, elem *int64) int {
		if !grown {
			grown = true
			grownSink = growStack(10_000)
		}
		switch {
		case key.want < *elem:
			return -1
		case key.want > *elem:
			return 1
		}
		key.seen = *elem
		return 0
	})

	found, seen := funcSearch(bsearch, compare, elems, elems[at])
	if !grown {
		t.Fatal("bsearch never called the comparator")
	}
	if want := uintptr(unsafe.Pointer(&elems[at])); found != want {
		t.Errorf("bsearch through a Func = %#x, want %#x, the address of elems[%d]", found, want, at)
	}
	if seen != elems[at] {
		t.Errorf("the comparator's out cell reads %d after the call, want %d", seen, elems[at])
	}
	runtime.KeepAlive(elems)
}

// heldFrame is a Frame off every goroutine stack, being a package variable,
// and heldKey, heldElems and heldText are what the calls through it and
// through heldConn's hand C, there too.
var (
	heldFrame Frame
	heldKey   searchKey
	heldElems [1000]int64
	heldText  = [...]byte{'c', 'c', 'a', 'l', 'l', 0}
)

// heldConn stands for a binding's heap object that holds a Frame for the calls
// it makes, such as a connection or a context.
type heldConn struct {
	frame Frame
}

// newHeldConn is not inlined, so the heldConn it returns escapes to the heap.
// Inlined, it could leave the heldConn on the stack of a caller that keeps the
// pointer to itself.
//
//go:noinline
func newHeldConn() *heldConn { return new(heldConn) }

//go:noinline
func heldSearch(f *Frame, bsearch, compare uintptr) uintptr {
	return f.Call5(bsearch, uintptr(unsafe.Pointer(&heldKey)), uintptr(unsafe.Pointer(&heldElems[0])),
		uintptr(len(heldElems)), unsafe.Sizeof(heldElems[0]), compare)
}

// TestFuncSurvivesCallbackStackGrowth through a Frame that is not on the
// goroutine stack, a package variable and a field of a heap object, which
// allocates nothing. A Frame's call has read every argument before C runs and
// stores the result through the Frame only after C returns, so a callback that
// moves the stack moves neither the Frame nor the result. The comparator also
// calls strlen through the same Frame, which must return its own result and
// leave the outer call's alone.
func TestHeapFrameSurvivesCallbackStackGrowth(t *testing.T) {
	bsearch, strlen := sym(t, "bsearch"), sym(t, "strlen")
	for i := range heldElems {
		heldElems[i] = int64(i) * 3
	}
	const at = 777 // not the middle, so the match is not the comparator's first call
	var (
		f      *Frame
		grown  bool
		nested uintptr
	)
	compare := NewCallback(func(key *searchKey, elem *int64) int {
		if !grown {
			grown = true
			grownSink = growStack(10_000)
			nested = f.Call1(strlen, uintptr(unsafe.Pointer(&heldText[0])))
		}
		switch {
		case key.want < *elem:
			return -1
		case key.want > *elem:
			return 1
		}
		key.seen = *elem
		return 0
	})
	conn := newHeldConn()
	for _, held := range []struct {
		name  string
		frame *Frame
	}{
		{"package variable", &heldFrame},
		{"field of a heap object", &conn.frame},
	} {
		t.Run(held.name, func(t *testing.T) {
			f, grown, nested = held.frame, false, 0
			heldKey = searchKey{want: heldElems[at]}

			found := heldSearch(f, bsearch, compare)
			if !grown {
				t.Fatal("bsearch never called the comparator")
			}
			if want := uintptr(unsafe.Pointer(&heldElems[at])); found != want {
				t.Errorf("bsearch through the Frame = %#x, want %#x, the address of heldElems[%d]", found, want, at)
			}
			if heldKey.seen != heldElems[at] {
				t.Errorf("the comparator's out cell reads %d after the call, want %d", heldKey.seen, heldElems[at])
			}
			if want := uintptr(len(heldText) - 1); nested != want {
				t.Errorf("strlen through the same Frame, inside bsearch's comparator = %d, want %d", nested, want)
			}
			if n := testing.AllocsPerRun(1000, func() { f.Call1(strlen, uintptr(unsafe.Pointer(&heldText[0]))) }); n != 0 {
				t.Errorf("a call through the Frame allocates %v per call, want 0", n)
			}
		})
	}
	runtime.KeepAlive(conn)
}

// Kinds works through a Func as through a Frame: lround takes its double in
// the first float register.
func TestFuncFloatArg(t *testing.T) {
	lib := libm()
	if runtime.GOOS == "windows" {
		lib = "ucrtbase.dll" // msvcrt.dll predates C99's lround
	}
	lround := symIn(t, lib, "lround")
	if got := (Func{Addr: lround, Kinds: Float64}).Call1(F64(2.5)); got != 3 {
		t.Errorf("lround(2.5) through a Func = %d, want 3", got)
	}
}

// A zero Func panics with a message rather than calling address zero, which
// would crash the process in C, at every argument count.
func TestNilFuncPanics(t *testing.T) {
	calls := []func(Func){
		func(f Func) { f.Call0() },
		func(f Func) { f.Call1(1) },
		func(f Func) { f.Call2(1, 2) },
		func(f Func) { f.Call3(1, 2, 3) },
		func(f Func) { f.Call4(1, 2, 3, 4) },
		func(f Func) { f.Call5(1, 2, 3, 4, 5) },
		func(f Func) { f.Call6(1, 2, 3, 4, 5, 6) },
		func(f Func) { f.Call7(1, 2, 3, 4, 5, 6, 7) },
		func(f Func) { f.Call8(1, 2, 3, 4, 5, 6, 7, 8) },
		func(f Func) { f.Call9(1, 2, 3, 4, 5, 6, 7, 8, 9) },
		func(f Func) { f.Call10(1, 2, 3, 4, 5, 6, 7, 8, 9, 10) },
		func(f Func) { f.Call11(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11) },
		func(f Func) { f.Call12(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12) },
		func(f Func) { f.Call13(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13) },
		func(f Func) { f.Call14(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14) },
		func(f Func) { f.Call15(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15) },
	}
	const want = "ccall: call through a nil Func"
	for n, call := range calls {
		func() {
			defer func() {
				if r := recover(); r != want {
					t.Errorf("Call%d through a zero Func: recovered %v, want the panic %q", n, r, want)
				}
			}()
			call(Func{})
		}()
	}
}
