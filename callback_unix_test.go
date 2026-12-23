//go:build darwin || linux

package ccall

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Threads C starts call back into Go: each gets a goroutine for the call and
// the right C stack, though Go never saw it before.
func TestCallbackFromCThreads(t *testing.T) {
	create, join := sym(t, "pthread_create"), sym(t, "pthread_join")
	strlen := sym(t, "strlen")
	var ran atomic.Int64
	text := []byte("on a thread of C's own\x00")
	start := NewCallback(func(arg uintptr) uintptr {
		if growStack(5_000) == 1 {
			t.Error("the stack grew into nonsense")
		}
		if arg%8 == 0 {
			runtime.GC()
		}
		for range 50 {
			if n := (Func{Addr: strlen}).Call1(uintptr(unsafe.Pointer(&text[0]))); n != uintptr(len(text)-1) {
				t.Errorf("strlen on C's thread is %d", n)
			}
		}
		ran.Add(1)
		return arg * 2
	})
	for range 4 {
		threads := make([]uintptr, 24)
		for i := range threads {
			if e := (Func{Addr: create}).Call4(uintptr(unsafe.Pointer(&threads[i])), 0, start, uintptr(i)); int32(e) != 0 {
				t.Fatalf("pthread_create: %v", syscall.Errno(e))
			}
		}
		for i, th := range threads {
			ret := new(uintptr)
			if e := (Func{Addr: join}).Call2(th, uintptr(unsafe.Pointer(ret))); int32(e) != 0 || *ret != uintptr(i)*2 {
				t.Errorf("thread %d returned %d, %v", i, *ret, syscall.Errno(e))
			}
		}
	}
	if ran.Load() != 4*24 {
		t.Errorf("%d threads ran, want %d", ran.Load(), 4*24)
	}
}

// C sees the environment os.Setenv makes, as with cgo.
func TestSetenvReachesC(t *testing.T) {
	getenv := sym(t, "getenv")
	name := []byte("CCALL_TEST_ENV\x00")
	get := func() string {
		p := Func{Addr: getenv}.Call1(uintptr(unsafe.Pointer(&name[0])))
		if p == 0 {
			return "unset"
		}
		b := *(**[5]byte)(unsafe.Pointer(&p))
		return string(b[:])
	}
	os.Setenv("CCALL_TEST_ENV", "hello")
	if got := get(); got != "hello" {
		t.Errorf("C reads %q after os.Setenv, want hello", got)
	}
	os.Unsetenv("CCALL_TEST_ENV")
	if got := get(); got != "unset" {
		t.Errorf("C reads %q after os.Unsetenv", got)
	}
}

// As many callbacks as are promised can be made, each is its own, and the next
// one panics. In a program of its own, since they are never given back.
func TestCallbackLimit(t *testing.T) {
	if os.Getenv("CCALL_TEST_LIMIT") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCallbackLimit$")
		cmd.Env = append(os.Environ(), "CCALL_TEST_LIMIT=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	made := make([]uintptr, maxCallbacks)
	for i := range made {
		made[i] = NewCallback(func(a uintptr) uintptr { return a + uintptr(i) })
	}
	for i, cb := range made {
		if got := (Func{Addr: cb}).Call1(1 << 20); got != 1<<20+uintptr(i) {
			t.Fatalf("callback %d adds %d", i, got-1<<20)
		}
	}
	defer func() {
		if r := fmt.Sprint(recover()); !strings.Contains(r, "at most") {
			t.Errorf("one too many panics with %q", r)
		}
	}()
	NewCallback(func() uintptr { return 0 })
}

// Errno is the call's own, whatever the runtime does on the thread around it:
// on darwin its scheduler and timers call the C library, and set errno too.
func TestErrno(t *testing.T) {
	closeFn, getpid := sym(t, "close"), sym(t, "getpid")
	stop := make(chan bool)
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Microsecond):
				runtime.GC()
			}
		}
	}()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 20_000 {
				f := &Frame{Kinds: KeepErrno | Int32}
				if r := f.Call1(closeFn, ^uintptr(0)); int32(r) != -1 || f.Errno() != syscall.EBADF {
					t.Errorf("close(-1) = %d with errno %v, want -1 and %v", int32(r), f.Errno(), syscall.EBADF)
					return
				}
				f = &Frame{Kinds: KeepErrno}
				if r := f.Call0(getpid); int(r) != os.Getpid() || f.Errno() != 0 {
					t.Errorf("getpid() = %d with errno %v", r, f.Errno())
					return
				}
			}
		})
	}
	wg.Wait()
	if n := testing.AllocsPerRun(1000, func() { (&Frame{Kinds: KeepErrno}).Call0(getpid) }); n != 0 {
		t.Errorf("a call that keeps errno allocates %v, want 0", n)
	}
}
