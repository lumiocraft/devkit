package envdiff

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	got := Parse("# c\nA=1\nexport B=\"two words\"\nC='x'\nD=val # note\n\nbad line\nE=\n")
	want := map[string]string{"A": "1", "B": "two words", "C": "x", "D": "val", "E": ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestCompare(t *testing.T) {
	a := Parse("A=1\nB=2\nC=3\nD=\n")
	b := Parse("A=1\nB=9\nE=5\nD=\nF=\n")
	r := Compare(a, b)
	if !reflect.DeepEqual(r.OnlyA, []string{"C"}) || !reflect.DeepEqual(r.OnlyB, []string{"E", "F"}) ||
		!reflect.DeepEqual(r.Different, []string{"B"}) || !reflect.DeepEqual(r.Same, []string{"A", "D"}) {
		t.Fatalf("%+v", r)
	}
	if !reflect.DeepEqual(r.EmptyA, []string{"D"}) || !reflect.DeepEqual(r.EmptyB, []string{"D", "F"}) {
		t.Fatalf("empty: %+v", r)
	}
}

func TestParseQuotedValueWithComment(t *testing.T) {
	got := Parse("A=\"x\" # note\nB='y y'   # more\nC=\"a # not a comment\"\n")
	want := map[string]string{"A": "x", "B": "y y", "C": "a # not a comment"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}
