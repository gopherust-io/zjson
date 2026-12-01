//go:build zjson_noreflect

package codectest_test

import (
	"errors"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codectest"
)

func TestNoreflectStubAndCodegen(t *testing.T) {
	var s string
	if err := zjson.UnmarshalReflect([]byte(`"hi"`), &s); !errors.Is(err, zjson.ErrReflectDisabled) {
		t.Fatalf("stub: %v", err)
	}
	in := []byte(`{"when":"2020-01-02T03:04:05Z","when_ptr":null,"raw":{"x":1},"raw_ptr":null,"extra":{"a":1}}`)
	var d codectest.ExtraDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Extra["a"] != 1.0 {
		t.Fatalf("%+v", d)
	}
}
