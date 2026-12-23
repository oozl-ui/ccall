# ccall

Call C functions from Go without cgo.

`ccall` loads a C library, looks up its functions and calls them with integer,
pointer and float arguments. It is built for macOS, Linux and Windows, on amd64
and arm64; [Platforms](#platforms) says what has run where. It needs no C
compiler, so `CGO_ENABLED=0` builds and cross-compiles work.

Why not the alternatives:

- **cgo** needs a C compiler for the target at build time. Building for another
  OS or architecture then needs a cross toolchain as well.
- **[purego](https://github.com/ebitengine/purego)'s `SyscallN`** needs no
  compiler either, but it allocates on every call that has an argument: it is
  variadic and its argument slice escapes. A `strlen` call through it takes
  about 58 ns and one allocation on an Apple M4 Max. A `ccall.Frame` makes the
  same call in about 19 ns with no allocation, and a callback costs about 50 ns
  and nothing where purego's costs about 280 ns and three allocations. That
  matters to code that makes thousands of C calls a frame, such as a renderer.
  purego does more: structs by value, more platforms, and Go functions made
  from C ones.

ccall makes its calls through the Go runtime's own C entry, `runtime.cgocall`,
the one cgo uses, so the scheduler knows a goroutine in a C call is in C and
does not preempt it there. Its own assembly loads the arguments. On Linux and
macOS a C call also needs a program that was started with C in it. With cgo that
is Go's own `runtime/cgo`; without it, a few hundred lines of assembly in
[`internal/clib`](internal/clib/doc.go) do the same. The module has no
dependencies.

## Install

```sh
go get github.com/oozl-ui/ccall
```

It needs Go 1.27 or later.

## Quick start

```go
package main

import (
	"fmt"
	"unsafe"

	"github.com/oozl-ui/ccall"
)

func main() {
	// Open loads the first name that loads, so one list serves the platforms below.
	libc, err := ccall.Open("libc.so.6", "/usr/lib/libSystem.B.dylib", `C:\Windows\System32\msvcrt.dll`)
	if err != nil {
		panic(err)
	}
	defer libc.Close()

	strlen, err := libc.Lookup("strlen")
	if err != nil {
		panic(err)
	}

	s := []byte("hello, C\x00")
	n := ccall.Func{Addr: strlen}.Call1(uintptr(unsafe.Pointer(&s[0])))
	fmt.Println(n) // 8
}
```

If no name loads, `Open`'s error lists every name it tried, then the last
one's own error. `Lookup` of a missing symbol returns an error that names the
symbol. On a zero `Library`, `Lookup` and `Close` return an error instead of
passing a null handle to the loader.

On Windows a bare name such as `msvcrt.dll` goes through `LoadLibrary`'s
default search order: the application's directory first, then the system
directories, then the current directory and `PATH`. That leaves it open to DLL
preloading. Pass an absolute path to load a specific system DLL, as the example
does.

## Two ways to call

There are two ways to make a call. They differ in what they allow and in what
they cost.

### `Func`: safe, and it allocates

```go
r := ccall.Func{Addr: fn, Kinds: kinds}.Call3(a1, a2, a3)
```

A `Func` keeps its own part of the call off the goroutine stack. Each call
takes its `Frame` from the heap. Each `CallN` is `//go:uintptrescapes`, so when
an argument converts an address, `uintptr(unsafe.Pointer(&x))`, the compiler
puts `x` on the heap and keeps it alive until the call returns.

One of `Frame`'s rules still holds: **convert addresses inside the `CallN`
argument list, in a direct call.** An address converted beforehand and passed
in a variable, or a call through a method value (`call := f.Call3`), gets no
move to the heap. And only those objects move: memory C reaches through a
`uintptr` held anywhere else, such as a field of a struct you pass it, must be
heap memory you keep alive.

Kept to that rule, a `Func` serves a C function that calls back into Go, such
as `qsort` or `bsearch` with a Go comparator. A Go callback runs on the stack of
the goroutine that made the call, and it may grow that stack: the runtime
copies it and frees the old one, which it may then reuse. Only what the call
reaches on the old stack after the move is affected. A result or out-parameter
written there lands in freed memory and corrupts whatever the runtime may have
put there since, rather than only being lost, and an input C reads there is
read from freed memory. A `Func` keeps all of these off the stack: it stores
the result in its `Frame` on the heap, and the rule above puts each converted
object there too.

It costs one allocation for the `Frame`, plus one for each local whose address
the call converts. `CallN` returns the integer result. A function that returns
a float needs a `Frame`. Calling a `Func` whose `Addr` is zero panics.

### `Frame`: no allocation, with rules

```go
//go:noinline
func strlen(s *byte) uintptr {
	n := new(ccall.Frame).Call1(strlenAddr, uintptr(unsafe.Pointer(s)))
	runtime.KeepAlive(s)
	return n
}
```

`new(ccall.Frame)` does not escape, so the `Frame` lives on the caller's stack
and the call allocates nothing. In exchange, the caller keeps three rules plus
one:

1. **Convert addresses inside the `CallN` argument list.** Write
   `uintptr(unsafe.Pointer(p))` in the call itself, not in a variable before
   it.
2. **After a conversion, nothing in that argument list may call a function.**
   Any function's prologue may grow the goroutine stack and move it. The
   converted address would then point into the old stack: C writes there, and
   the caller reads the new copy, untouched. `ccall.F32` and `ccall.F64` are
   fine: the compiler puts them in place.
3. **`runtime.KeepAlive` each pointer after the call.** `CallN` is a Go method,
   not an assembly function, so Go's rule that keeps a converted pointer's
   object alive during the call does not cover it.

Plus one: **a call that can run Go needs more care.** A callback that grows the
stack copies it, `Frame` included, and frees the old one, so nothing C or the
trampoline still writes there arrives.

- With `ccall.Result32` in `Kinds`, for a function that returns nothing or at
  most 32 bits, a `Frame` on the stack is fine: nothing is written to it once C
  runs. Out-parameters and structs on the stack are not.
- Otherwise use a `Func`, or a [`Frame` off the stack](#a-frame-off-the-stack).
  A `Frame` whose stack did move panics.

Declaring the `Frame` in the function that converts the addresses, as above,
is what makes this work. That function's prologue sized the `Frame` before any
conversion, and the `CallN` methods are `//go:nosplit`, so nothing can move the
stack between the conversion and C. Marking such a function `//go:noinline`
keeps each `Frame` in its own function's stack frame rather than in every
caller's.

### A `Frame` off the stack

```go
// Conn holds the Frame for wl_display_dispatch, which runs Go listeners.
type Conn struct {
	display uintptr // the C wl_display
	frame   ccall.Frame
}

// current is a package variable, so the Conn it points to is on the heap,
// whether or not Dial is inlined.
var current *Conn

func Dial(display uintptr) *Conn {
	current = &Conn{display: display}
	return current
}

func (c *Conn) Dispatch() int {
	return int(int32(c.frame.Call1(wlDisplayDispatch, c.display)))
}
```

A `Frame` that is not on a goroutine stack, such as a package variable or a
field of a heap object you keep alive, may make a call that runs Go, and the
call still allocates nothing. The call reads every argument into the C
registers and stack before C runs, touches the `Frame` not at all while C runs,
and stores the result through it only after C returns. A callback that moves
the stack moves neither the `Frame` nor the result. In exchange:

- **What C reaches through an argument must be heap memory you keep alive.**
  Nothing moves a converted object to the heap, as a `Func`'s
  `//go:uintptrescapes` does, so once a callback moves the stack, C reaches a
  stack local through its old address, in freed memory.
- **Its holder must be on the heap, and returning a pointer does not make it
  so.** A struct that never escapes may live on the stack, `Frame` field and
  all, and a constructor that returns `&Conn{...}` can be inlined into a caller
  that keeps the pointer to itself, leaving the `Conn` on that caller's stack.
  Keep the holder in a package variable or reach it from one, as above, or
  check with `go build -gcflags=-m` that it escapes to the heap.
- **`Kinds` stays set from one call to the next.** Set it before each call,
  unless every call through the `Frame` uses the same kinds: a nested call
  from a callback can leave it changed.
- **One call at a time.** A `Frame` is not safe for concurrent use: two calls
  through it at once overwrite each other's arguments and result.
- **A call through it from a callback inside its own call is safe.** The outer
  call's arguments are already loaded, and its result is stored after the
  inner call returns.

## Callbacks

`NewCallback` makes a C function pointer of a Go function, to pass to a C
function that takes one:

```go
// int (*)(const void *, const void *), over int32s
var ascending = ccall.NewCallback(func(a, b *int32) uintptr {
	return uintptr(cmp.Compare(*a, *b))
})

list := []int32{3, 1, 2}
ccall.Func{Addr: qsort}.Call4(uintptr(unsafe.Pointer(&list[0])), 3, 4, ascending)
```

The Go function takes up to fifteen integers, bools, pointers and floats, of the
C function type's own widths, and returns one integer or pointer of eight bytes;
for a C function type that returns nothing, return 0. Floats work everywhere but
on Windows, where `syscall.NewCallback` makes the callback and takes none.

- **It is made for good.** A program can make 2,000, and none is ever freed.
  Make each once, in a package variable, and tell its uses apart by the user
  data pointer C passes back.
- **The call that leads to a callback** goes through a `Func`, or a `Frame` that
  may: see [above](#frame-no-allocation-with-rules).
- **It allocates nothing** with up to nine integers and eight floats.
- **Any thread may call it**, one C started too. There it takes about a
  microsecond, since the thread borrows a place in Go's scheduler for each call,
  and a panic, or a `runtime.Goexit` such as `t.Fatal` makes, ends the program.

## Kinds

`CallN` takes every argument as a `uintptr`, in C order. `Kinds` says which
ones are not 8-byte integers, 4 bits per argument, argument `i` (from 0) at bits
`4i` to `4i+3`:

| constant | value | argument |
|---|---|---|
| `Int` | 0 | 8-byte integer or pointer (the default) |
| `Int32` | 1 | 4-byte integer |
| `Int16` | 2 | 2-byte integer |
| `Int8` | 3 | 1-byte integer or bool |
| `Float32` | 4 | `float`, passed as `ccall.F32(x)` |
| `Float64` | 5 | `double`, passed as `ccall.F64(x)` |

Values other than the six constants are invalid.

```go
// double ldexp(double x, int exp)
f := &ccall.Frame{Kinds: ccall.Float64 | ccall.Int32<<4}
f.Call2(ldexp, ccall.F64(1.5), 3)
fmt.Println(f.Float64Result()) // 12
```

Floats must be marked: they go in float registers, and most ABIs number them
apart from the integers. Narrow integers must be marked too, because Apple's
arm64 ABI packs stack arguments by size: two `uint32`s past the eighth integer
argument share one 8-byte slot. Pass a narrow integer as `uintptr(v)` of a
variable of its Go type, so a negative value arrives sign-extended.

A zero `Kinds` means every argument is an 8-byte integer or pointer. Read a
float result with `Frame.Float32Result` or `Frame.Float64Result` after the
call.

`CallN` returns the whole integer result register, RAX on amd64 and X0 on
arm64. Above a C result narrower than 8 bytes, its bits are undefined, so
convert to the C type before using it: `int32(r)` for an `int`, `uint8(r)` for
a `uint8_t`, `r&0xff != 0` for a `bool`. A C `int` of -1 typically arrives as
`0x00000000FFFFFFFF`, which `int(r)` reads as 4294967295, and a C function that
narrows a wider value can leave that value's upper bits in place.
`TestNarrowResults` shows both.

## errno

With `ccall.KeepErrno` in `Kinds`, a `Frame` keeps the errno its call left:

```go
f := &ccall.Frame{Kinds: ccall.KeepErrno}
if int32(f.Call2(mkdir, uintptr(unsafe.Pointer(&path[0])), 0o755)) == -1 {
	return f.Errno() // a syscall.Errno, so an error
}
```

It is read by the call itself. Do not read it with a call of its own, even on a
locked thread: on macOS the Go runtime calls the C library in between, and
leaves its own errno there.

On Windows `Errno` is `GetLastError`'s. The C runtimes keep an errno of their
own there, each its own: call `_errno` of the one the called function uses, with
the goroutine locked to its thread.

## Limits

- No struct is passed or returned by value.
- Variadic C functions, such as `printf`, only where the ABI puts a variadic
  argument where it puts a fixed one; see [Variadic functions](#variadic-functions).
- At most 15 arguments: `Call0` to `Call15`.
- amd64 and arm64 only. Other architectures fail to build with
  `undefined: ccall_supports_only_amd64_and_arm64`.
- darwin, freebsd, linux, netbsd and windows only. Other operating systems
  fail to build with
  `undefined: ccall_supports_only_darwin_freebsd_linux_netbsd_and_windows`.

### Variadic functions

A variadic call goes through a `Frame` or a `Func` like any other, with each
variadic argument passed as C's default promotions make it: a `float` as a
double, `ccall.F64(float64(x))`, marked `Float64`. A test calls a variadic C
function with ten doubles and four `long long`s. On System V amd64 and AAPCS64,
eight of the doubles and all four `long long`s go in registers and two doubles
on the stack. On Windows x64, which places by position, two doubles and one
`long long` go in registers, and eight doubles and three `long long`s on the
stack:

| platform | variadic calls |
|---|---|
| linux/amd64, darwin/amd64, linux/arm64 | yes; the test passes in `make abi` and in CI |
| windows/amd64 | yes; the test passes in CI |
| darwin/arm64, ios/arm64 | **no** |
| windows/arm64 | **no** |

- **System V amd64**, on Linux and macOS, puts variadic arguments where it
  puts fixed ones, and a variadic function reads AL as a bound on the float
  registers it was passed. ccall's amd64 trampoline sets AL to 8 on every
  call; with AL 0 the test fails, as the function saves no float register.
- **AAPCS64 on Linux** puts variadic arguments where it puts fixed ones.
- **Windows x64** also wants a variadic float among the first four arguments
  in the integer register of its position. The trampoline there loads each of
  the first four into both.
- **Apple's arm64 ABI** puts the variadic arguments on the stack, and ccall
  puts them in registers.
- **Windows' arm64 ABI** passes every argument of a variadic function in the
  integer registers and on the stack, floats included, and ccall puts a float
  in a float register.

## Platforms

`make abi` runs the whole test suite eight times. Each of the four platforms
below runs once with cgo and once without:

| platform | where it runs |
|---|---|
| darwin/arm64 | natively on an Apple M4 Max |
| darwin/amd64 | under Rosetta 2 on the same machine |
| linux/arm64 | in Docker, `golang:1.27` |
| linux/amd64 | in Docker, `golang:1.27` |

The runs with cgo call C functions built by the platform's own compiler. These
check that C reads each argument as passed, in registers and on the stack, at
its width and with its sign, that the C stack is aligned at the call, and that a
callback leaves C's registers as they were. Outside darwin/arm64 they also call
a variadic C function. The runs without cgo call libc from sixteen threads at
once, and are called back on threads C started.

Rosetta, and Docker on such a Mac, forgive a misaligned x86 stack, which a real
processor does not. `make align` runs the linux/amd64 tests without cgo under
qemu, which does not either.

CI runs the suite on GitHub's hosted runners: the four platforms above and
windows/amd64 with cgo and without, and windows/arm64 without, since that
runner's gcc targets x86-64. It also runs the tests as `-gcflags='all=-N -l'`
builds, which is what a debugger builds, and with the race detector.

**freebsd and netbsd** need cgo, and neither `make abi` nor CI runs them. With
`CGO_ENABLED=0` they fail to build with
`undefined: ccall_needs_cgo_on_this_system`.

### Without cgo on Linux

A program that imports this module calls the C library, so it is dynamically
linked, with `CGO_ENABLED=0` too, and needs glibc:

- It does not start in a `scratch` image, nor on Alpine without `gcompat`.
- `syscall.AllThreadsSyscall` returns `ENOTSUP`. `syscall.Setuid` and its like
  go through the C library, as with cgo, and work.
- The runtime no longer ends the program when all goroutines are asleep.

### Beside purego

A Go program has room for one stand-in for `runtime/cgo`. A program that imports
both this module, or one built on it, and
[purego](https://github.com/ebitengine/purego), and is built with
`CGO_ENABLED=0` for Linux or macOS, stops at the linker:

```
duplicated definition of symbol runtime.iscgo, from github.com/oozl-ui/ccall/internal/clib and github.com/ebitengine/purego/internal/fakecgo
```

Build it with `-tags ccall_purego`, which leaves that part to purego. With cgo,
and on Windows, both work together as they are. `TestBesidePurego` checks all
three.

### A new Go release

Without cgo, `internal/clib` does for the Go runtime what `runtime/cgo` does
otherwise. `TestRuntimeAsks` reads the installed Go's `runtime/cgo` and fails
when it does something new, or the code this module follows has changed.

## Cost

One `strlen` call on an Apple M4 Max (darwin/arm64, Go 1.27). Each figure is
the median of three runs' medians, ten samples a run:

| call | time | allocations |
|---|---|---|
| `ccall.Func.Call1` | 41.1 ns | 1 |
| `ccall.Frame.Call1` | 19.1 ns | 0 |
| the same, of a Go callback of six arguments | 49 ns | 0 |
| `Call1` through `runtime.asmcgocall` (not used) | 9.2 ns | 0 |

The last row skips `cgocall`'s syscall bookkeeping, and the package doc
explains why ccall does not: the scheduler then preempts the goroutine while
it is inside C, and the C call takes the signal. Measured over twenty runs: a
200 ms `usleep` called through it returned after 15 to 105 µs.

## License

MIT. See [LICENSE](LICENSE).
