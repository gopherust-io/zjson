package stream_test

import (
	"testing"

	"github.com/gopherust-io/zjson/internal/stream"
)

func TestStreamGet(t *testing.T) {
	data := []byte(`{"user":{"name":"ann","ids":[10,20]},"a":1,"a":2}`)
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{"user.name", `"ann"`, true},
		{"user.ids.0", `10`, true},
		{"a", `1`, true}, // first-wins
		{"missing", "", false},
		{"user.ids.#", "", true},
	}
	for _, tt := range tests {
		r := stream.Get(data, tt.path)
		if r.OK != tt.ok {
			t.Fatalf("%s OK=%v", tt.path, r.OK)
		}
		if !tt.ok {
			continue
		}
		if tt.path == "user.ids.#" {
			if !r.Length || r.Len != 2 {
				t.Fatalf("len %#v", r)
			}
			continue
		}
		got := string(data[r.Start:r.End])
		if got != tt.want {
			t.Fatalf("%s got %q want %q", tt.path, got, tt.want)
		}
	}
}
