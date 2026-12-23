//go:build (darwin || (!cgo && linux && !android)) && (amd64 || arm64)

#include "textflag.h"

// The loader's functions, by stubs here: data cannot hold the address of a
// function in another library.
#define ADDR(name, stub) \
	DATA	name+0(SB)/8, $stub(SB) \
	GLOBL	name(SB), NOPTR, $8

ADDR(·Dlopen, dlopen<>)
ADDR(·Dlsym, dlsym<>)
ADDR(·Dlclose, dlclose<>)
ADDR(·Dlerror, dlerror<>)
ADDR(·ErrnoAddr, errno<>)

TEXT dlopen<>(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_dlopen(SB)

TEXT dlsym<>(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_dlsym(SB)

TEXT dlclose<>(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_dlclose(SB)

TEXT dlerror<>(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_dlerror(SB)

TEXT errno<>(SB), NOSPLIT|NOFRAME, $0
	JMP	ccall_errno(SB)
