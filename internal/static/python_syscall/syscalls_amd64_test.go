//go:build linux && amd64

package python_syscall

import (
	"syscall"
	"testing"
)

func TestPythonPollIsAllowedWithoutNetwork(t *testing.T) {
	if !syscallAllowed(ALLOW_SYSCALLS, syscall.SYS_POLL) {
		t.Fatalf("SYS_POLL must be in ALLOW_SYSCALLS")
	}
	if syscallAllowed(ALLOW_NETWORK_SYSCALLS, syscall.SYS_POLL) {
		t.Fatalf("SYS_POLL must not depend on network being enabled")
	}
}
