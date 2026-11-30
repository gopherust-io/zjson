package zjson_test

import (
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  *zjson.Error
		want []string
	}{
		{
			name: "with msg",
			err:  &zjson.Error{Offset: 12, Kind: zjson.KindSyntax, Msg: "expected ','"},
			want: []string{"syntax", "12", "expected ','"},
		},
		{
			name: "without msg",
			err:  &zjson.Error{Offset: 0, Kind: zjson.KindEOF},
			want: []string{"eof", "0"},
		},
		{
			name: "escape",
			err:  &zjson.Error{Offset: 5, Kind: zjson.KindEscape, Msg: "bad unicode"},
			want: []string{"escape", "5", "bad unicode"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Fatalf("Error() = %q, want substring %q", got, w)
				}
			}
		})
	}
}

func TestKindString(t *testing.T) {
	cases := map[zjson.Kind]string{
		zjson.KindSyntax:   "syntax",
		zjson.KindUTF8:     "utf8",
		zjson.KindDepth:    "depth",
		zjson.KindOverflow: "overflow",
		zjson.KindEOF:      "eof",
		zjson.KindEscape:   "escape",
		zjson.Kind(0):      "unknown",
	}
	for k, want := range cases {
		if got := k.String(); got != want {
			t.Fatalf("Kind(%d).String() = %q, want %q", k, got, want)
		}
	}
}

func TestTypeString(t *testing.T) {
	cases := map[zjson.Type]string{
		zjson.TypeInvalid: "invalid",
		zjson.TypeNull:    "null",
		zjson.TypeBool:    "bool",
		zjson.TypeNumber:  "number",
		zjson.TypeString:  "string",
		zjson.TypeObject:  "object",
		zjson.TypeArray:   "array",
	}
	for typ, want := range cases {
		if got := typ.String(); got != want {
			t.Fatalf("Type(%d).String() = %q, want %q", typ, got, want)
		}
	}
}

func TestValueMissing(t *testing.T) {
	v := zjson.Value{}
	if v.Exists() {
		t.Fatal("zero Value should not Exist")
	}
	if v.Type() != zjson.TypeInvalid {
		t.Fatalf("Type = %v", v.Type())
	}
	if v.Raw() != nil {
		t.Fatalf("Raw = %v", v.Raw())
	}
	if v.String() != "" {
		t.Fatalf("String = %q", v.String())
	}
}
