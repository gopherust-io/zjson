package path_test

import (
	"testing"

	"github.com/gopherust-io/zjson/internal/path"
	"github.com/gopherust-io/zjson/internal/tape"
)

func TestPathGet(t *testing.T) {
	data := []byte(`{"items":[{"id":1},{"id":2}]}`)
	nodes, err := tape.Build(data, tape.Options{})
	if err != nil {
		t.Fatal(err)
	}
	idx := path.Get(data, nodes, "items.1.id")
	if idx < 0 {
		t.Fatal("missing")
	}
	if nodes[idx].Type != tape.Number {
		t.Fatalf("type %v", nodes[idx].Type)
	}
	if string(data[nodes[idx].Start:nodes[idx].End]) != "2" {
		t.Fatalf("value")
	}
}
