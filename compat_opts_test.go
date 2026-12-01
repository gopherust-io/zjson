package zjson_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestDecoderUseNumber(t *testing.T) {
	dec := zjson.NewDecoder(strings.NewReader(`{"n":1,"a":[2.5]}`))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	n, ok := m["n"].(json.Number)
	if !ok || n.String() != "1" {
		t.Fatalf("n=%T %#v", m["n"], m["n"])
	}
	a, ok := m["a"].([]any)
	if !ok || len(a) != 1 {
		t.Fatalf("a=%#v", m["a"])
	}
	if a[0].(json.Number).String() != "2.5" {
		t.Fatalf("a0=%#v", a[0])
	}
}

func TestDecoderUseNumberToken(t *testing.T) {
	dec := zjson.NewDecoder(strings.NewReader(`[3]`))
	dec.UseNumber()
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	tok, err := dec.Token()
	if err != nil {
		t.Fatal(err)
	}
	n, ok := tok.(json.Number)
	if !ok || n.String() != "3" {
		t.Fatalf("%T %#v", tok, tok)
	}
}

func TestUnmarshalStillFloat64(t *testing.T) {
	var m map[string]any
	if err := zjson.Unmarshal([]byte(`{"n":1}`), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["n"].(float64); !ok {
		t.Fatalf("want float64, got %T", m["n"])
	}
}

func TestEncoderSetIndent(t *testing.T) {
	var buf bytes.Buffer
	enc := zjson.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{"a": 1.0, "b": true}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	want := "{\n  \"a\": 1,\n  \"b\": true\n}\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
