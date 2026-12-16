//go:build linux && arm64

package nodejs_syscall

import "syscall"

const SYS_RSEQ = 293

var ALLOW_SYSCALLS = []int{
	// file
	syscall.SYS_CLOSE, syscall.SYS_WRITE, syscall.SYS_READ,
	syscall.SYS_FSTAT, syscall.SYS_FCNTL,
	syscall.SYS_READLINKAT, syscall.SYS_OPENAT,

	// process
	syscall.SYS_GETPID, syscall.SYS_TGKILL, syscall.SYS_FUTEX, syscall.SYS_IOCTL,
	syscall.SYS_EXIT, syscall.SYS_EXIT_GROUP,
	syscall.SYS_SET_ROBUST_LIST, syscall.SYS_NANOSLEEP, syscall.SYS_SCHED_GETAFFINITY,
	syscall.SYS_SCHED_YIELD,

	// memory
	syscall.SYS_RT_SIGPROCMASK, syscall.SYS_SIGALTSTACK, syscall.SYS_RT_SIGACTION,
	syscall.SYS_MMAP, syscall.SYS_MUNMAP, syscall.SYS_MADVISE, syscall.SYS_MPROTECT,
	syscall.SYS_RT_SIGRETURN, syscall.SYS_BRK,

	//user/group
	syscall.SYS_SETGROUPS, syscall.SYS_SETGID, syscall.SYS_SETUID, syscall.SYS_GETTID,
	syscall.SYS_GETUID, syscall.SYS_GETGID,

	// epoll
	syscall.SYS_EPOLL_CTL, syscall.SYS_EPOLL_PWAIT,
	syscall.SYS_EVENTFD2,

	// glibc 2.35+ aborts a new thread whose rseq registration fails ("rseq registration failed").
	// It is allowed on amd64 and for Python on arm64 for the same reason.
	SYS_RSEQ,

	// Needed with the network off too. They used to be in ALLOW_NETWORK_SYSCALLS, so code run
	// without the network was killed when it reached one of them.
	syscall.SYS_UNAME, syscall.SYS_FSTATAT, syscall.SYS_FSTATFS, syscall.SYS_LSEEK, syscall.SYS_PPOLL,
}

var ALLOW_ERROR_SYSCALLS = []int{
	syscall.SYS_CLONE,
}

var ALLOW_NETWORK_SYSCALLS = []int{
	syscall.SYS_SOCKET, syscall.SYS_CONNECT, syscall.SYS_BIND, syscall.SYS_LISTEN, syscall.SYS_ACCEPT,
	syscall.SYS_SENDTO, syscall.SYS_RECVFROM,
	syscall.SYS_GETSOCKNAME, syscall.SYS_SETSOCKOPT, syscall.SYS_GETSOCKOPT,
	syscall.SYS_SENDMMSG, syscall.SYS_RECVMSG,
	syscall.SYS_GETPEERNAME,
}
