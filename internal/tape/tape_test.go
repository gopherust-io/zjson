package tape_test

import (
	"testing"

	"github.com/gopherust-io/zjson/internal/tape"
)

func TestBuildValid(t *testing.T) {
	tests := []struct {
		in      string
		root    tape.Type
		size    uint32
		nNodes  int
	}{
		{`{}`, tape.Object, 0, 1},
		{`[]`, tape.Array, 0, 1},
		{`null`, tape.Null, 0, 1},
		{`true`, tape.Bool, 0, 1},
		{`false`, tape.Bool, 0, 1},
		{`123`, tape.Number, 0, 1},
		{`-1.5e+2`, tape.Number, 0, 1},
		{`"hi"`, tape.String, 0, 1},
		{`{"a":1}`, tape.Object, 1, 3},
		{`[1,2,3]`, tape.Array, 3, 4},
		{`{"a":{"b":[true]}}`, tape.Object, 1, 6},
		{`  { "x" : [ 1 , 2 ] }  `, tape.Object, 1, 5},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			nodes, err := tape.Build([]byte(tt.in), tape.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if len(nodes) != tt.nNodes {
				t.Fatalf("nodes=%d want %d: %+v", len(nodes), tt.nNodes, nodes)
			}
			if nodes[0].Type != tt.root {
				t.Fatalf("root type %v want %v", nodes[0].Type, tt.root)
			}
			if nodes[0].Size != tt.size {
				t.Fatalf("size %d want %d", nodes[0].Size, tt.size)
			}
			if nodes[0].Jump != uint32(len(nodes)) {
				t.Fatalf("root jump %d want %d", nodes[0].Jump, len(nodes))
			}
		})
	}
}

func TestBuildInvalid(t *testing.T) {
	bads := []string{
		``,
		`{`,
		`[`,
		`{"a":1,}`,
		`[1,]`,
		`{"a" 1}`,
		`'x'`,
		`01`,
		`-`,
		`{"a":1}{}`,
		`"\x"`,
		"\"\x00\"",
		`{"a":`,
	}
	for _, in := range bads {
		t.Run(in, func(t *testing.T) {
			_, err := tape.Build([]byte(in), tape.Options{})
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestMaxDepth(t *testing.T) {
	_, err := tape.Build([]byte(`[[[[[]]]]]`), tape.Options{MaxDepth: 2})
	if err == nil {
		t.Fatal("expected depth error")
	}
}

func TestDuplicateKeysLastWinsStructure(t *testing.T) {
	nodes, err := tape.Build([]byte(`{"a":1,"a":2}`), tape.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if nodes[0].Size != 2 {
		t.Fatalf("pairs=%d", nodes[0].Size)
	}
}
