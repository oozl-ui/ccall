package ccall

import (
	"testing"
	"unsafe"
)

//go:noinline
func memsetAtDepth(fn uintptr, depth int) uint64 {
	if depth > 0 {
		return memsetAtDepth(fn, depth-1)
	}
	var out uint64
	new(Frame).Call3(fn, uintptr(unsafe.Pointer(&out)), 0xab, 8)
	return out
}

// The bindings' out-parameter shape: a stack cell whose address is already a
// uintptr when CallN starts. Sweeping the depth puts CallN's frame across a
// stack-growth boundary; C must still write the cell the caller reads.
func TestOutCellSurvivesStackGrowth(t *testing.T) {
	fn := sym(t, "memset")
	done := make(chan uint64)
	for d := range 2000 {
		go func() { done <- memsetAtDepth(fn, d) }()
		if got := <-done; got != 0xabababababababab {
			t.Fatalf("depth %d: out cell = %#x after the call, want 0xabab...", d, got)
		}
	}
}
