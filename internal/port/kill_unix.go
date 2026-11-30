//go:build !windows

package port

import "syscall"

// Kill asks the process to stop (SIGTERM), or ends it at once with force (SIGKILL).
func Kill(pid int, force bool) error {
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	return syscall.Kill(pid, sig)
}
