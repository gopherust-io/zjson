package zjson_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gopherust-io/zjson"
)

type person struct {
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
	Age  int    `json:"age"`
	OK   bool   `json:"ok,omitempty"`
}

type nested struct {
	Meta map[string]string `json:"meta"`
	User person            `json:"user"`
	Tags []string          `json:"tags"`
}

func TestUnmarshalStruct(t *testing.T) {
	in := []byte(`{"name":"ann","age":30,"ok":true}`)
	var p person
	if err := zjson.Unmarshal(in, &p); err != nil {
		t.Fatal(err)
	}
	if p.Name != "ann" || p.Age != 30 || !p.OK {
		t.Fatalf("%+v", p)
	}
}

func TestUnmarshalMapAny(t *testing.T) {
	in := []byte(`{"a":1,"b":"x","c":true,"d":null}`)
	var m map[string]any
	if err := zjson.Unmarshal(in, &m); err != nil {
		t.Fatal(err)
	}
	if m["a"].(float64) != 1 || m["b"].(string) != "x" || m["c"].(bool) != true || m["d"] != nil {
		t.Fatalf("%#v", m)
	}
}

func TestRoundTripVsEncodingJSON(t *testing.T) {
	src := nested{
		User: person{Name: "ann", Age: 42, OK: true},
		Tags: []string{"a", "b"},
		Meta: map[string]string{"k": "v"},
	}
	raw, err := zjson.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	var viaZ nested
	if err := zjson.Unmarshal(raw, &viaZ); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(src, viaZ) {
		t.Fatalf("zjson roundtrip\n got %#v\nwant %#v", viaZ, src)
	}
	var viaStd nested
	if err := json.Unmarshal(raw, &viaStd); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(src, viaStd) {
		t.Fatalf("std decode of zjson marshal\n got %#v\nwant %#v", viaStd, src)
	}
	stdRaw, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	var viaZ2 nested
	if err := zjson.Unmarshal(stdRaw, &viaZ2); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(src, viaZ2) {
		t.Fatalf("zjson decode of std marshal\n got %#v\nwant %#v", viaZ2, src)
	}
}

func TestOmitEmpty(t *testing.T) {
	p := person{Name: "x"}
	b, err := zjson.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"name":"x","age":0}` {
		t.Fatalf("%s", b)
	}
}

func TestMarshalSortedMap(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1}
	b, err := zjson.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"a":1,"b":2}` {
		t.Fatalf("%s", b)
	}
}

func TestValueForEach(t *testing.T) {
	doc, err := zjson.Parse([]byte(`{"a":1,"b":[2,3]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer doc.Release()
	root := doc.Root()
	keys := 0
	root.ForEachObject(func(k string, v zjson.Value) bool {
		keys++
		if k == "b" {
			n := 0
			v.ForEachArray(func(i int, e zjson.Value) bool {
				n++
				return true
			})
			if n != 2 {
				t.Fatalf("array len %d", n)
			}
		}
		return true
	})
	if keys != 2 {
		t.Fatalf("keys %d", keys)
	}
	v := root.GetKey("a")
	if n, ok := v.Float(); !ok || n != 1 {
		t.Fatalf("%v", v)
	}
}
