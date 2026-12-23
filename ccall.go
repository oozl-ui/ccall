// Package ccall calls C functions the way cgo does, without cgo.
//
// A call goes through a Func or a Frame. A Func is the safe one: its Frame is
// on the heap, and so is each object whose address its argument list
// converts, so it serves a C function that calls back into Go, and it
// allocates. A Frame allocates nothing; in exchange its caller keeps the rules
// below, and makes a call that can run Go only through a Frame that is not on
// the goroutine stack. NewCallback makes a C function pointer of a Go function.
// Open, Lookup and Close load a C library and find its functions.
//
// The Frame exists because a call that keeps its arguments safe by itself
// allocates, as a Func does. A renderer makes thousands of calls a frame against
// a zero-allocation budget.
//
// A Frame is one call's arguments, usually a local of the caller's, handed
// through the runtime's own C entry, runtime.cgocall, to an assembly
// trampoline that loads it into the C argument registers and stack. The
// linknamed cgocall's go:noescape is what lets the Frame stay a local, and it
// is not a fib: cgocall hands the pointer to a C call that returns before it
// does, which is the same promise cgo's own generated wrappers rely on with
// their own stack-allocated argument struct. A Func makes its call through a
// Frame it takes from the heap.
//
// cgocall needs a program that was started with C in it on darwin, freebsd,
// linux and netbsd: threads made by the C library, and a runtime that knows
// their stacks. With cgo that is runtime/cgo. Without cgo it is this package's
// internal/clib, on darwin and linux.
//
// # The stack must not move
//
// A binding passes a Go address as a uintptr, so the compiler treats it as a
// number: if the goroutine's stack is grown or shrunk and copied after the
// conversion and before cgocall, every pointer into it is adjusted except that
// one. C then writes an out-parameter into the freed old stack and the caller
// reads zero from the new one. A stack moves only in a function prologue's
// stack check, so the rule for a Frame is that nothing between the conversion
// and cgocall may have one: its CallN methods are go:nosplit, as is cgocall.
//
// That is why the caller supplies the Frame. A Frame declared in the function
// that converts the addresses was sized by that function's own prologue, which
// ran before the conversion, so no stack check comes between the two.
// new(Frame) does not escape, so it costs no allocation. A binding should be
// marked go:noinline, so each Frame stays in its own function: inlined, every
// call site would add the block to its caller's frame.
//
// A Func keeps the first half of this rule: the conversion is written in the
// argument list of a direct call to its CallN, not made beforehand and not
// through a method value. Then, CallN being go:uintptrescapes, the compiler
// puts the object on the heap, where no stack copy moves it, and the Frame is
// on the heap too. Only those objects move: memory C reaches through a uintptr
// held anywhere else, such as a field of a struct it is passed, must be heap
// memory the caller keeps alive.
//
// # Keeping arguments alive
//
// An argument reaches a Frame's CallN as a uintptr, and CallN is a Go method
// with a body, so the rule that keeps a uintptr(unsafe.Pointer(p)) argument's
// object alive through a call to an assembly function does not cover it. The
// collector may free an argument whose last Go mention was that conversion
// while C still reads it, so a wrapper that passes a Go pointer to a Frame
// ends with runtime.KeepAlive. A Func's go:uintptrescapes keeps those objects
// alive until its CallN returns.
//
// # Calls that reach Go
//
// A Go function C calls runs on the stack of the goroutine that made the call,
// while the call is still in C, and Go code may grow or shrink that stack,
// which copies it and frees the old one for the runtime to reuse. The move
// harms only what the call reaches on the old stack after it: the trampoline
// stores the result into a Frame there, and C writes an out-parameter there,
// into freed memory that may already hold something else, while the caller
// reads the copy, which neither write reached; and an input C reads there is
// read from freed memory. cgo copes by moving pointer arguments to the heap
// and adjusting its result slot afterwards. A Func copes the same way: its
// Frame, where the trampoline stores the result, is on the heap, and so is
// each object whose address the argument list of a direct call to its CallN
// converts.
//
// A Frame copes in two ways. With Result32 in its Kinds, for a function that
// returns nothing or at most 32 bits, it may be on the stack: the call reads it
// before C runs and never touches it again. Any other Frame has to be off the
// stack: a package variable, or a field of a heap object the caller keeps
// alive. A callback that moves the stack moves neither that Frame nor the
// result, and the call allocates nothing. When the stack did move under a Frame
// that is on it, CallN panics rather than return what is not the result. Either
// way:
//
//   - The memory C reaches through an argument must be heap memory the caller
//     keeps alive. Nothing moves a converted object to the heap for it, as a
//     Func does, so once a callback moves the stack, C reaches a stack local
//     through its old address, in freed memory.
//   - A Frame is off the stack only if its holder is, and returning a
//     pointer does not make it so. A struct that never escapes may be on the
//     stack, Frame and all, and a constructor that returns &T{...} can be
//     inlined into a caller that keeps the pointer to itself, leaving the T on
//     that caller's stack. A package variable is never on the stack, nor is
//     an object reached from one; otherwise go build -gcflags=-m says whether
//     the holder escapes to the heap.
//   - Kinds stays set from one call to the next. Set it before each call,
//     unless every call through the Frame uses the same kinds: a nested call
//     from a callback can leave it changed.
//   - It is not safe for concurrent use: two calls through one Frame at once
//     overwrite each other's arguments and result.
//   - A call through it from a callback inside its own call is safe. The outer
//     call's arguments are already loaded, and its result is stored after the
//     inner call has returned.
//
// # Arguments
//
// CallN takes a call's arguments in C order, floats included as their bits (F32
// and F64), and Kinds says which is which. Where each goes is the ABI's business,
// and the ABIs disagree:
//
//   - System V on amd64 and AAPCS64 on Linux and Windows number float arguments
//     apart from integer ones, so f(ptr, float, int) puts the int in the second
//     integer register, not the third. Integers past the registers go on the
//     stack in 8-byte slots.
//   - Apple's arm64 ABI does the same in registers but packs the stack: past the
//     eighth integer argument, each takes its own size at its own alignment, so
//     two uint32s share one 8-byte slot. glTexSubImage3D's format and type are
//     the ninth and tenth.
//   - Windows on amd64 numbers by position: the third argument goes in the third
//     integer register or the third float one, whichever its type is.
//
// A zero Kinds is a call of 8-byte integers and pointers, which every ABI places
// the same way, so it is passed as is.
//
// Arguments and results are integers, pointers and floats: a struct cannot be
// passed or returned by value.
//
// # Results
//
// CallN returns the whole integer result register, RAX on amd64 and X0 on
// arm64. Above a C result narrower than 8 bytes its bits are undefined, so a
// caller converts to the C type first: int32(r) for an int, uint8(r) for a
// uint8_t, r&0xff != 0 for a bool. A C int of -1 typically arrives as
// 0x00000000FFFFFFFF, which int(r) reads as 4294967295, and a C function that
// narrows a wider value can leave that value's upper bits in place;
// TestNarrowResults shows both. A float result is read after the call with
// Float32Result or Float64Result.
//
// # errno
//
// CallN returns the C result alone. With KeepErrno in Kinds the call also sets
// errno to 0 before the C function and reads it right after, for Errno. Reading
// it with a call of its own does not do, even on a locked thread: on darwin the
// Go runtime itself calls the C library between the two, and leaves its own
// errno there.
//
// On windows Errno is what GetLastError gives. The C runtimes keep an errno of
// their own there, each its own, which the runtime's _errno function finds on
// the calling thread: msvcrt.dll's for a function built against msvcrt,
// ucrtbase.dll's for one built against the Universal CRT.
//
// # Variadic functions
//
// A variadic C function is called like any other, each variadic argument
// passed as C's default promotions make it: a float as a double, marked
// Float64. That works where the ABI puts a variadic argument where it puts a
// fixed one:
//
//   - System V on amd64 does, and a variadic function there also reads AL as a
//     bound on the float registers it was passed, saving none when AL is zero,
//     so the trampoline sets AL to 8 on every call.
//   - AAPCS64 on Linux does.
//   - Windows on amd64 does, and also wants a variadic float among the first
//     four arguments in the integer register of its position, which the
//     trampoline loads as well.
//
// TestVariadicArgsMatchCompiledC calls a variadic function with ten doubles
// and four long longs. On System V and AAPCS64 two of the doubles are past the
// float registers, on the stack; on Windows amd64, which places by position,
// eight doubles and three long longs are. It passes on linux/amd64,
// darwin/amd64, linux/arm64 and, in CI, windows/amd64.
//
// Two ABIs do not, and a variadic call there is not supported. Apple's arm64
// ABI passes the variadic arguments on the stack, which place does not do.
// Windows' arm64 ABI passes every argument of a variadic function in the
// integer registers and on the stack, floats included, and place puts a float
// in a float register.
//
// # Cost
//
// One libc call (strlen) on an Apple M4 Max, darwin/arm64, Go 1.27, from the
// benchmarks in this package: each figure is the median of three runs'
// medians, a run being ten samples.
//
//	Func.Call1            41.1 ns   1 alloc
//	Frame.Call1           19.1 ns   0 allocs
//	Call1 via asmcgocall   9.2 ns   0 allocs
//
// A Go function called back by C adds about 30 ns to the call that led to it,
// and no allocation.
//
// The Func's allocation is its Frame; each Go object whose address a Func call
// converts, and which would otherwise have been on the stack, is one more. The
// trampoline loads every argument register and copies every stack slot
// whatever the call passes, so Call15 does the same work there as Call1.
//
// # Why not asmcgocall
//
// The last row above is rejected, and measured rather than argued about.
// Dropping cgocall for asmcgocall skips entersyscall, so the goroutine stays
// runnable as far as the scheduler knows; sysmon sees it running past its slice
// and preempts it by sending SIGURG to a thread that is inside C, and the C call
// takes the signal. Over twenty runs here, a 200 ms usleep took 200 to 205 ms
// through cgocall and returned after 15 to 105 microseconds through asmcgocall.
//
// A graphics driver blocks in ioctl or poll for a buffer swap, for a fence wait,
// and for mapping memory the GPU still holds. Every one of those would be a call
// the runtime is interrupting. Ten nanoseconds does not buy that.
//
// The asmcgocall half of the comparison is behind the `ccall_asmprobe` tag and
// needs `-ldflags=-checklinkname=0`, since Go 1.27's linker refuses a pull
// linkname to runtime.asmcgocall:
//
//	go test -tags ccall_asmprobe -ldflags=-checklinkname=0 -bench . .
//
// # Windows
//
// The ABI on amd64 is positional, so the trampoline there puts each of the
// first four arguments in both the integer and the float register of its
// position, and Kinds places nothing. cgocall needs no cgo runtime on Windows,
// so there is no internal/clib there, and Open, Lookup and Close use
// LoadLibrary, GetProcAddress and FreeLibrary.
package ccall

import "math"

// The kind of one argument, four bits each in Frame.Kinds, argument i at bits
// 4i to 4i+3. Int is 0, so a Kinds names only what is not an 8-byte integer.
// Values other than these six are invalid.
const (
	Int     = 0 // an 8-byte integer or a pointer
	Int32   = 1
	Int16   = 2
	Int8    = 3
	Float32 = 4
	Float64 = 5
)

// What a Frame's Kinds may also say, above the kinds of its arguments.
const (
	// Result32 says the C function returns nothing or at most 32 bits, not a
	// float: CallN returns them, and nothing is written to the Frame once C
	// runs. So a Frame on the goroutine's stack will do even for a call that
	// runs Go, as long as no argument points into that stack.
	Result32 = 1 << 60

	// KeepErrno has the call set errno to 0 before the C function and read it
	// right after, on the same thread and with nothing in between, for Errno.
	// Result32 has no effect beside it.
	KeepErrno = 1 << 61
)

// F32 and F64 are a float argument as CallN takes it.
func F32(x float32) uintptr { return uintptr(math.Float32bits(x)) }

func F64(x float64) uintptr { return uintptr(math.Float64bits(x)) }
