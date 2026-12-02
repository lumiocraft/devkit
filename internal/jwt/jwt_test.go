package jwt

import (
	"strings"
	"testing"
	"time"
)

// header {"alg":"HS256","typ":"JWT"}, payload {"sub":"123","exp":1700000000,"iat":1699990000}
const sample = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjMiLCJleHAiOjE3MDAwMDAwMDAsImlhdCI6MTY5OTk5MDAwMH0.c2ln"

func TestDecode(t *testing.T) {
	tok, err := Decode("Bearer " + sample)
	if err != nil {
		t.Fatal(err)
	}
	if tok.Header["alg"] != "HS256" || tok.Payload["sub"] != "123" || !tok.HasSig {
		t.Fatalf("%+v", tok)
	}
	times := tok.Times(time.Unix(1700000100, 0))
	if len(times) != 2 || !strings.Contains(times[1], "EXPIRED 1m ago") {
		t.Fatalf("%v", times)
	}
	times = tok.Times(time.Unix(1699999000, 0))
	if !strings.Contains(times[1], "expires in 16m") {
		t.Fatalf("%v", times)
	}
}

func TestDecodeErrors(t *testing.T) {
	for _, in := range []string{"", "a.b", "a.b.c.d", "!!!.!!!.x", "e30.bm90anNvbg.x"} {
		if _, err := Decode(in); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestPrettyKeepsHTMLCharacters(t *testing.T) {
	out := Pretty(map[string]any{"name": "a<b>&c"})
	if !strings.Contains(out, "a<b>&c") {
		t.Fatal(out)
	}
}
