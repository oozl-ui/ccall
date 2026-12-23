package ccall

import (
	"errors"
	"strings"
)

// Library is a loaded C library: the handle dlopen returns on unix, and the
// module handle LoadLibrary returns on Windows. The zero Library is not open.
type Library uintptr

// Open loads the first of names that loads, so names can list one library's
// names in order of preference: a versioned file name, then the bare one, or
// each platform's own. On unix it opens each with dlopen, lazily and with its
// symbols global, and on Windows with LoadLibrary. If none loads, the error
// names every one tried and gives the error of each.
//
// On Windows a bare name goes through LoadLibrary's default search order: the
// application's directory first, then the system directories, then the
// current directory and PATH. That leaves it open to DLL preloading, so pass
// an absolute path to load a specific system DLL.
func Open(names ...string) (Library, error) { return open(names, true) }

// OpenLocal is Open with the library's symbols kept to itself: dlopen gets
// RTLD_LOCAL, so no library loaded later finds its own missing symbols in this
// one. That is what a library wants of which a process may have two versions,
// as a system's and a program's own. On Windows it is Open, since every library
// there keeps its symbols to itself.
func OpenLocal(names ...string) (Library, error) { return open(names, false) }

func open(names []string, global bool) (Library, error) {
	if len(names) == 0 {
		return 0, errors.New("ccall: Open needs a library name")
	}
	var why []string
	for _, name := range names {
		h, err := openLibrary(name, global)
		if err == nil {
			return Library(h), nil
		}
		why = append(why, err.Error())
	}
	return 0, errors.New("ccall: open " + strings.Join(names, ", ") + ": " + strings.Join(why, "; "))
}

// Lookup returns the address of the function, or other symbol, called name.
func (l Library) Lookup(name string) (uintptr, error) {
	if l == 0 {
		return 0, errors.New("ccall: lookup " + name + ": library not open")
	}
	p, err := lookupSymbol(uintptr(l), name)
	if err != nil {
		return 0, errors.New("ccall: lookup " + name + ": " + err.Error())
	}
	return p, nil
}

// Close releases this handle. Addresses looked up in it must not be called
// after that.
func (l Library) Close() error {
	if l == 0 {
		return errors.New("ccall: close: library not open")
	}
	if err := closeLibrary(uintptr(l)); err != nil {
		return errors.New("ccall: close: " + err.Error())
	}
	return nil
}
