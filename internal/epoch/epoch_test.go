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
