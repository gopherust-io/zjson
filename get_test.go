package zjson_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestGetBasic(t *testing.T) {
	data := []byte(`{"user":{"name":"ann","ids":[10,20]},"a":1,"a":2}`)
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{"user.name", "ann", true},
		{"user.ids.0", "10", true},
		{"user.ids.1", "20", true},
		{"user.ids.#", "2", true},
		{"a", "2", true}, // last-wins
		{"missing", "", false},
		{"user.ids.9", "", false},
		{"#", "3", true}, // root object pairs (duplicate key counted twice on tape)
	}
	doc, err := zjson.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Release()
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			v := doc.Get(tt.path)
			if v.Exists() != tt.ok {
				t.Fatalf("Exists=%v want %v", v.Exists(), tt.ok)
			}
			if !tt.ok {
				return
			}
			if tt.path == "user.ids.#" || tt.path == "#" {
				n, ok := v.Int()
				if !ok {
					t.Fatal("Int")
				}
				want := int64(2)
				if tt.path == "#" {
					want = 3
				}
				if n != want {
					t.Fatalf("got %d want %d", n, want)
				}
				return
			}
			if v.String() != tt.want {
				t.Fatalf("got %q want %q", v.String(), tt.want)
			}
		})
	}
}

func TestPackageGet(t *testing.T) {
	v := zjson.Get([]byte(`{"x":{"y":3}}`), "x.y")
	if !v.Exists() {
		t.Fatal("missing")
	}
	n, ok := v.Int()
	if !ok || n != 3 {
		t.Fatalf("%v %v", n, ok)
	}
}
