//go:build freebsd || linux || netbsd

package ccall

// rtldLocal is 0 but on netbsd, where dlopen takes neither for it too.
const (
	rtldLazy   = 0x1
	rtldLocal  = 0
	rtldGlobal = 0x100
)
