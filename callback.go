package ccall

import (
	"fmt"
	"reflect"
)

// maxCallbackArgs is as many as a call here takes.
const maxCallbackArgs = 15

// NewCallback returns a C function pointer that calls fn: what a C function
// that takes a callback is to be given.
//
// fn is a function of at most fifteen arguments, each an integer, a bool, a
// pointer or a float, with one result, an integer or a pointer of eight bytes,
// such as uintptr. Its argument types are the C function type's: an int32 for
// an int, a uintptr or a pointer for a pointer. For a C function type that
// returns nothing it returns 0. On Windows it takes no float, as
// syscall.NewCallback makes it there. NewCallback panics when fn is not such a
// function.
//
// It is made for good: a program can make 2,000 of them, and none is ever
// freed, nor what its closure holds. So make each once, in a package variable
// or by sync.OnceValue, and tell its uses apart by an argument, the user data
// pointer most C callbacks have, and not by a closure for each use.
//
// fn runs on the goroutine whose C call led to it, or, when C calls from a
// thread Go did not start, on a goroutine of its own. A callback can move the
// goroutine's stack, so the call that leads to one goes through a Func, or a
// Frame on the terms the package comment gives. A panic that fn lets out goes on into the Go
// code below that call, and C's functions in between never return. On a thread
// C started there is none below: a panic there, or runtime.Goexit, ends the
// program.
//
// A callback allocates nothing with up to nine integers and eight floats.
func NewCallback(fn any) uintptr {
	t := reflect.TypeOf(fn)
	if t == nil || t.Kind() != reflect.Func || reflect.ValueOf(fn).IsNil() {
		panic("ccall: NewCallback needs a function")
	}
	if t.IsVariadic() || t.NumIn() > maxCallbackArgs {
		panic(fmt.Sprintf("ccall: NewCallback: %v is variadic or has more than %d arguments", t, maxCallbackArgs))
	}
	for i := range t.NumIn() {
		switch k := t.In(i).Kind(); {
		case isFloat(k) && !callbackFloats:
			panic(fmt.Sprintf("ccall: NewCallback: argument %d of %v is a float, which Windows has no callback for here", i, t))
		case !isWord(k) && !isFloat(k):
			panic(fmt.Sprintf("ccall: NewCallback: argument %d of %v is not an integer, a bool, a pointer or a float", i, t))
		}
	}
	if t.NumOut() != 1 || !isWord(t.Out(0).Kind()) || t.Out(0).Size() != 8 {
		panic(fmt.Sprintf("ccall: NewCallback: %v does not have one result, an integer or a pointer of eight bytes", t))
	}
	return newCallback(fn)
}

// isWord reports that C passes a value of kind k in an integer register.
func isWord(k reflect.Kind) bool {
	return reflect.Bool <= k && k <= reflect.Uintptr || k == reflect.Pointer || k == reflect.UnsafePointer
}

func isFloat(k reflect.Kind) bool { return k == reflect.Float32 || k == reflect.Float64 }
