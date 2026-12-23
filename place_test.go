//go:build !(windows && amd64)

package ccall

import (
	"testing"
	"unsafe"
)

// place on its own, against the layouts the ABIs document, so the compaction
// is checked on every platform and the packing wherever it applies.
func TestPlace(t *testing.T) {
	var f Frame
	// f(int, float, int, double, int)
	f.Kinds = Float32<<4 | Float64<<12
	f.a1, f.a2, f.a3, f.a4, f.a5 = 1, F32(2), 3, F64(4), 5
	f.place(5)
	if f.a1 != 1 || f.a2 != 3 || f.a3 != 5 || f.floats[0] != F32(2) || f.floats[1] != F64(4) {
		t.Errorf("mixed: ints %d %d %d, floats %#x %#x", f.a1, f.a2, f.a3, f.floats[0], f.floats[1])
	}

	// Eight integers fill the registers on arm64 and overflow them on amd64;
	// then a uint32, a uint32, a pointer, a uint16, a byte and a uint64.
	f = Frame{Kinds: Int32<<32 | Int32<<36 | Int16<<44 | Int8<<48}
	in := [...]uintptr{1, 2, 3, 4, 5, 6, 7, 8, 0x11111111, 0x22222222, 0x3333333333333333, 0x4444, 0x55, 0x6666666666666666}
	copy((*[15]uintptr)(unsafe.Pointer(&f.a1))[:], in[:])
	f.place(len(in))
	var want []stackArg
	switch {
	case packedStack:
		// Apple: each at its own size and alignment.
		want = []stackArg{{0, 4, 0x11111111}, {4, 4, 0x22222222}, {8, 8, 0x3333333333333333}, {16, 2, 0x4444}, {18, 1, 0x55}, {24, 8, 0x6666666666666666}}
	case intRegs == 6:
		// System V: one 8-byte slot each, from the seventh.
		want = []stackArg{{0, 8, 7}, {8, 8, 8}, {16, 4, 0x11111111}, {24, 4, 0x22222222}, {32, 8, 0x3333333333333333}, {40, 2, 0x4444}, {48, 1, 0x55}, {56, 8, 0x6666666666666666}}
	default:
		want = []stackArg{{0, 4, 0x11111111}, {8, 4, 0x22222222}, {16, 8, 0x3333333333333333}, {24, 2, 0x4444}, {32, 1, 0x55}, {40, 8, 0x6666666666666666}}
	}
	checkStack(t, "integers", &f, want)
	for i := range intRegs {
		if got := (*[15]uintptr)(unsafe.Pointer(&f.a1))[i]; got != in[i] {
			t.Errorf("register argument %d moved: %d", i+1, got)
		}
	}

	// glDrawVkImageNV's shape: a uint64, a uint32, then nine floats, so the
	// ninth float is the first stack argument.
	f = Frame{}
	args := []uintptr{0xabcdef, 7}
	for i := range 9 {
		f.Kinds |= Float32 << (4 * (i + 2))
		args = append(args, F32(float32(i)+0.5))
	}
	copy((*[15]uintptr)(unsafe.Pointer(&f.a1))[:], args)
	f.place(len(args))
	if f.a1 != 0xabcdef || f.a2 != 7 {
		t.Errorf("stack float: ints %#x %d", f.a1, f.a2)
	}
	for i := range 8 {
		if f.floats[i] != F32(float32(i)+0.5) {
			t.Errorf("stack float: f%d = %#x, want %#x", i+1, f.floats[i], F32(float32(i)+0.5))
		}
	}
	checkStack(t, "floats", &f, []stackArg{{0, 4, uint64(F32(8.5))}})
}

type stackArg struct {
	off, size int
	want      uint64
}

// checkStack reads the stack arguments the trampoline will copy to the C stack:
// a(intRegs+1) to a15, the slots after the last integer register.
func checkStack(t *testing.T, what string, f *Frame, want []stackArg) {
	t.Helper()
	stack := unsafe.Slice((*byte)(unsafe.Pointer(&(*[15]uintptr)(unsafe.Pointer(&f.a1))[intRegs])), (15-intRegs)*8)
	for _, w := range want {
		var v uint64
		for i := w.size - 1; i >= 0; i-- {
			v = v<<8 | uint64(stack[w.off+i])
		}
		if v != w.want {
			t.Errorf("%s: stack argument at +%d: %#x, want %#x", what, w.off, v, w.want)
		}
	}
}
