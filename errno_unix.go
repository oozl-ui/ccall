//go:build darwin || freebsd || linux || netbsd

package ccall

import "github.com/oozl-ui/ccall/internal/clib"

// errnoAddr is C's function for the address of errno, for the trampoline.
//
//lint:ignore U1000 only the assembly uses it
var errnoAddr = clib.ErrnoAddr
