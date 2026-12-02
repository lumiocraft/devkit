// Command devkit is a handful of small developer utilities that work
// offline: who is using a port, decode a JWT, convert timestamps, diff .env
// files without printing secrets, and make UUIDs.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lumiocraft/devkit/internal/envdiff"
	"github.com/lumiocraft/devkit/internal/epoch"
	"github.com/lumiocraft/devkit/internal/jwt"
	"github.com/lumiocraft/devkit/internal/port"
	"github.com/lumiocraft/devkit/internal/uid"
)

var version = "dev"

const usage = `devkit %s: small offline developer utilities

  devkit port <number> [--kill] [--force]   who is listening on a TCP port, and stop it
  devkit jwt [token]                        decode a JWT (reads stdin when no token). Never verifies.
  devkit epoch [value]                      timestamp <-> date. No value means now.
  devkit envdiff <a.env> <b.env> [--show]   compare two .env files by key; values stay hidden
  devkit uuid [-n 5] [--v7]                 random (v4) or time-ordered (v7) UUIDs
  devkit version

Nothing here uses the network.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errw io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintf(out, usage, version)
		return 0
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "version", "--version":
		fmt.Fprintln(out, "devkit", version)
		return 0
	case "port":
		return cmdPort(rest, out, errw)
	case "jwt":
		return cmdJWT(rest, in, out, errw)
	case "epoch":
		return cmdEpoch(rest, out, errw)
	case "envdiff":
		return cmdEnvdiff(rest, out, errw)
	case "uuid":
		return cmdUUID(rest, out, errw)
	}
	fmt.Fprintf(errw, "unknown command %q\n\n", cmd)
	fmt.Fprintf(errw, usage, version)
	return 2
}

// splitArgs lets flags come before or after positional arguments.
func splitArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	return pos, nil
}

func cmdPort(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("port", flag.ContinueOnError)
	fs.SetOutput(errw)
	kill := fs.Bool("kill", false, "stop the process using the port")
	force := fs.Bool("force", false, "with --kill: end it at once (SIGKILL on macOS and Linux)")
	pos, err := splitArgs(fs, args)
	if err != nil || len(pos) != 1 {
		fmt.Fprintln(errw, "usage: devkit port <number> [--kill] [--force]")
		return 2
	}
	n, err := strconv.Atoi(pos[0])
	if err != nil || n < 1 || n > 65535 {
		fmt.Fprintf(errw, "%q is not a port number (1-65535)\n", pos[0])
		return 2
	}
	owners, err := port.Find(n)
	if err != nil {
		fmt.Fprintln(errw, "error:", err)
		return 1
	}
	if len(owners) == 0 {
		fmt.Fprintf(out, "port %d is free\n", n)
		return 0
	}
	for _, o := range owners {
		name := o.Name
		if name == "" {
			name = "(unknown)"
		}
		fmt.Fprintf(out, "port %d: %s (pid %d) on %s\n", n, name, o.PID, o.Addr)
	}
	if !*kill {
		fmt.Fprintln(out, "add --kill to stop it")
		return 0
	}
	code := 0
	for _, o := range owners {
		if o.PID <= 1 || o.PID == os.Getpid() {
			fmt.Fprintf(errw, "refusing to stop pid %d\n", o.PID)
			code = 1
			continue
		}
		if err := port.Kill(o.PID, *force); err != nil {
			fmt.Fprintf(errw, "could not stop pid %d: %v\n", o.PID, err)
			code = 1
			continue
		}
		fmt.Fprintf(out, "stopped pid %d\n", o.PID)
	}
	return code
}

func cmdJWT(args []string, in io.Reader, out, errw io.Writer) int {
	var s string
	if len(args) > 0 {
		s = strings.Join(args, "")
	} else {
		if isTerminal(in) {
			fmt.Fprintln(errw, "usage: devkit jwt <token>   (or pipe one in: pbpaste | devkit jwt)")
			return 2
		}
		b, _ := io.ReadAll(io.LimitReader(in, 1<<20))
		s = string(b)
	}
	tok, err := jwt.Decode(s)
	if err != nil {
		fmt.Fprintln(errw, "error:", err)
		return 1
	}
	fmt.Fprintln(out, "HEADER")
	fmt.Fprintln(out, jwt.Pretty(tok.Header))
	fmt.Fprintln(out, "PAYLOAD")
	fmt.Fprintln(out, jwt.Pretty(tok.Payload))
	for _, l := range tok.Times(time.Now()) {
		fmt.Fprintln(out, l)
	}
	if tok.HasSig {
		fmt.Fprintln(out, "signature present, NOT verified (this tool never checks signatures)")
	} else {
		fmt.Fprintln(out, "no signature (unsecured token)")
	}
	return 0
}

// isTerminal reports whether r is an interactive terminal, where waiting for
// piped input would just look like a hang.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func cmdEpoch(args []string, out, errw io.Writer) int {
	t := time.Now()
	if len(args) > 0 {
		var err error
		t, err = epoch.Parse(strings.Join(args, " "))
		if err != nil {
			fmt.Fprintln(errw, "error:", err)
			return 1
		}
	}
	for _, l := range epoch.Describe(t, time.Local) {
		fmt.Fprintln(out, l)
	}
	return 0
}

func cmdEnvdiff(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(errw)
	show := fs.Bool("show", false, "also print the values of keys that differ")
	pos, err := splitArgs(fs, args)
	if err != nil || len(pos) != 2 {
		fmt.Fprintln(errw, "usage: devkit envdiff <a.env> <b.env> [--show]")
		return 2
	}
	var maps [2]map[string]string
	for i := 0; i < 2; i++ {
		b, err := os.ReadFile(pos[i])
		if err != nil {
			fmt.Fprintln(errw, "error:", err)
			return 1
		}
		maps[i] = envdiff.Parse(string(b))
	}
	r := envdiff.Compare(maps[0], maps[1])
	list := func(title string, keys []string, f func(string) string) {
		if len(keys) == 0 {
			return
		}
		fmt.Fprintf(out, "%s (%d)\n", title, len(keys))
		for _, k := range keys {
			fmt.Fprintf(out, "  %s%s\n", k, f(k))
		}
	}
	none := func(string) string { return "" }
	list("only in "+pos[0], r.OnlyA, none)
	list("only in "+pos[1], r.OnlyB, none)
	list("different value", r.Different, func(k string) string {
		if *show {
			return fmt.Sprintf("   %q vs %q", maps[0][k], maps[1][k])
		}
		return ""
	})
	list("empty in "+pos[0], r.EmptyA, none)
	list("empty in "+pos[1], r.EmptyB, none)
	fmt.Fprintf(out, "same: %d keys\n", len(r.Same))
	if len(r.OnlyA)+len(r.OnlyB)+len(r.Different) > 0 {
		return 1
	}
	return 0
}

func cmdUUID(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("uuid", flag.ContinueOnError)
	fs.SetOutput(errw)
	n := fs.Int("n", 1, "how many")
	v7 := fs.Bool("v7", false, "time-ordered v7 instead of random v4")
	if _, err := splitArgs(fs, args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *n < 1 || *n > 1000 {
		fmt.Fprintln(errw, "-n must be between 1 and 1000")
		return 2
	}
	for i := 0; i < *n; i++ {
		if *v7 {
			fmt.Fprintln(out, uid.V7(time.Now()))
		} else {
			fmt.Fprintln(out, uid.V4())
		}
	}
	return 0
}
