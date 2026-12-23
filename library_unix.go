//go:build darwin || freebsd || linux || netbsd

package ccall

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	// The loader's functions, and what runtime.cgocall needs to run at all: it
	// brings in runtime/cgo, or stands in for it without cgo.
	// TestImportAloneCalls pins that.
	"github.com/oozl-ui/ccall/internal/clib"
)

// The loader keeps its last error for each thread, so a call that fails and
// the dlerror that says why are made on one.

func openLibrary(name string, global bool) (uintptr, error) {
	mode := uintptr(rtldLazy | rtldLocal)
	if global {
		mode = rtldLazy | rtldGlobal
	}
	b, err := syscall.ByteSliceFromString(name)
	if err != nil {
		return 0, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h := Func{Addr: clib.Dlopen}.Call2(uintptr(unsafe.Pointer(&b[0])), mode)
	if h == 0 {
		return 0, loaderError()
	}
	return h, nil
}

func lookupSymbol(h uintptr, name string) (uintptr, error) {
	b, err := syscall.ByteSliceFromString(name)
	if err != nil {
		return 0, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p := Func{Addr: clib.Dlsym}.Call2(h, uintptr(unsafe.Pointer(&b[0])))
	if p == 0 {
		return 0, loaderError()
	}
	return p, nil
}

func closeLibrary(h uintptr) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(Func{Addr: clib.Dlclose}.Call1(h)) != 0 {
		return loaderError()
	}
	return nil
}

// loaderError is what the loader says of the last call on this thread that
// failed. A symbol can be there and its address be zero, and then it says
// nothing.
func loaderError() error {
	p := Func{Addr: clib.Dlerror}.Call0()
	if p == 0 {
		return errors.New("the address is zero")
	}
	var msg []byte
	for s := *(*unsafe.Pointer)(unsafe.Pointer(&p)); *(*byte)(s) != 0; s = unsafe.Add(s, 1) {
		msg = append(msg, *(*byte)(s))
	}
	return errors.New(string(msg))
}
