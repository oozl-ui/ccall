//go:build !windows

package ccall

// callbackEntry is the length of an entry of callbackTable: two instructions.
const callbackEntry = 8
