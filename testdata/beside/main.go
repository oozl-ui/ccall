// Command beside imports ccall and purego, each of which can start C in a
// program without cgo. It calls strlen through both, and has C call back
// through both. TestBesidePurego builds it.
package main

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/oozl-ui/ccall"
)

func main() {
	lib, err := ccall.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	strlen, err := lib.Lookup("strlen")
	if err != nil {
		panic(err)
	}
	text := []byte("beside\x00")
	p := uintptr(unsafe.Pointer(&text[0]))
	theirs, _, _ := purego.SyscallN(strlen, p)
	twice := func(n uintptr) uintptr { return n * 2 }
	back, _, _ := purego.SyscallN(ccall.NewCallback(twice), 21)
	fmt.Println(ccall.Func{Addr: strlen}.Call1(uintptr(unsafe.Pointer(&text[0]))), theirs,
		ccall.Func{Addr: purego.NewCallback(twice)}.Call1(21), back)
}
