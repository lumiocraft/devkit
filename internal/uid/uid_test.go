package uid

import (
	"regexp"
	"testing"
	"time"
)

func TestShapes(t *testing.T) {
	v4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	v7 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	for i := 0; i < 200; i++ {
		if !v4.MatchString(V4()) {
			t.Fatal("bad v4")
		}
		if !v7.MatchString(V7(time.Now())) {
			t.Fatal("bad v7")
		}
	}
}

func TestV7SortsByTime(t *testing.T) {
	a := V7(time.UnixMilli(1_700_000_000_000))
	b := V7(time.UnixMilli(1_700_000_000_001))
	if !(a < b) {
		t.Fatalf("v7 should sort by time: %s %s", a, b)
	}
}
