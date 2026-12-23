package ccall

import "syscall"

func openLibrary(name string, _ bool) (uintptr, error) {
	h, err := syscall.LoadLibrary(name)
	return uintptr(h), err
}

func lookupSymbol(h uintptr, name string) (uintptr, error) {
	return syscall.GetProcAddress(syscall.Handle(h), name)
}

func closeLibrary(h uintptr) error { return syscall.FreeLibrary(syscall.Handle(h)) }
