//go:build goexperiment.simd

package index_test

import (
	"testing"

	"github.com/gopherust-io/zjson/internal/index"
)

func TestSIMDMatchesScalar(t *testing.T) {
	fixtures := []string{
		`{}`,
		`{"a":1,"b":[true,false,null]}`,
		`{"brace":"{[]}:,\"}"}`,
		`["{","}","[","]",":",",","\\"]`,
		`{"esc":"\\\"quotes\\\""}`,
		`"plain"`,
		`12345`,
		`{"u":"\u0041\u0022"}`,
		string(makeJSON(4096)),
	}
	for _, in := range fixtures {
		data := []byte(in)
		want, werr := index.ScalarIndex(data, nil)
		got, gerr := index.SIMDIndex(data, nil)
		if (werr == nil) != (gerr == nil) {
			t.Fatalf("%q err mismatch scalar=%v simd=%v", trim(in), werr, gerr)
		}
		if werr != nil {
			continue
		}
		if len(want) != len(got) {
			t.Fatalf("%q len want %d got %d", trim(in), len(want), len(got))
		}
		for i := range want {
			if want[i] != got[i] {
				t.Fatalf("%q offset[%d] want %d got %d", trim(in), i, want[i], got[i])
			}
		}
	}
}

func TestDefaultIsSIMD(t *testing.T) {
	_, ok := index.Default().(index.SIMD)
	if !ok {
		t.Fatalf("Default() = %T, want SIMD", index.Default())
	}
}

func makeJSON(n int) []byte {
	b := make([]byte, 0, n+16)
	b = append(b, '{', '"', 'k', '"', ':', '"')
	for len(b) < n-2 {
		b = append(b, 'x')
	}
	b = append(b, '"', '}')
	return b
}

func trim(s string) string {
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return s
}
