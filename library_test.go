package ccall

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

// openLibc opens the C library the other tests call into.
func openLibc(t *testing.T) Library {
	t.Helper()
	if libc() == "" {
		t.Skip("no C library known for this platform")
	}
	lib, err := Open(libc())
	if err != nil {
		t.Fatalf("Open(%q): %v", libc(), err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return lib
}

// Open takes names in order of preference and returns the first that loads,
// so a missing one ahead of it costs nothing.
func TestOpenFirstThatLoads(t *testing.T) {
	if libc() == "" {
		t.Skip("no C library known for this platform")
	}
	lib, err := Open("no-such-library-ccall", libc())
	if err != nil {
		t.Fatalf("Open(no-such-library-ccall, %s): %v", libc(), err)
	}
	strlen, err := lib.Lookup("strlen")
	if err != nil {
		t.Fatalf("Lookup(strlen): %v", err)
	}
	b := []byte("the first that loads\x00")
	if got := (Func{Addr: strlen}).Call1(uintptr(unsafe.Pointer(&b[0]))); got != uintptr(len(b)-1) {
		t.Errorf("strlen through the library Open returned = %d, want %d", got, len(b)-1)
	}
	if err := lib.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}

// When nothing loads, the error names every library tried, in order, and then
// gives the error of each: the first may be there and lack something itself.
func TestOpenNamesEveryLibraryTried(t *testing.T) {
	lib, err := Open("nope-a", "nope-b")
	if err == nil {
		lib.Close()
		t.Fatal("Open(nope-a, nope-b) succeeded")
	}
	const prefix = "ccall: open nope-a, nope-b: "
	if msg := err.Error(); !strings.HasPrefix(msg, prefix) || strings.Count(msg, "; ") == 0 {
		t.Errorf("Open(nope-a, nope-b) error = %q, want %q and each library's error", msg, prefix)
	}
}

func TestOpenNoNames(t *testing.T) {
	_, err := Open()
	if err == nil || err.Error() != "ccall: Open needs a library name" {
		t.Errorf("Open() error = %v, want ccall: Open needs a library name", err)
	}
}

// A symbol the library lacks is an error naming the symbol, ahead of the
// loader's own message.
func TestLookupMissing(t *testing.T) {
	const name = "ccall_no_such_symbol"
	p, err := openLibc(t).Lookup(name)
	if err == nil {
		t.Fatalf("Lookup(%s) = %#x, want an error", name, p)
	}
	const prefix = "ccall: lookup " + name + ": "
	if msg := err.Error(); !strings.HasPrefix(msg, prefix) || len(msg) == len(prefix) {
		t.Errorf("Lookup(%s) error = %q, want %q and the loader's error", name, msg, prefix)
	}
}

// The zero Library is not open: Lookup and Close say so rather than hand the
// loader a null handle, which glibc's dlsym reads as "search everything" and
// its dlclose dereferences.
func TestLookupZeroLibrary(t *testing.T) {
	var lib Library
	p, err := lib.Lookup("strlen")
	if err == nil || err.Error() != "ccall: lookup strlen: library not open" {
		t.Errorf("Lookup(strlen) on a zero Library = %#x, %v; want ccall: lookup strlen: library not open", p, err)
	}
	if err := lib.Close(); err == nil || err.Error() != "ccall: close: library not open" {
		t.Errorf("Close on a zero Library = %v, want ccall: close: library not open", err)
	}
}

// A program that imports this package and nothing else must be able to call C
// with cgo off. So this builds and runs testdata/alone, which imports only this
// package and the standard library, with CGO_ENABLED=0: it opens the C library,
// looks up strlen, calls it through a Func and prints the length.
func TestImportAloneCalls(t *testing.T) {
	if libc() == "" {
		t.Skip("no C library known for this platform")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("no go command to build testdata/alone with: %v", err)
	}
	// go run reads the program, not this test, so the stat is what puts it in
	// the test cache's key: an edit to it reruns the test.
	if _, err := os.Stat("testdata/alone/main.go"); err != nil {
		t.Fatal(err)
	}
	const text = "github.com/oozl-ui/ccall, imported alone"
	cmd := exec.Command(goTool, "run", "./testdata/alone", libc(), text)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("CGO_ENABLED=0 go run ./testdata/alone: %v\n%s", err, stderr.String())
	}
	if got, want := strings.TrimSpace(string(out)), strconv.Itoa(len(text)); got != want {
		t.Errorf("testdata/alone printed %q, want %s, the length of %q\n%s", got, want, text, stderr.String())
	}
}

// A program with both this package and purego links and works: with cgo as it
// is, without cgo under the tag ccall_purego, and without the tag the linker
// says which two packages clash. testdata/beside is a module of its own, so
// purego is no dependency of this one.
func TestBesidePurego(t *testing.T) {
	if libc() == "" || testing.Short() {
		t.Skip("needs a C library and purego's module")
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip(err)
	}
	get := exec.Command(goTool, "mod", "download", "github.com/ebitengine/purego")
	get.Dir = "testdata/beside"
	if out, err := get.CombinedOutput(); err != nil {
		t.Skipf("purego is not to be had: %v\n%s", err, out)
	}
	run := func(cgo string, flags ...string) (string, error) {
		args := append(append([]string{"run"}, flags...), ".", libc())
		cmd := exec.Command(goTool, args...)
		cmd.Dir = "testdata/beside"
		cmd.Env = append(os.Environ(), "CGO_ENABLED="+cgo)
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	const want = "6 6 42 42"
	if out, err := run("0", "-tags=ccall_purego"); out != want {
		t.Errorf("without cgo, with the tag: %v\n%s", err, out)
	}
	if runtime.GOOS == "windows" {
		return
	}
	if out, err := run("0"); err == nil || !strings.Contains(out, "duplicated definition") {
		t.Errorf("without cgo or the tag it is %v, want a link error\n%s", err, out)
	}
	if hasCgo {
		if out, err := run("1"); out != want {
			t.Errorf("with cgo: %v\n%s", err, out)
		}
	}
}
