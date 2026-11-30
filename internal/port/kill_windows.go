//go:build windows

package port

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Kill stops a process with taskkill. Windows has no gentle signal for a
// console program, so both modes end the process.
func Kill(pid int, force bool) error {
	out, err := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F").CombinedOutput()
	if err != nil {
		return fmt.Errorf("taskkill: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
