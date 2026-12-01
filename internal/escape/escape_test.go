package escape

import "testing"

func TestStringSizeMatchesAppend(t *testing.T) {
	cases := []string{
		"",
		"hello",
		`a"b`,
		"a\\b",
		"a\nb\tt",
		"café",
		string([]byte{0x01, 0xff}),
	}
	for _, s := range cases {
		got := StringSize(s)
		want := len(AppendString(nil, s))
		if got != want {
			t.Fatalf("%q: StringSize=%d want %d", s, got, want)
		}
	}
}
