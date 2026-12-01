package codectest_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codectest"
)

func TestGeneratedRoundTrip(t *testing.T) {
	p := codectest.Person{Name: "ann", Age: 30, OK: true}
	b, err := zjson.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var out codectest.Person
	if err := zjson.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out != p {
		t.Fatalf("%+v vs %+v", out, p)
	}
	// Ensure generated methods are used (Marshaler/Unmarshaler).
	var _ zjson.Marshaler = p
	var _ zjson.Unmarshaler = &out
}
