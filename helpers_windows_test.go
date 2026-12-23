package ccall

import (
	"syscall"
	"testing"
)

// libc and libm are msvcrt.dll, which has both the string and the float functions.
func libc() string { return "msvcrt.dll" }

func libm() string { return "msvcrt.dll" }

func sym(t testing.TB, name string) uintptr { t.Helper(); return symIn(t, libc(), name) }

func symIn(t testing.TB, lib, name string) uintptr {
	t.Helper()
	h, err := syscall.LoadLibrary(lib)
	if err != nil {
		t.Skipf("%s: %v", lib, err)
	}
	p, err := syscall.GetProcAddress(h, name)
	if err != nil {
		t.Skipf("%s: %v", name, err)
	}
	return p
}

// errnoLocation is msvcrt's function that returns the calling thread's errno
// address.
func errnoLocation(t testing.TB) uintptr { t.Helper(); return sym(t, "_errno") }
