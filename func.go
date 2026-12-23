package ccall

// Func is a C function and its arguments' kinds: the safe call for anything
// that may run Go before it returns, such as a C function that takes a Go
// callback. Calling a Func whose Addr is zero panics.
//
// A C function that calls back into Go runs the callback on the stack of the
// goroutine that made the call, and the callback may grow that stack and so
// move it. A Func keeps its own part of the call off that stack: each call
// takes a new Frame from the heap, and each CallN is go:uintptrescapes, so the
// object of an address converted in its argument list,
// uintptr(unsafe.Pointer(&x)), is on the heap too and is kept alive until the
// call returns. That costs an allocation for the Frame and one for each such
// object that would otherwise have been on the stack, and spares the caller
// runtime.KeepAlive and any care about what else the argument list calls.
//
// The conversion must be written in that argument list, in a direct call to
// CallN: an address converted beforehand and passed in a variable, or a call
// through a method value such as f.Call3, gets no move to the heap. Nor does
// memory C reaches through a uintptr held anywhere else, such as a field of a
// struct it is passed; that must be heap memory the caller keeps alive.
//
// Kinds marks the arguments as Frame.Kinds does. CallN returns the integer
// result; a function that returns a float needs a Frame, for Float32Result and
// Float64Result.
type Func struct {
	Addr  uintptr
	Kinds uint64
}

// heapFrame is a Frame for one call. It is returned, so it is on the heap, and
// not inlined, so the compiler cannot see that the caller only passes it to
// cgocall, which does not keep it, and put it back on the stack.
//
//go:noinline
func heapFrame(kinds uint64) *Frame { return &Frame{Kinds: kinds} }

// frame is the heap Frame for a call through fn, which must have an address.
func (fn Func) frame() *Frame {
	if fn.Addr == 0 {
		panic("ccall: call through a nil Func")
	}
	return heapFrame(fn.Kinds)
}

// Call0..Call15 call fn with that many arguments, in C order, floats as F32
// and F64 make them.

//go:uintptrescapes
//go:noinline
func (fn Func) Call0() uintptr {
	return fn.frame().Call0(fn.Addr)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call1(a1 uintptr) uintptr {
	return fn.frame().Call1(fn.Addr, a1)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call2(a1, a2 uintptr) uintptr {
	return fn.frame().Call2(fn.Addr, a1, a2)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call3(a1, a2, a3 uintptr) uintptr {
	return fn.frame().Call3(fn.Addr, a1, a2, a3)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call4(a1, a2, a3, a4 uintptr) uintptr {
	return fn.frame().Call4(fn.Addr, a1, a2, a3, a4)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call5(a1, a2, a3, a4, a5 uintptr) uintptr {
	return fn.frame().Call5(fn.Addr, a1, a2, a3, a4, a5)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call6(a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	return fn.frame().Call6(fn.Addr, a1, a2, a3, a4, a5, a6)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call7(a1, a2, a3, a4, a5, a6, a7 uintptr) uintptr {
	return fn.frame().Call7(fn.Addr, a1, a2, a3, a4, a5, a6, a7)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call8(a1, a2, a3, a4, a5, a6, a7, a8 uintptr) uintptr {
	return fn.frame().Call8(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call9(a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr {
	return fn.frame().Call9(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call10(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 uintptr) uintptr {
	return fn.frame().Call10(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call11(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11 uintptr) uintptr {
	return fn.frame().Call11(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call12(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12 uintptr) uintptr {
	return fn.frame().Call12(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call13(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13 uintptr) uintptr {
	return fn.frame().Call13(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call14(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14 uintptr) uintptr {
	return fn.frame().Call14(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14)
}

//go:uintptrescapes
//go:noinline
func (fn Func) Call15(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 uintptr) uintptr {
	return fn.frame().Call15(fn.Addr, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15)
}
