// Package cprobe is C built by the platform's own compiler, for ccall's tests
// to call through a Frame: what a probe reads is where that compiler says each
// argument goes, so a test checks ccall against the compiler rather than
// against this module's reading of the ABI.
//
// The probes need cgo. Built without it the package is empty, and the tests
// that use it are behind the cgo build tag.
package cprobe
