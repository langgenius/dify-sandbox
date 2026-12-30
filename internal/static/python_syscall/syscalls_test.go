//go:build linux

package python_syscall

import (
	"syscall"
	"testing"
)

func syscallAllowed(syscalls []int, target int) bool {
	for _, syscallNumber := range syscalls {
		if syscallNumber == target {
			return true
		}
	}
	return false
}

func TestPythonEpollWaitIsAllowedWithoutNetwork(t *testing.T) {
	if !syscallAllowed(ALLOW_SYSCALLS, syscall.SYS_EPOLL_PWAIT) {
		t.Fatalf("SYS_EPOLL_PWAIT must be in ALLOW_SYSCALLS")
	}
	if syscallAllowed(ALLOW_NETWORK_SYSCALLS, syscall.SYS_EPOLL_PWAIT) {
		t.Fatalf("SYS_EPOLL_PWAIT must not depend on network being enabled")
	}
}
