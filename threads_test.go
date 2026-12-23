package ccall

import (
	"runtime"
	"sync"
	"testing"
)

// errno is thread-local, so the C function that returns its address returns a
// different one on each thread. Sixteen goroutines, each locked to its own
// thread, call it a hundred times apiece through a Frame: each must see one
// address, and no two the same, so each call ran on its goroutine's own thread.
// On unix without cgo, those threads are started by internal/clib.
func TestCallsFromManyThreads(t *testing.T) {
	fn := errnoLocation(t)
	const threads, calls = 16, 100
	var (
		addr, moved     [threads]uintptr // the first call's address; a later one that differed
		finished, exits sync.WaitGroup
	)
	finished.Add(threads)
	exits.Add(threads)
	for g := range threads {
		go func() {
			defer exits.Done()
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			addr[g] = new(Frame).Call0(fn)
			for range calls - 1 {
				if p := new(Frame).Call0(fn); p != addr[g] {
					moved[g] = p
				}
			}
			// Held until all sixteen have made their calls, so all sixteen
			// threads are locked at once and none is handed to another goroutine.
			finished.Done()
			finished.Wait()
		}()
	}
	exits.Wait()

	first := make(map[uintptr]int, threads)
	for g := range threads {
		switch {
		case addr[g] == 0:
			t.Errorf("goroutine %d: errno address 0", g)
		case moved[g] != 0:
			t.Errorf("goroutine %d: errno address %#x, then %#x, on one locked thread", g, addr[g], moved[g])
		}
		if h, ok := first[addr[g]]; ok {
			t.Errorf("goroutines %d and %d, locked to threads at the same time, share errno address %#x", h, g, addr[g])
		}
		first[addr[g]] = g
	}
}
