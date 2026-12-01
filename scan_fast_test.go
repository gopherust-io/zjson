package zjson

import (
	"strconv"
	"testing"
	"unsafe"
)

func TestFastFloat(t *testing.T) {
	cases := []string{
		"0", "1", "42", "-7", "10.5", "9.5", "3.14", "0.5", "-0.25",
		"123.456", "1.0", "1000000.1", "1e2", "1E-2", "-3.5e1",
		"1.7976931348623157e+308",
	}
	for _, s := range cases {
		want, werr := strconv.ParseFloat(s, 64)
		got, ok := FastFloat([]byte(s))
		if werr != nil {
			if ok {
				t.Fatalf("%q: want fail, got %v", s, got)
			}
			continue
		}
		if !ok {
			t.Fatalf("%q: FastFloat failed", s)
		}
		if got != want {
			t.Fatalf("%q: got %v want %v", s, got, want)
		}
	}
	if _, ok := FastFloat([]byte("")); ok {
		t.Fatal("empty should fail")
	}
	if _, ok := FastFloat([]byte("1.2.3")); ok {
		t.Fatal("double dot should fail")
	}
	if _, ok := FastFloat([]byte("abc")); ok {
		t.Fatal("letters should fail")
	}
}

func TestConsumeIntFloat(t *testing.T) {
	n, end, ok := ConsumeInt([]byte("42,"), 0)
	if !ok || n != 42 || end != 2 {
		t.Fatalf("ConsumeInt 42: n=%d end=%d ok=%v", n, end, ok)
	}
	n, end, ok = ConsumeInt([]byte("-7]"), 0)
	if !ok || n != -7 || end != 2 {
		t.Fatalf("ConsumeInt -7: n=%d end=%d ok=%v", n, end, ok)
	}
	_, end, ok = ConsumeInt([]byte("10.5,"), 0)
	if ok || end != 4 {
		t.Fatalf("ConsumeInt 10.5: end=%d ok=%v want end=4 ok=false", end, ok)
	}
	_, end, ok = ConsumeInt([]byte(""), 0)
	if ok || end != 0 {
		t.Fatalf("ConsumeInt empty: end=%d ok=%v", end, ok)
	}
	_, end, ok = ConsumeUint([]byte("-1,"), 0)
	if ok || end != 2 {
		t.Fatalf("ConsumeUint -1: end=%d ok=%v", end, ok)
	}
	f, end, ok := ConsumeFloat([]byte("10.5,"), 0)
	if !ok || f != 10.5 || end != 4 {
		t.Fatalf("ConsumeFloat 10.5: f=%v end=%d ok=%v", f, end, ok)
	}
	f, end, ok = ConsumeFloat([]byte("3.14}"), 0)
	if !ok || f != 3.14 || end != 4 {
		t.Fatalf("ConsumeFloat 3.14: f=%v end=%d ok=%v", f, end, ok)
	}
	u, end, ok := ConsumeUint([]byte("9}"), 0)
	if !ok || u != 9 || end != 1 {
		t.Fatalf("ConsumeUint 9: u=%d end=%d ok=%v", u, end, ok)
	}
}

func TestErrUnknownFieldSentinel(t *testing.T) {
	if ErrUnknownField == nil || ErrUnknownField.Error() == "" {
		t.Fatal("ErrUnknownField must be a non-empty sentinel")
	}
}

func TestLayoutEntPacked(t *testing.T) {
	if got := unsafe.Sizeof(Type(0)); got != 1 {
		t.Fatalf("Type size = %d, want 1 (uint8)", got)
	}
	if got := unsafe.Sizeof(ent{}); got > 28 {
		t.Fatalf("ent size = %d, want <= 28", got)
	}
	if got := unsafe.Sizeof(Object{}); got > 1400 {
		t.Fatalf("Object size = %d, want <= 1400 after pack", got)
	}
}
