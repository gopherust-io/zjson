package zjson_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codectest"
)

type jsonHook struct {
	N int
}

func (h *jsonHook) UnmarshalJSON(b []byte) error {
	var wrap struct {
		N int `json:"n"`
	}
	if err := json.Unmarshal(b, &wrap); err != nil {
		return err
	}
	h.N = wrap.N * 10
	return nil
}

func (h jsonHook) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"n": h.N / 10})
}

func TestJSONUnmarshalerMarshaler(t *testing.T) {
	var h jsonHook
	if err := zjson.Unmarshal([]byte(`{"n":3}`), &h); err != nil {
		t.Fatal(err)
	}
	if h.N != 30 {
		t.Fatalf("got %d", h.N)
	}
	b, err := zjson.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"n":3`)) {
		t.Fatalf("%s", b)
	}
}

type tagged struct {
	V string
}

func (t *tagged) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	t.V = "got:" + s
	return nil
}

func (t tagged) MarshalJSON() ([]byte, error) {
	return json.Marshal("out:" + t.V)
}

func TestJSONHooksNested(t *testing.T) {
	var wrap struct {
		T tagged `json:"t"`
	}
	if err := zjson.Unmarshal([]byte(`{"t":"hi"}`), &wrap); err != nil {
		t.Fatal(err)
	}
	if wrap.T.V != "got:hi" {
		t.Fatalf("%q", wrap.T.V)
	}
	b, err := zjson.Marshal(wrap)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`out:got:hi`)) {
		t.Fatalf("%s", b)
	}
}

func TestZJSONPreferredOverJSON(t *testing.T) {
	// Person has UnmarshalZJSON; ensure it still works via Unmarshal.
	var p codectest.Person
	if err := zjson.Unmarshal([]byte(`{"name":"a","age":1}`), &p); err != nil {
		t.Fatal(err)
	}
	if p.Name != "a" || p.Age != 1 {
		t.Fatalf("%+v", p)
	}
}
