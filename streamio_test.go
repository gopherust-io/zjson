package zjson_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestDecoderNDJSON(t *testing.T) {
	in := `{"n":1}
{"n":2}
{"n":3}
`
	dec := zjson.NewDecoder(strings.NewReader(in))
	for want := 1; want <= 3; want++ {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("decode %d: %v", want, err)
		}
		if int(m["n"].(float64)) != want {
			t.Fatalf("got %#v want n=%d", m, want)
		}
	}
	var m map[string]any
	if err := dec.Decode(&m); !errors.Is(err, io.EOF) {
		t.Fatalf("want EOF, got %v", err)
	}
}

func TestDecoderSingle(t *testing.T) {
	dec := zjson.NewDecoder(strings.NewReader(`[1,2,3]`))
	var a []any
	if err := dec.Decode(&a); err != nil {
		t.Fatal(err)
	}
	if len(a) != 3 {
		t.Fatalf("%v", a)
	}
	if err := dec.Decode(&a); !errors.Is(err, io.EOF) {
		t.Fatalf("%v", err)
	}
}

func TestDecoderTruncated(t *testing.T) {
	dec := zjson.NewDecoder(strings.NewReader(`{"a":`))
	var m map[string]any
	if err := dec.Decode(&m); err == nil {
		t.Fatal("expected error")
	}
}

func TestEncoderDecoderRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	enc := zjson.NewEncoder(&buf)
	for _, v := range []any{
		map[string]any{"x": 1.0},
		map[string]any{"x": 2.0},
	} {
		if err := enc.Encode(v); err != nil {
			t.Fatal(err)
		}
	}
	dec := zjson.NewDecoder(&buf)
	for want := 1.0; want <= 2.0; want++ {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m["x"] != want {
			t.Fatalf("%v", m)
		}
	}
}

type oneByteReader struct {
	s string
	i int
}

func (r *oneByteReader) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	p[0] = r.s[r.i]
	r.i++
	return 1, nil
}

func TestDecoderChunkedRefill(t *testing.T) {
	payload := `{"a":1}{"b":2}{"c":3}`
	dec := zjson.NewDecoder(&oneByteReader{s: payload})
	keys := []string{"a", "b", "c"}
	for _, k := range keys {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if _, ok := m[k]; !ok {
			t.Fatalf("%#v missing %s", m, k)
		}
	}
	var m map[string]any
	if err := dec.Decode(&m); !errors.Is(err, io.EOF) {
		t.Fatalf("%v", err)
	}
}

func TestDecoderTokenMoreArray(t *testing.T) {
	in := `[{"n":1},{"n":2},{"n":3}]`
	dec := zjson.NewDecoder(&oneByteReader{s: in})
	tok, err := dec.Token()
	if err != nil {
		t.Fatal(err)
	}
	if tok != json.Delim('[') {
		t.Fatalf("%v", tok)
	}
	sum := 0
	for dec.More() {
		var item struct {
			N int `json:"n"`
		}
		if err := dec.Decode(&item); err != nil {
			t.Fatal(err)
		}
		sum += item.N
	}
	if sum != 6 {
		t.Fatalf("sum=%d", sum)
	}
	tok, err = dec.Token()
	if err != nil {
		t.Fatal(err)
	}
	if tok != json.Delim(']') {
		t.Fatalf("%v", tok)
	}
}
