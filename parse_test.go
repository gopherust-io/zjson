package zjson_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestParseRoot(t *testing.T) {
	doc, err := zjson.Parse([]byte(`{"a":1,"b":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Release()
	root := doc.Root()
	if root.Type() != zjson.TypeObject {
		t.Fatalf("type %v", root.Type())
	}
	if root.Len() != 2 {
		t.Fatalf("len %d", root.Len())
	}
}

func TestParseErrors(t *testing.T) {
	_, err := zjson.Parse(nil)
	if err == nil {
		t.Fatal("expected empty error")
	}
	_, err = zjson.Parse([]byte(`{"a":}`))
	if err == nil {
		t.Fatal("expected syntax error")
	}
}

func TestValueAccessors(t *testing.T) {
	doc, err := zjson.Parse([]byte(`[true, false, null, 42, "hi"]`))
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Release()
	root := doc.Root()
	if b, ok := root.Index(0).Bool(); !ok || !b {
		t.Fatalf("true")
	}
	if b, ok := root.Index(1).Bool(); !ok || b {
		t.Fatalf("false")
	}
	if root.Index(2).Type() != zjson.TypeNull {
		t.Fatalf("null")
	}
	if n, ok := root.Index(3).Int(); !ok || n != 42 {
		t.Fatalf("int %v %v", n, ok)
	}
	if root.Index(4).String() != "hi" {
		t.Fatalf("string %q", root.Index(4).String())
	}
}

func TestPooledParseAllocs(t *testing.T) {
	data := []byte(`{"n":1}`)
	// Warmup pool and buffers.
	for i := 0; i < 10; i++ {
		doc, err := zjson.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		_ = doc.Root().Type()
		doc.Release()
	}
	allocs := testing.AllocsPerRun(100, func() {
		doc, err := zjson.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		doc.Release()
	})
	// Gate: keep allocations bounded; exact zero depends on map/clear and grow paths.
	if allocs > 8 {
		t.Fatalf("allocs/op = %v, want <= 8", allocs)
	}
	t.Logf("pooled Parse+Release allocs/op = %v", allocs)
}
