package ccall

import (
	"syscall"
	"testing"
)

// The calls that change who a process is go through the C library in a program
// that calls C, where the runtime's own way panics. Each here changes nothing.
func TestSetidThroughC(t *testing.T) {
	uid, gid := syscall.Getuid(), syscall.Getgid()
	for name, err := range map[string]error{
		"setuid": syscall.Setuid(uid), "setgid": syscall.Setgid(gid),
		"seteuid": syscall.Seteuid(uid), "setegid": syscall.Setegid(gid),
		"setreuid": syscall.Setreuid(uid, uid), "setregid": syscall.Setregid(gid, gid),
		"setresuid": syscall.Setresuid(uid, uid, uid), "setresgid": syscall.Setresgid(gid, gid, gid),
	} {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if groups, err := syscall.Getgroups(); err != nil {
		t.Error(err)
	} else if err := syscall.Setgroups(groups); err != nil && uid == 0 {
		t.Errorf("setgroups: %v", err)
	}
	if err := syscall.Setresuid(uid, uid, -2); uid != 0 && err != syscall.EPERM {
		t.Errorf("setresuid to another user gives %v, want EPERM", err)
	}
}
