package port

import (
	"net"
	"os"
	"runtime"
	"testing"
)

const netstat = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       1032
  TCP    0.0.0.0:3000           0.0.0.0:0              LISTENING       4242
  TCP    [::]:3000              [::]:0                 LISTENING       4242
  TCP    127.0.0.1:30001        0.0.0.0:0              LISTENING       777
  TCP    10.0.0.5:3000          10.0.0.9:51234         ESTABLISHED     999
`

func TestParseNetstat(t *testing.T) {
	got := ParseNetstat(netstat, 3000)
	if len(got) != 1 || got[0].PID != 4242 {
		t.Fatalf("%+v", got)
	}
	if len(ParseNetstat(netstat, 80)) != 0 {
		t.Fatal("port 80 is not listening")
	}
}

func TestParseLsof(t *testing.T) {
	out := "COMMAND   PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME\nnode    5150 me    23u  IPv4 0x1      0t0  TCP *:3000 (LISTEN)\n"
	got := ParseLsof(out)
	if len(got) != 1 || got[0].PID != 5150 || got[0].Name != "node" {
		t.Fatalf("%+v", got)
	}
}

func TestParseProcNet(t *testing.T) {
	text := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
		"   0: 00000000:0BB8 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1 0 100 0 0\n" +
		"   1: 0100007F:0035 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 999 1 0 100 0 0\n"
	got := ParseProcNet(text, 3000)
	if len(got) != 1 || got[0] != "12345" {
		t.Fatalf("%v", got)
	}
}

func TestFindRealListener(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linux only")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	p := l.Addr().(*net.TCPAddr).Port
	owners, err := Find(p)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, o := range owners {
		if o.PID == os.Getpid() {
			found = true
		}
	}
	if !found {
		t.Fatalf("our own listener on %d not found: %+v", p, owners)
	}
}

func TestParseNetstatIPv6(t *testing.T) {
	out := "  Proto  Local Address          Foreign Address        State           PID\n  TCP    [::]:3000              [::]:0                 LISTENING       4242\n"
	got := ParseNetstat(out, 3000)
	if len(got) != 1 || got[0].PID != 4242 {
		t.Fatalf("%+v", got)
	}
}
