package zjson_test

import (
	"reflect"
	"testing"

	"github.com/gopherust-io/zjson"
)

var mediumObjectJSON = []byte(`{
  "user": {
    "id": 42,
    "name": "ann",
    "email": "ann@example.com",
    "roles": ["admin", "user"],
    "meta": {"active": true, "score": 9.5}
  },
  "items": [
    {"sku": "A1", "qty": 2, "price": 10.5},
    {"sku": "B2", "qty": 1, "price": 20},
    {"sku": "C3", "qty": 5, "price": 3.14}
  ],
  "ok": true
}`)

func TestObjectUnmarshalMedium(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 3 {
		t.Fatalf("len=%d", o.Len())
	}
	user, ok := o.Get("user")
	if !ok || user.Type() != zjson.TypeObject {
		t.Fatalf("user %#v", user)
	}
	uo, _ := user.Object()
	name, ok := uo.Get("name")
	if !ok {
		t.Fatal("name")
	}
	s, ok := name.String()
	if !ok || s != "ann" {
		t.Fatalf("%q", s)
	}
	items, ok := o.Get("items")
	if !ok {
		t.Fatal("items")
	}
	arr, ok := items.Array()
	if !ok || arr.Len() != 3 {
		t.Fatalf("items len")
	}
	el, _ := arr.At(0)
	io, _ := el.Object()
	sku, _ := io.Get("sku")
	ss, _ := sku.String()
	if ss != "A1" {
		t.Fatalf("%q", ss)
	}
}

func TestObjectMapParity(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := zjson.Unmarshal(mediumObjectJSON, &m); err != nil {
		t.Fatal(err)
	}
	got := o.Map()
	if !reflect.DeepEqual(got, m) {
		t.Fatalf("Map mismatch\ngot %#v\nwant %#v", got, m)
	}
}

func TestObjectCloneOwns(t *testing.T) {
	data := []byte(`{"a":"hi","n":1}`)
	var o zjson.Object
	if err := zjson.Unmarshal(data, &o); err != nil {
		t.Fatal(err)
	}
	c := o.Clone()
	data[6] = 'X' // corrupt aliased input ("hi" -> "Xi" if still aliased)
	v, _ := o.Get("a")
	s, _ := v.String()
	cs, _ := c.Get("a")
	css, _ := cs.String()
	if css != "hi" {
		t.Fatalf("clone want hi got %q (orig %q)", css, s)
	}
}

func TestObjectNullEmpty(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal([]byte(`null`), &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 0 {
		t.Fatal(o.Len())
	}
	if err := zjson.Unmarshal([]byte(`{}`), &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 0 {
		t.Fatal(o.Len())
	}
	b, err := zjson.Marshal(&o)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "{}" {
		t.Fatalf("%s", b)
	}
}

func TestObjectMarshalRoundTrip(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	b, err := zjson.Marshal(&o)
	if err != nil {
		t.Fatal(err)
	}
	var o2 zjson.Object
	if err := zjson.Unmarshal(b, &o2); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(o.Map(), o2.Map()) {
		t.Fatal("roundtrip map mismatch")
	}
}

func TestObjectRelease(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() == 0 {
		t.Fatal("expected content")
	}
	o.Release()
	if o.Len() != 0 {
		t.Fatalf("after Release len=%d", o.Len())
	}
	_, ok := o.Get("user")
	if ok {
		t.Fatal("Get after Release")
	}
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 3 {
		t.Fatalf("re-unmarshal after Release len=%d", o.Len())
	}
	o.Release()
}

func TestObjectReuseInPlace(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal([]byte(`{"a":1}`), &o); err != nil {
		t.Fatal(err)
	}
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 3 {
		t.Fatalf("len=%d", o.Len())
	}
	if _, ok := o.Get("a"); ok {
		t.Fatal("old key should be gone")
	}
	user, ok := o.Get("user")
	if !ok || user.Type() != zjson.TypeObject {
		t.Fatal("user")
	}
}

func TestObjectCloneIndependentOfRelease(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	c := o.Clone()
	o.Release()
	if c.Len() != 3 {
		t.Fatalf("clone len=%d after source Release", c.Len())
	}
	user, ok := c.Get("user")
	if !ok {
		t.Fatal("clone user")
	}
	uo, _ := user.Object()
	name, _ := uo.Get("name")
	s, _ := name.String()
	if s != "ann" {
		t.Fatalf("%q", s)
	}
	c.Release()
}

func TestObjectUnmarshalErrorNoLeak(t *testing.T) {
	var o zjson.Object
	if err := zjson.Unmarshal([]byte(`{`), &o); err == nil {
		t.Fatal("expected error")
	}
	if o.Len() != 0 {
		t.Fatalf("len=%d", o.Len())
	}
	// Must still be usable after a failed Unmarshal.
	if err := zjson.Unmarshal(mediumObjectJSON, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 3 {
		t.Fatalf("len=%d", o.Len())
	}
	o.Release()
}

func TestObjectUnmarshalObjectAllocs(t *testing.T) {
	n := testing.AllocsPerRun(200, func() {
		var o zjson.Object
		if err := zjson.UnmarshalObject(mediumObjectJSON, &o); err != nil {
			t.Fatal(err)
		}
		// Sink a scalar so Object stays stack-allocated (no copy of embedded index).
		sinkLen = o.Len()
	})
	if n != 0 {
		t.Fatalf("cold UnmarshalObject allocs=%.2f want 0", n)
	}

	var o zjson.Object
	n = testing.AllocsPerRun(200, func() {
		if err := zjson.UnmarshalObject(mediumObjectJSON, &o); err != nil {
			t.Fatal(err)
		}
		sinkLen = o.Len()
	})
	if n != 0 {
		t.Fatalf("reuse UnmarshalObject allocs=%.2f want 0", n)
	}
	o.Release()
}

func TestObjectOverflowGrows(t *testing.T) {
	// More than arenaCapObjEnt (24) keys forces heap growth off fixed storage.
	buf := []byte(`{`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, '"', 'k', byte('0'+i/10), byte('0'+i%10), '"', ':', '1')
	}
	buf = append(buf, '}')
	var o zjson.Object
	if err := zjson.UnmarshalObject(buf, &o); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 40 {
		t.Fatalf("len=%d", o.Len())
	}
	o.Release()
}

var sinkLen int
