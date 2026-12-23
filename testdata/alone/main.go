// Command alone calls C through package ccall and imports nothing else that
// could set up a C runtime, so that, built with CGO_ENABLED=0, it shows the
// package brings what runtime.cgocall needs by itself. TestImportAloneCalls
// runs it:
//
//	CGO_ENABLED=0 go run ./testdata/alone <C library> <text>
//
// It opens the library, looks up strlen, calls it on text through a
// ccall.Func and prints the length.
package main

import (
	"fmt"
	"os"
	"unsafe"

	"github.com/oozl-ui/ccall"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: alone <C library> <text>")
		os.Exit(2)
	}
	lib, err := ccall.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	strlen, err := lib.Lookup("strlen")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := append([]byte(os.Args[2]), 0)
	fmt.Println(ccall.Func{Addr: strlen}.Call1(uintptr(unsafe.Pointer(&text[0]))))
}
