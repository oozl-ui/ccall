package clib

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// leftOut are the hooks of runtime/cgo that hooks.s does not fill in, and why
// the runtime does without.
var leftOut = map[string]string{
	"_cgo_bindm":                    "called only once a pthread key is made, and none is",
	"_cgo_callers":                  "for tracebacks through C by runtime.SetCgoTraceback, which does nothing without them",
	"_cgo_call_symbolizer_function": "the same",
	"_cgo_call_traceback_function":  "the same",
	"_cgo_set_traceback_functions":  "the same",
	"_cgo_mmap":                     "for C's memory sanitizers",
	"_cgo_munmap":                   "for C's memory sanitizers",
	"_cgo_sigaction":                "for C's thread sanitizer",
	"_cgo_yield":                    "for C's thread sanitizer",
	"_cgo_panic":                    "for SWIG",
	"_cgo_stub_export":              "for a shared library on Windows and AIX",
	"_cgo_sys_thread_create":        "starts the runtime of a Go library in a C program, and this is for programs",
	"_crosscall2_ptr":               "for the pthread key's destructor, and no key is made",
	"runtime._cgo_panic_internal":   "the runtime's own, called by _cgo_panic",
}

// followed are the files of runtime/cgo whose work start_*.s does, by the start
// of their SHA-256 in the Go release last read, 1.27.
var followed = map[string]string{
	"asm_amd64.s":        "4592d4cfe237e015",
	"asm_arm64.s":        "bcc717d1b6e73e51",
	"gcc_amd64.S":        "47427e195996d987",
	"gcc_arm64.S":        "d57a3bdbc4b2dca7",
	"gcc_clearenv.c":     "da44bed2687f9100",
	"gcc_libinit_unix.c": "463c60b9c923ba99",
	"gcc_setenv.c":       "120a9a088f87be81",
	"gcc_unix.c":         "d0857eeb3d417337",
	"linux_syscall.c":    "fb53e53bc37d5ba8",
	"pthread_unix.c":     "2cb8a2e3477953df",
}

// What Go's runtime/cgo fills in for the runtime on unix is what hooks.s does,
// or is known to be left out: a hook that is new in a Go release fails here,
// and wants reading before this package claims to work with that release.
func TestRuntimeAsks(t *testing.T) {
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skipf("no go command to ask for its sources: %v", err)
	}
	dir := filepath.Join(strings.TrimSpace(string(root)), "src", "runtime", "cgo")
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	if len(files) == 0 {
		t.Skip("no Go sources to read")
	}
	for name, sum := range followed {
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("runtime/cgo has no %s any more: read what does its work now, and follow that", name)
			continue
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(src))[:16]; got != sum {
			t.Errorf("runtime/cgo's %s has changed: read what start_*.s has to do differently, then put %s here", name, got)
		}
	}
	hooks, err := os.ReadFile("hooks.s")
	if err != nil {
		t.Fatal(err)
	}
	filled := string(hooks)
	push := regexp.MustCompile(`(?m)^//go:linkname \S+ (_cgo_\w+|_crosscall2_ptr|(?:runtime|syscall)\.\w+)$`)
	var asked []string
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range push.FindAllStringSubmatch(string(src), -1) {
			asked = append(asked, m[1])
		}
	}
	if len(asked) < 20 {
		t.Fatalf("read only %d hooks out of %d files of runtime/cgo: %v", len(asked), len(files), asked)
	}
	slices.Sort(asked)
	for _, name := range slices.Compact(asked) {
		inAsm := strings.Replace(name, ".", "·", 1)
		has := regexp.MustCompile(`(?m)^(HOOK\(|GLOBL\s+)` + regexp.QuoteMeta(inAsm) + `[,(]`).MatchString(filled)
		_, known := leftOut[name]
		switch {
		case strings.HasPrefix(name, "_cgo_libc_"): // the C half of a syscall hook, which is asked for under syscall's name
		case !has && !known:
			t.Errorf("runtime/cgo fills in %s, and hooks.s neither does nor says why not", name)
		case has && known:
			t.Errorf("%s is filled in and listed as left out", name)
		}
	}
}
