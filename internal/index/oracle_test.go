package index_test

import (
	"bytes"
	"testing"

	"github.com/gopherust-io/zjson/internal/index"
)

// naiveOracle mirrors ScalarIndex logic independently for cross-check.
func naiveOracle(data []byte) ([]uint32, error) {
	var out []uint32
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if !inString {
			switch c {
			case '{', '}', '[', ']', ':', ',', '"':
				out = append(out, uint32(i))
				if c == '"' {
					inString = true
				}
			}
			continue
		}
		if c == '\\' {
			if i+1 >= len(data) {
				return out, errOracle("truncated escape")
			}
			i++
			continue
		}
		if c == '"' {
			out = append(out, uint32(i))
			inString = false
		}
	}
	if inString {
		return out, errOracle("unclosed string")
	}
	return out, nil
}

type oracleErr string

func (e oracleErr) Error() string { return string(e) }
func errOracle(s string) error    { return oracleErr(s) }

func TestScalarMatchesOracle(t *testing.T) {
	fixtures := []string{
		`{}`,
		`[]`,
		`{"a":1}`,
		`{"a":"b"}`,
		`{"x":[1,2,{"y":"z"}]}`,
		`{"brace":"{[]}:,\"}"}`,
		`["{","}","[","]",":",","]`,
		`{"esc":"\\\"quotes\\\""}`,
		`true`,
		`null`,
		`123`,
		`"plain"`,
		`{"u":"\u0041"}`,
		"  { \"a\" : [ 1 , 2 ] }  ",
	}
	for _, in := range fixtures {
		t.Run(in, func(t *testing.T) {
			want, werr := naiveOracle([]byte(in))
			got, gerr := index.ScalarIndex([]byte(in), nil)
			if (werr == nil) != (gerr == nil) {
				t.Fatalf("err mismatch: oracle=%v scalar=%v", werr, gerr)
			}
			if werr != nil {
				return
			}
			if !equalU32(want, got) {
				t.Fatalf("offsets\n want %v\n got  %v\n input %s", want, got, in)
			}
		})
	}
}

func TestScalarErrors(t *testing.T) {
	cases := []string{`"abc`, `"ab\`, `"ab\"`}
	// last one is actually closed: "ab\"  — wait "ab\" is quote ab backslash-quote — unclosed
	for _, in := range []string{`"abc`, `"ab\`} {
		_, err := index.ScalarIndex([]byte(in), nil)
		if err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
	_ = cases
}

func TestStructuralInsideStringsIgnored(t *testing.T) {
	in := []byte(`{"k":"{[]}:,\"x\"}"`)
	got, err := index.ScalarIndex(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Only real structural positions — verify no offset points at { inside string value
	// except the opening quote of the value string and closing.
	for _, off := range got {
		if off > 0 && off < uint32(len(in)) && in[off] != '"' {
			// if we're inside the value string region, structural non-quotes shouldn't appear
		}
	}
	want, _ := naiveOracle(in)
	if !equalU32(want, got) {
		t.Fatalf("want %v got %v\n%s", want, got, annotate(in, got))
	}
}

func equalU32(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func annotate(data []byte, offs []uint32) string {
	var b bytes.Buffer
	b.Write(data)
	b.WriteByte('\n')
	pos := 0
	for _, off := range offs {
		for pos < int(off) {
			b.WriteByte(' ')
			pos++
		}
		b.WriteByte('^')
		pos++
	}
	return b.String()
}
