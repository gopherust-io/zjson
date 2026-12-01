package scan

import (
	"bytes"
	"testing"
)

func TestSkipStringFast(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantEnd int
		wantOK  bool
	}{
		{name: "ascii", in: `"hello"`, wantEnd: 7, wantOK: true},
		{name: "escape", in: `"a\"b"`, wantEnd: 6, wantOK: true},
		{name: "control_allowed", in: "\"a\n b\"", wantEnd: 6, wantOK: true},
		{name: "unclosed", in: `"abc`, wantOK: false},
		{name: "truncated_escape", in: `"\`, wantOK: false},
		{name: "not_string", in: `abc`, wantOK: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			end, ok := SkipStringFast([]byte(tc.in), 0)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v want %v end=%d", ok, tc.wantOK, end)
			}
			if tc.wantOK && end != tc.wantEnd {
				t.Fatalf("end=%d want %d", end, tc.wantEnd)
			}
		})
	}
}

func TestScanString(t *testing.T) {
	cases := []struct {
		name       string
		in         string // includes opening quote; ScanString starts at 0
		wantEnd    int
		wantEscape bool
		wantNon    bool
		wantErr    string
	}{
		{name: "empty", in: `""`, wantEnd: 2},
		{name: "ascii", in: `"hello"`, wantEnd: 7},
		{name: "exactly_8", in: `"abcdefgh"`, wantEnd: 10},
		{name: "long_ascii", in: `"` + string(bytes.Repeat([]byte("abcdefgh"), 4)) + `"`, wantEnd: 1 + 32 + 1},
		{name: "quote_at_boundary", in: `"` + string(bytes.Repeat([]byte("x"), 7)) + `"`, wantEnd: 9},
		{name: "escape", in: `"a\"b"`, wantEnd: 6, wantEscape: true},
		{name: "escape_mid_long", in: `"` + string(bytes.Repeat([]byte("a"), 10)) + `\n` + string(bytes.Repeat([]byte("b"), 10)) + `"`, wantEnd: 1 + 10 + 2 + 10 + 1, wantEscape: true},
		{name: "unicode", in: `"\u0041"`, wantEnd: 8, wantEscape: true, wantNon: false},
		{name: "surrogate", in: `"\uD834\uDD1E"`, wantEnd: 14, wantEscape: true},
		{name: "orphan_surrogate", in: `"\uD834"`, wantErr: "invalid utf-8"},
		{name: "nonascii", in: `"café"`, wantEnd: 1 + len("café") + 1, wantNon: true},
		{name: "utf8_euro_clef", in: "\"\xe2\x82\xac\xf0\x9d\x84\x9e\"", wantEnd: 9, wantNon: true},
		{name: "utf8_cont_80_9f", in: "\"\xe2\x82\xac\"", wantEnd: 5, wantNon: true},
		{name: "control", in: "\"a\x01b\"", wantErr: "unescaped control character"},
		{name: "unclosed", in: `"abc`, wantErr: "unclosed string"},
		{name: "bad_escape", in: `"\x"`, wantErr: "invalid escape"},
		{name: "truncated_escape", in: `"\`, wantErr: "truncated escape"},
		{name: "truncated_unicode", in: `"\u00"`, wantErr: "truncated unicode escape"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.in)
			end, flags, err := ScanString(data, 0)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, end=%d", tc.wantErr, end)
				}
				if err.Error() != tc.wantErr {
					t.Fatalf("err=%q want %q", err.Error(), tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if end != tc.wantEnd {
				t.Fatalf("end=%d want %d", end, tc.wantEnd)
			}
			gotEsc := flags&FlagEscape != 0
			gotNon := flags&FlagNonASCII != 0
			if gotEsc != tc.wantEscape || gotNon != tc.wantNon {
				t.Fatalf("flags escape=%v non=%v want escape=%v non=%v",
					gotEsc, gotNon, tc.wantEscape, tc.wantNon)
			}
		})
	}
}

func TestSkipWS(t *testing.T) {
	in := []byte("  \n\t\r  x")
	if got := SkipWS(in, 0); got != 7 || in[got] != 'x' {
		t.Fatalf("got %d", got)
	}
	if got := SkipWS([]byte("abc"), 0); got != 0 {
		t.Fatalf("got %d", got)
	}
	exact8 := append(bytes.Repeat([]byte(" "), 8), 'y')
	if got := SkipWS(exact8, 0); got != 8 || exact8[got] != 'y' {
		t.Fatalf("exact8 got %d", got)
	}
	nine := append(bytes.Repeat([]byte(" "), 9), 'y')
	if got := SkipWS(nine, 0); got != 9 || nine[got] != 'y' {
		t.Fatalf("nine got %d", got)
	}
	// 0x00 is < 0x21 but not JSON whitespace
	nul := []byte{0x00, 'x'}
	if got := SkipWS(nul, 0); got != 0 {
		t.Fatalf("nul got %d want 0", got)
	}
}
