package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	code := run(args, strings.NewReader(stdin), &o, &e)
	return code, o.String(), e.String()
}

func TestHelpAndUnknown(t *testing.T) {
	if c, o, _ := runCLI(t, ""); c != 0 || !strings.Contains(o, "devkit port") {
		t.Fatal("help")
	}
	if c, _, _ := runCLI(t, "", "nope"); c != 2 {
		t.Fatal("unknown command should exit 2")
	}
}

func TestJWTFromStdin(t *testing.T) {
	tok := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjMiLCJleHAiOjE3MDAwMDAwMDB9.c2ln"
	c, o, _ := runCLI(t, tok+"\n", "jwt")
	if c != 0 || !strings.Contains(o, `"sub": "123"`) || !strings.Contains(o, "EXPIRED") || !strings.Contains(o, "NOT verified") {
		t.Fatalf("%d %s", c, o)
	}
}

func TestEpoch(t *testing.T) {
	c, o, _ := runCLI(t, "", "epoch", "1700000000")
	if c != 0 || !strings.Contains(o, "2023-11-14T22:13:20Z") {
		t.Fatalf("%s", o)
	}
}

func TestEnvdiffHidesValues(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a.env"), filepath.Join(d, "b.env")
	_ = os.WriteFile(a, []byte("KEY=supersecret1\nONLY_A=1\n"), 0o600)
	_ = os.WriteFile(b, []byte("KEY=supersecret2\nONLY_B=1\n"), 0o600)
	c, o, _ := runCLI(t, "", "envdiff", a, b)
	if c != 1 || strings.Contains(o, "supersecret") || !strings.Contains(o, "ONLY_A") || !strings.Contains(o, "ONLY_B") {
		t.Fatalf("%d %s", c, o)
	}
	_, o, _ = runCLI(t, "", "envdiff", a, b, "--show")
	if !strings.Contains(o, "supersecret1") {
		t.Fatalf("--show should print values: %s", o)
	}
}

func TestUUID(t *testing.T) {
	_, o, _ := runCLI(t, "", "uuid", "-n", "3", "--v7")
	if len(strings.Fields(o)) != 3 {
		t.Fatalf("%q", o)
	}
}

func TestPortBadInput(t *testing.T) {
	if c, _, _ := runCLI(t, "", "port", "abc"); c != 2 {
		t.Fatal("bad port should exit 2")
	}
}

func TestUUIDHelpExitsZero(t *testing.T) {
	if c, _, _ := runCLI(t, "", "uuid", "-h"); c != 0 {
		t.Fatal("uuid -h should exit 0")
	}
}
