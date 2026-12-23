//go:build !darwin && !freebsd && !linux && !netbsd && !windows

package ccall

import "errors"

// Open, Lookup and Close load libraries with dlopen on darwin, freebsd, linux
// and netbsd and with LoadLibrary on windows, and know no other OS's loader, so
// any other OS fails to build, naming the reason; the stubs below leave that
// the only error.
const _ = ccall_supports_only_darwin_freebsd_linux_netbsd_and_windows

var errOS = errors.New("unsupported OS")

func openLibrary(string, bool) (uintptr, error) { return 0, errOS }

func lookupSymbol(uintptr, string) (uintptr, error) { return 0, errOS }

func closeLibrary(uintptr) error { return errOS }

const callbackFloats = false

func newCallback(any) uintptr { return 0 }
