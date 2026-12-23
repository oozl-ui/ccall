//go:build darwin || freebsd || linux || netbsd

package ccall

import (
	"fmt"
	"math"
	"reflect"
	"sync"
	"unsafe"
)

const (
	maxCallbacks = 2048 // the entries of callbackTable
	floatRegs    = 8    // how many float arguments C passes in registers
	// goInts is how many integer arguments Go's own calling convention passes
	// in registers on both architectures: nine on amd64, sixteen on arm64. For
	// floats it is more than the eight goFunc has.
	goInts         = 9
	callbackFloats = true
)

// callbacks are the Go functions C has pointers to. One is written before its
// pointer exists and never again.
var callbacks struct {
	sync.Mutex
	n    int
	made [maxCallbacks]callbackFunc
}

// callbackFunc is a function to call back.
type callbackFunc struct {
	fn   any
	args []callbackArg
	call goFunc // fn, if registers hold all its arguments in Go
}

// goFunc is a Go function of up to nine integers and eight floats, in any
// order. Go passes each integer in the next of its integer registers and each
// float in the next of its float registers, whatever their widths, and lets the
// unused bits and registers hold anything, so one type serves to call them all:
// a float32 is the low half of its float64.
type goFunc func(a, b, c, d, e, f, g, h, i uintptr, r, s, t, u, v, w, x, y float64) uintptr

// callbackArg is where C leaves an argument: in a register, counted over the
// integer ones and then the float ones, or on the stack, at an offset there.
type callbackArg struct {
	float, stacked bool
	at, size       uintptr
}

// callbackCall is one call from C, as callback_*.s lays it out in C's stack.
type callbackCall struct {
	index  uintptr
	regs   *[intRegs + floatRegs]uintptr
	stack  unsafe.Pointer
	result uintptr
}

// callbackBase is the address of the first entry of callbackTable.
func callbackBase() uintptr

// dispatchFunc is dispatch for callback_*.s, which needs the address of the
// function itself and not of the wrapper assembly gets.
//
//lint:ignore U1000 only the assembly uses it
var dispatchFunc = dispatch

func newCallback(fn any) uintptr {
	c := callbackFunc{fn: fn}
	var ints, floats, off uintptr
	for t := range reflect.TypeOf(fn).Ins() {
		a := callbackArg{float: isFloat(t.Kind()), size: t.Size()}
		next, base, regs := &ints, uintptr(0), uintptr(intRegs)
		if a.float {
			next, base, regs = &floats, intRegs, floatRegs
		}
		if *next < regs {
			a.at = base + *next
		} else {
			width := uintptr(8)
			if packedStack {
				width = a.size
			}
			off = (off + width - 1) &^ (width - 1)
			a.stacked, a.at = true, off
			off += width
		}
		*next++
		c.args = append(c.args, a)
	}
	if ints <= goInts && floats <= floatRegs {
		// A func value is a pointer to its closure, which is what an interface
		// holds of it.
		closure := (*[2]unsafe.Pointer)(unsafe.Pointer(&fn))[1]
		c.call = *(*goFunc)(unsafe.Pointer(&closure))
	}
	callbacks.Lock()
	defer callbacks.Unlock()
	if callbacks.n == maxCallbacks {
		panic(fmt.Sprintf("ccall: NewCallback: a program has at most %d callbacks", maxCallbacks))
	}
	callbacks.made[callbacks.n] = c
	callbacks.n++
	return callbackBase() + uintptr(callbacks.n-1)*callbackEntry
}

// dispatch runs the Go function a call from C is for.
func dispatch(a *callbackCall) {
	c := &callbacks.made[a.index]
	if c.call == nil {
		a.result = c.reflectCall(a)
		return
	}
	var i [goInts]uintptr
	var f [floatRegs]float64
	ints, floats := 0, 0
	for k := range c.args {
		if w := c.args[k].word(a); c.args[k].float {
			f[floats] = math.Float64frombits(uint64(w))
			floats++
		} else {
			i[ints] = w
			ints++
		}
	}
	a.result = c.call(i[0], i[1], i[2], i[3], i[4], i[5], i[6], i[7], i[8],
		f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7])
}

// word is the argument in a call, with anything above its size.
func (p *callbackArg) word(a *callbackCall) uintptr {
	if !p.stacked {
		return a.regs[p.at]
	}
	at := unsafe.Add(a.stack, p.at)
	switch p.size {
	case 1:
		return uintptr(*(*uint8)(at))
	case 2:
		return uintptr(*(*uint16)(at))
	case 4:
		return uintptr(*(*uint32)(at))
	}
	return *(*uintptr)(at)
}

// reflectCall is for more arguments than Go has registers for. It allocates.
func (c *callbackFunc) reflectCall(a *callbackCall) uintptr {
	fn := reflect.ValueOf(c.fn)
	args := make([]reflect.Value, len(c.args))
	for i := range args {
		v, w := reflect.New(fn.Type().In(i)), c.args[i].word(a)
		size := c.args[i].size
		copy(unsafe.Slice((*byte)(v.UnsafePointer()), size), unsafe.Slice((*byte)(unsafe.Pointer(&w)), size))
		args[i] = v.Elem()
	}
	r := reflect.New(fn.Type().Out(0))
	r.Elem().Set(fn.Call(args)[0])
	return *(*uintptr)(r.UnsafePointer())
}
