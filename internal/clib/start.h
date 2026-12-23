DATA	noThread<>+0(SB)/8, $"ccall: c"
DATA	noThread<>+8(SB)/8, $"annot st"
DATA	noThread<>+16(SB)/8, $"art a th"
DATA	noThread<>+24(SB)/7, $"read: \n"
GLOBL	noThread<>(SB), RODATA, $31

GLOBL	setg<>(SB), NOPTR, $8

#define ENOMEM 12
#ifdef GOOS_darwin
#define SIG_SETMASK 3
#define DETACHED 2
#define EAGAIN 35
#else
#define SIG_SETMASK 2
#define DETACHED 1
#define EAGAIN 11
#endif
