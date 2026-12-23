package ccall

import (
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

// trampolineABI0 holds the address of trampoline<>, this package's assembly C
// function that takes a *Frame, makes its call and stores the results back.
var trampolineABI0 uintptr

// trampoline is trampolineABI0 as cgocall takes it, converted once so the
// nosplit path makes no call before cgocall's.
var trampoline = fnPtr(trampolineABI0)

// cgocall is the runtime's own C entry: it enters a syscall, switches to the
// system stack, and calls fn with arg.
//
//go:linkname cgocall runtime.cgocall
//go:noescape
func cgocall(fn, arg unsafe.Pointer) int32

// Frame is one C call's argument block, declared by the function that converts
// the call's Go addresses: new(ccall.Frame).CallN(...). The package comment says
// why, and what Kinds is, and on what terms a call that may run Go goes through
// one. CallN with fn 0 crashes in C, where a Func panics.
//
// The trampoline reads fn, a1..a15 and floats at the offsets go_asm.h gives
// before the call. After it, unless Kinds has Result32, it writes the integer
// result to a1 and the float result to floats[0], and errno if it is asked for.
type Frame struct {
	fn                                                               uintptr
	a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 uintptr
	floats                                                           [8]uintptr // the float registers' values, in order
	Kinds                                                            uint64
	errno                                                            uint32
}

// Errno is the C library's errno after the last call, and on Windows what
// GetLastError gives, when Kinds had KeepErrno; 0 means the call set none. It is
// what the function called says it is only if that function reports a failure:
// a C function may set errno and succeed.
func (f *Frame) Errno() syscall.Errno { return syscall.Errno(f.errno) }

// Float32Result and Float64Result read a float return after CallN.
func (f *Frame) Float32Result() float32 { return math.Float32frombits(uint32(f.floats[0])) }

func (f *Frame) Float64Result() float64 { return math.Float64frombits(uint64(f.floats[0])) }

// positional is the Windows x64 ABI.
const positional = runtime.GOOS == "windows" && runtime.GOARCH == "amd64"

// packedStack is Apple's arm64 ABI, which packs stack arguments by size.
const packedStack = runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "ios")

// place moves the first n arguments, held in a1..an in C order, to where the
// ABI reads them: integers into the a slots that are registers, floats into
// floats, and whatever overflows either onto the stack in the order it came,
// which is a(intRegs+1) to a15, the block the trampoline copies to the C stack
// as it is. Every write lands at or before the slot it was read from, since
// each argument before it took a register or a stack place of its own, so it
// works in place. On windows/amd64 an argument's position alone says where it
// goes, and the trampoline puts each of the first four in both registers of its
// position.
//
//go:nosplit
func (f *Frame) place(n int) {
	if positional {
		return
	}
	a := (*[15]uintptr)(unsafe.Pointer(&f.a1))
	stack := unsafe.Pointer(&a[intRegs])
	ints, floats, off := 0, 0, uintptr(0)
	for i := 0; i < n; i++ {
		v := a[i]
		k := f.Kinds >> (4 * i) & 0xf
		switch {
		case k >= Float32 && floats < 8:
			f.floats[floats] = v
			floats++
			continue
		case k < Float32 && ints < intRegs:
			a[ints] = v
			ints++
			continue
		}
		size := uintptr(8)
		if packedStack {
			switch k {
			case Float32:
				size = 4
			case Float64:
			default:
				size >>= k
			}
			off = (off + size - 1) &^ (size - 1)
		}
		p := unsafe.Add(stack, off)
		switch size {
		case 8:
			*(*uint64)(p) = uint64(v)
		case 4:
			*(*uint32)(p) = uint32(v)
		case 2:
			*(*uint16)(p) = uint16(v)
		default:
			*(*uint8)(p) = uint8(v)
		}
		off += size
	}
}

// Call0..Call15 name an argument count so a call passes what it has rather than
// padding to fifteen. They are nosplit, like cgocall, so the stack cannot grow
// or shrink between the caller converting an address and C using it.

//go:nosplit
func (f *Frame) Call0(fn uintptr) uintptr {
	f.fn = fn
	return f.call(0)
}

//go:nosplit
func (f *Frame) Call1(fn, a1 uintptr) uintptr {
	f.fn = fn
	f.a1 = a1
	return f.call(1)
}

//go:nosplit
func (f *Frame) Call2(fn, a1, a2 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2 = a1, a2
	return f.call(2)
}

//go:nosplit
func (f *Frame) Call3(fn, a1, a2, a3 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3 = a1, a2, a3
	return f.call(3)
}

//go:nosplit
func (f *Frame) Call4(fn, a1, a2, a3, a4 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4 = a1, a2, a3, a4
	return f.call(4)
}

//go:nosplit
func (f *Frame) Call5(fn, a1, a2, a3, a4, a5 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5 = a1, a2, a3, a4, a5
	return f.call(5)
}

//go:nosplit
func (f *Frame) Call6(fn, a1, a2, a3, a4, a5, a6 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6 = a1, a2, a3, a4, a5, a6
	return f.call(6)
}

//go:nosplit
func (f *Frame) Call7(fn, a1, a2, a3, a4, a5, a6, a7 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7 = a1, a2, a3, a4, a5, a6, a7
	return f.call(7)
}

//go:nosplit
func (f *Frame) Call8(fn, a1, a2, a3, a4, a5, a6, a7, a8 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8 = a1, a2, a3, a4, a5, a6, a7, a8
	return f.call(8)
}

//go:nosplit
func (f *Frame) Call9(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9 = a1, a2, a3, a4, a5, a6, a7, a8, a9
	return f.call(9)
}

//go:nosplit
func (f *Frame) Call10(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10
	return f.call(10)
}

//go:nosplit
func (f *Frame) Call11(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10, f.a11 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11
	return f.call(11)
}

//go:nosplit
func (f *Frame) Call12(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10, f.a11, f.a12 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12
	return f.call(12)
}

//go:nosplit
func (f *Frame) Call13(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10, f.a11, f.a12, f.a13 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13
	return f.call(13)
}

//go:nosplit
func (f *Frame) Call14(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10, f.a11, f.a12, f.a13, f.a14 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14
	return f.call(14)
}

//go:nosplit
func (f *Frame) Call15(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 uintptr) uintptr {
	f.fn = fn
	f.a1, f.a2, f.a3, f.a4, f.a5, f.a6, f.a7, f.a8, f.a9, f.a10, f.a11, f.a12, f.a13, f.a14, f.a15 = a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15
	return f.call(15)
}

//go:nosplit
func (f *Frame) call(n int) uintptr {
	if f.Kinds&^(Result32|KeepErrno) != 0 {
		f.place(n)
	}
	at := uintptr(unsafe.Pointer(f))
	r := cgocall(trampoline, unsafe.Pointer(f))
	if f.Kinds&(Result32|KeepErrno) == Result32 {
		return uintptr(uint32(r))
	}
	// Only a Frame on the stack has another address now, and only if the stack
	// moved, which C's calling Go can do. The result went where it was.
	if uintptr(unsafe.Pointer(f)) != at {
		frameMoved()
	}
	return f.a1
}

//go:noinline
func frameMoved() {
	panic("ccall: C called Go through a Frame on the goroutine's stack, and the stack moved: use a Func, a Frame on the heap, or Result32")
}

// fnPtr turns the trampoline's address into a pointer. The laundering keeps go
// vet's unsafeptr check quiet: this is a C address that never was a Go pointer,
// the one case the rule is not protecting against.
func fnPtr(u uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&u))
}
