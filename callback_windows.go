package ccall

import "syscall"

const callbackFloats = false // syscall.NewCallback takes none

func newCallback(fn any) uintptr { return syscall.NewCallback(fn) }
