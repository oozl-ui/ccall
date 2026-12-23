//go:build !cgo && ccall_purego

package clib

import _ "unsafe" // for go:linkname

//go:linkname iscgo runtime.iscgo
var iscgo bool

// The tag leaves the start-up to purego, so without it no C call would work.
func init() {
	if !iscgo {
		panic("ccall: built with the tag ccall_purego, but the program does not import github.com/ebitengine/purego")
	}
}
