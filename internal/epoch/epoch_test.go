package epoch

import "testing"

func TestParseGuessesUnit(t *testing.T) {
	want := int64(1700000000)
	for _, in := range []string{"1700000000", "1700000000000", "1700000000000000", "1700000000000000000", "2023-11-14T22:13:20Z", "2023-11-14 22:13:20"} {
		got, err := Parse(in)
		if err != nil || got.Unix() != want {
			t.Fatalf("%s -> %v %v", in, got, err)
		}
	}
	if _, err := Parse("soon"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestParseFractionalSeconds(t *testing.T) {
	got, err := Parse("1700000000.5")
	if err != nil || got.Unix() != 1700000000 || got.Nanosecond() != 500_000_000 {
		t.Fatalf("%v %v", got, err)
	}
	ms, err := Parse("1700000000123.5")
	if err != nil || ms.UnixMilli() != 1700000000123 || ms.Nanosecond() != 123_500_000 {
		t.Fatalf("%v %v", ms, err)
	}
	if _, err := Parse("1.2.3"); err == nil {
		t.Fatal("1.2.3 is not a timestamp")
	}
}
