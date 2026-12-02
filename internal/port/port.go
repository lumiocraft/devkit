// Package port finds which process is listening on a TCP port, and can stop it.
package port

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Owner is a process listening on a port.
type Owner struct {
	PID   int
	Name  string
	Addr  string
	Proto string
}

// ParseNetstat reads `netstat -ano` output (Windows) and returns listeners on
// the port. Names are filled in later.
func ParseNetstat(out string, port int) []Owner {
	var res []Owner
	seen := map[int]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 5 || !strings.EqualFold(f[0], "TCP") || !strings.EqualFold(f[3], "LISTENING") {
			continue
		}
		i := strings.LastIndex(f[1], ":")
		if i < 0 {
			continue
		}
		p, err := strconv.Atoi(f[1][i+1:])
		if err != nil || p != port {
			continue
		}
		pid, err := strconv.Atoi(f[4])
		if err != nil || seen[pid] {
			continue
		}
		seen[pid] = true
		res = append(res, Owner{PID: pid, Addr: f[1], Proto: "tcp"})
	}
	return res
}

// ParseLsof reads `lsof -nP -iTCP:<port> -sTCP:LISTEN` output (macOS, Linux).
func ParseLsof(out string) []Owner {
	var res []Owner
	seen := map[int]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 9 || f[0] == "COMMAND" {
			continue
		}
		pid, err := strconv.Atoi(f[1])
		if err != nil || seen[pid] {
			continue
		}
		seen[pid] = true
		res = append(res, Owner{PID: pid, Name: f[0], Addr: f[8], Proto: "tcp"})
	}
	return res
}

// ParseProcNet reads /proc/net/tcp or tcp6 and returns the socket inodes that
// are listening on the port (state 0A).
func ParseProcNet(text string, port int) []string {
	var inodes []string
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 || f[0] == "sl" || f[3] != "0A" {
			continue
		}
		i := strings.LastIndex(f[1], ":")
		if i < 0 {
			continue
		}
		p, err := strconv.ParseInt(f[1][i+1:], 16, 32)
		if err != nil || int(p) != port {
			continue
		}
		inodes = append(inodes, f[9])
	}
	return inodes
}

// Find returns the processes listening on a TCP port.
func Find(port int) ([]Owner, error) {
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("netstat", "-ano", "-p", "TCP").Output()
		if err != nil {
			return nil, fmt.Errorf("netstat: %w", err)
		}
		// IPv6 listeners only show up with -p TCPv6; a failure here is not fatal.
		out6, _ := exec.Command("netstat", "-ano", "-p", "TCPv6").Output()
		owners := ParseNetstat(string(out)+"\n"+string(out6), port)
		for i := range owners {
			owners[i].Name = windowsName(owners[i].PID)
		}
		return owners, nil
	case "linux":
		return findLinux(port)
	default:
		out, err := exec.Command("lsof", "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN").Output()
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) == 0 {
				return nil, nil // lsof exits 1 when nothing matches
			}
			return nil, fmt.Errorf("lsof: %w", err)
		}
		return ParseLsof(string(out)), nil
	}
}

func windowsName(pid int) string {
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").Output()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(out))
	if strings.HasPrefix(line, "\"") {
		if parts := strings.Split(line, "\",\""); len(parts) > 0 {
			return strings.Trim(parts[0], "\"")
		}
	}
	return ""
}

func findLinux(port int) ([]Owner, error) {
	want := map[string]bool{}
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, in := range ParseProcNet(string(b), port) {
			want[in] = true
		}
	}
	if len(want) == 0 {
		return nil, nil
	}
	var res []Owner
	seen := map[int]bool{}
	procs, _ := filepath.Glob("/proc/[0-9]*")
	for _, p := range procs {
		pid, _ := strconv.Atoi(filepath.Base(p))
		fds, err := os.ReadDir(p + "/fd")
		if err != nil {
			continue
		}
		for _, fd := range fds {
			l, err := os.Readlink(p + "/fd/" + fd.Name())
			if err != nil || !strings.HasPrefix(l, "socket:[") {
				continue
			}
			if want[strings.TrimSuffix(strings.TrimPrefix(l, "socket:["), "]")] && !seen[pid] {
				seen[pid] = true
				name, _ := os.ReadFile(p + "/comm")
				res = append(res, Owner{PID: pid, Name: strings.TrimSpace(string(name)), Addr: ":" + strconv.Itoa(port), Proto: "tcp"})
			}
		}
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("port %d is in use, but its owner is hidden (try again with sudo)", port)
	}
	return res, nil
}
