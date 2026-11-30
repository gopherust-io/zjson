package unescape_test

import (
	"bytes"
	"testing"

	"github.com/gopherust-io/zjson/internal/unescape"
)

func TestStringNoEscape(t *testing.T) {
	in := []byte(`"hello"`)
	out, buf, err := unescape.String(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, []byte("hello")) {
		t.Fatalf("got %q", out)
	}
	if buf != nil {
		t.Fatalf("expected nil buf reuse, got %q", buf)
	}
}

func TestStringEscapes(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`"a\"b"`, `a"b`},
		{`"a\\b"`, `a\b`},
		{`"a\/b"`, `a/b`},
		{`"a\nb"`, "a\nb"},
		{`"a\tb"`, "a\tb"},
		{`"\u0041"`, "A"},
		{`"\uD83D\uDE00"`, "😀"},
	}
	var buf []byte
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			out, newBuf, err := unescape.String([]byte(tt.in), buf)
			if err != nil {
				t.Fatal(err)
			}
			buf = newBuf
			if string(out) != tt.want {
				t.Fatalf("got %q want %q", out, tt.want)
			}
		})
	}
}

func TestRejectBadSurrogates(t *testing.T) {
	bads := []string{
		`"\uD800"`,      // orphan high
		`"\uDC00"`,      // lone low
		`"\uD800\u0041"`, // high + non-low
	}
	for _, in := range bads {
		_, _, err := unescape.String([]byte(in), nil)
		if err == nil {
			t.Fatalf("expected error for %s", in)
		}
	}
}

func TestRejectBadEscape(t *testing.T) {
	_, _, err := unescape.String([]byte(`"\x"`), nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
