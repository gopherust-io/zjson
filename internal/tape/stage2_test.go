package tape_test

import (
	"testing"

	"github.com/gopherust-io/zjson/internal/index"
	"github.com/gopherust-io/zjson/internal/tape"
)

func TestStage2BuildMatchesBuild(t *testing.T) {
	fixtures := []string{
		`{}`,
		`[]`,
		`null`,
		`true`,
		`false`,
		`123`,
		`-1.5e+2`,
		`"hi"`,
		`{"a":1}`,
		`[1,2,3]`,
		`{"a":{"b":[true]}}`,
		`  { "x" : [ 1 , 2 ] }  `,
		`{"brace":"{[]}:,\"}"}`,
		`{"esc":"\\\"quotes\\\""}`,
		`{"u":"\u0041"}`,
		`{"a":1,"a":2}`,
	}
	for _, in := range fixtures {
		t.Run(in, func(t *testing.T) {
			data := []byte(in)
			want, err := tape.Build(data, tape.Options{})
			if err != nil {
				t.Fatal(err)
			}
			st, err := index.ScalarIndex(data, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := tape.Stage2Build(data, st, nil, tape.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if len(want) != len(got) {
				t.Fatalf("len want %d got %d\nwant %+v\ngot  %+v", len(want), len(got), want, got)
			}
			for i := range want {
				if want[i] != got[i] {
					t.Fatalf("node[%d] want %#v got %#v", i, want[i], got[i])
				}
			}
		})
	}
}

func TestStage2ValidateRejects(t *testing.T) {
	bads := []string{`{"a":1,}`, `[1,]`, `{"a" 1}`, `{"a":1}{}`, ``}
	for _, in := range bads {
		data := []byte(in)
		st, err := index.ScalarIndex(data, nil)
		if err != nil {
			// Index may reject some; that's fine.
			continue
		}
		if err := tape.Stage2Validate(data, st, tape.Options{}); err == nil {
			t.Fatalf("expected error for %q", in)
		}
	}
}

func TestStage2MaxDepth(t *testing.T) {
	data := []byte(`[[[[]]]]`)
	st, err := index.ScalarIndex(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tape.Stage2Build(data, st, nil, tape.Options{MaxDepth: 2})
	if err == nil {
		t.Fatal("expected depth error")
	}
}
