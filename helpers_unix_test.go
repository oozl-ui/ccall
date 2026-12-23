//go:build !windows

package ccall

import (
	"runtime"
	"testing"
)

// libc is where these find a C function to call. Any exported symbol with a
// known answer would do; strlen is the one every platform has.
func libc() string {
	switch runtime.GOOS {
	case "darwin":
		return "/usr/lib/libSystem.B.dylib"
	case "linux":
		return "libc.so.6"
	case "freebsd", "netbsd":
		return "libc.so"
	}
	return ""
}

// libm is where the float functions are: libSystem on darwin, its own library elsewhere.
func libm() string {
	switch runtime.GOOS {
	case "darwin":
		return libc()
	case "linux":
		return "libm.so.6"
	case "freebsd", "netbsd":
		return "libm.so"
	}
	return ""
}

func sym(t testing.TB, name string) uintptr { t.Helper(); return symIn(t, libc(), name) }

func symIn(t testing.TB, lib, name string) uintptr {
	t.Helper()
	if lib == "" {
		t.Skipf("no libc path known for %s", runtime.GOOS)
	}
	h, err := openLibrary(lib, true)
	if err != nil {
		t.Fatalf("cannot open %s: %v", lib, err)
	}
	p, err := lookupSymbol(h, name)
	if err != nil {
		t.Skipf("cannot resolve %s: %v", name, err)
	}
	return p
}

// errnoLocation is libc's function that returns the calling thread's errno
// address.
func errnoLocation(t testing.TB) uintptr {
	t.Helper()
	switch runtime.GOOS {
	case "linux":
		return sym(t, "__errno_location")
	case "darwin", "freebsd":
		return sym(t, "__error")
	case "netbsd":
		return sym(t, "__errno")
	}
	t.Skipf("no errno location function known for %s", runtime.GOOS)
	return 0
}
