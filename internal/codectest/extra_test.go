package codectest_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codectest"
)

func TestPtrDocCodegen(t *testing.T) {
	in := []byte(`{"name":"ann","count":3,"flag":true,"meta":{"active":true,"score":1.5},"items":[{"sku":"A","qty":1,"price":2},null]}`)
	var d codectest.PtrDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Name == nil || *d.Name != "ann" || d.Count == nil || *d.Count != 3 || d.Flag == nil || !*d.Flag {
		t.Fatalf("scalars %+v", d)
	}
	if d.Meta == nil || !d.Meta.Active || d.Meta.Score != 1.5 {
		t.Fatalf("meta %+v", d.Meta)
	}
	if len(d.Items) != 2 || d.Items[0] == nil || d.Items[0].SKU != "A" || d.Items[1] != nil {
		t.Fatalf("items %+v", d.Items)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.PtrDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if d2.Name == nil || *d2.Name != "ann" || len(d2.Items) != 2 || d2.Items[1] != nil {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestPtrDocNull(t *testing.T) {
	in := []byte(`{"name":null,"count":null,"flag":null,"meta":null,"items":null}`)
	var d codectest.PtrDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Name != nil || d.Count != nil || d.Flag != nil || d.Meta != nil {
		t.Fatalf("want nils %+v", d)
	}
}

func TestMapDocCodegen(t *testing.T) {
	in := []byte(`{"labels":{"a":"x","b":"y"},"scores":{"a":1.5},"flags":{"on":true},"counts":{"n":2},"metas":{"m":{"active":false,"score":9}}}`)
	var d codectest.MapDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Labels["a"] != "x" || d.Scores["a"] != 1.5 || !d.Flags["on"] || d.Counts["n"] != 2 {
		t.Fatalf("%+v", d)
	}
	if d.Metas["m"].Score != 9 || d.Metas["m"].Active {
		t.Fatalf("metas %+v", d.Metas)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.MapDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if d2.Labels["b"] != "y" || d2.Counts["n"] != 2 {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestMapDocNullEmpty(t *testing.T) {
	in := []byte(`{"labels":null,"scores":{},"flags":null,"counts":{},"metas":null}`)
	var d codectest.MapDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Labels != nil || d.Flags != nil || d.Metas != nil {
		t.Fatalf("nil maps %+v", d)
	}
	if d.Scores == nil || len(d.Scores) != 0 || d.Counts == nil || len(d.Counts) != 0 {
		t.Fatalf("empty maps %+v", d)
	}
}

func TestExtraDocCodegen(t *testing.T) {
	in := []byte(`{"when":"2020-01-02T03:04:05Z","when_ptr":"2021-02-03T04:05:06Z","raw":{"x":1},"raw_ptr":[1,2],"extra":{"a":"b","n":3,"ok":true}}`)
	var d codectest.ExtraDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	wantWhen, _ := time.Parse(time.RFC3339, "2020-01-02T03:04:05Z")
	if !d.When.Equal(wantWhen) {
		t.Fatalf("when %v", d.When)
	}
	if d.WhenPtr == nil || !d.WhenPtr.Equal(time.Date(2021, 2, 3, 4, 5, 6, 0, time.UTC)) {
		t.Fatalf("when_ptr %v", d.WhenPtr)
	}
	if !bytes.Equal(d.Raw, []byte(`{"x":1}`)) {
		t.Fatalf("raw %s", d.Raw)
	}
	if d.RawPtr == nil || !bytes.Equal(*d.RawPtr, []byte(`[1,2]`)) {
		t.Fatalf("raw_ptr %v", d.RawPtr)
	}
	if d.Extra["a"] != "b" || d.Extra["n"] != 3.0 || d.Extra["ok"] != true {
		t.Fatalf("extra %+v", d.Extra)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.ExtraDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if !d2.When.Equal(wantWhen) || d2.Extra["a"] != "b" {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestExtraDocNulls(t *testing.T) {
	in := []byte(`{"when":"0001-01-01T00:00:00Z","when_ptr":null,"raw":null,"raw_ptr":null,"extra":null}`)
	var d codectest.ExtraDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.WhenPtr != nil || d.Raw != nil || d.RawPtr != nil || d.Extra != nil {
		t.Fatalf("want nils %+v", d)
	}
}

func TestSliceMapDocCodegen(t *testing.T) {
	in := []byte(`{"bools":[true,false],"ints":[1,2],"int64s":[3],"floats":[1.5],"labels":{"a":"x"},"extra":{"n":9},"metas":{"m":{"active":true,"score":2}}}`)
	var d codectest.SliceMapDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Bools) != 2 || !d.Bools[0] || d.Bools[1] || len(d.Ints) != 2 || d.Ints[0] != 1 {
		t.Fatalf("slices %+v", d)
	}
	if d.Int64s[0] != 3 || d.Floats[0] != 1.5 {
		t.Fatalf("nums %+v", d)
	}
	if d.Labels == nil || (*d.Labels)["a"] != "x" || d.Extra == nil || (*d.Extra)["n"] != 9.0 {
		t.Fatalf("maps %+v", d)
	}
	if d.Metas == nil || !(*d.Metas)["m"].Active {
		t.Fatalf("metas %+v", d.Metas)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.SliceMapDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if d2.Ints[1] != 2 || (*d2.Labels)["a"] != "x" {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestSliceMapDocNulls(t *testing.T) {
	in := []byte(`{"bools":null,"ints":null,"int64s":[],"floats":null,"labels":null,"extra":null,"metas":null}`)
	var d codectest.SliceMapDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Bools != nil || d.Ints != nil || d.Floats != nil || d.Labels != nil || d.Extra != nil || d.Metas != nil {
		t.Fatalf("want nils %+v", d)
	}
	if d.Int64s == nil || len(d.Int64s) != 0 {
		t.Fatalf("empty int64s %+v", d.Int64s)
	}
}

func TestDeepSliceDocCodegen(t *testing.T) {
	in := []byte(`{"uints":[1,2],"uint64s":[3],"pnames":["a",null],"pflags":[true,null],"pints":[4,null],"grid":[[1,2],[3]],"names":[["x"],null,[]]}`)
	var d codectest.DeepSliceDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Uints) != 2 || d.Uints[0] != 1 || d.Uint64s[0] != 3 {
		t.Fatalf("uints %+v", d)
	}
	if d.PNames[0] == nil || *d.PNames[0] != "a" || d.PNames[1] != nil {
		t.Fatalf("pnames %+v", d.PNames)
	}
	if d.PFlags[0] == nil || !*d.PFlags[0] || d.PFlags[1] != nil {
		t.Fatalf("pflags %+v", d.PFlags)
	}
	if d.PInts[0] == nil || *d.PInts[0] != 4 || d.PInts[1] != nil {
		t.Fatalf("pints %+v", d.PInts)
	}
	if len(d.Grid) != 2 || d.Grid[0][1] != 2 || d.Grid[1][0] != 3 {
		t.Fatalf("grid %+v", d.Grid)
	}
	if d.Names[0][0] != "x" || d.Names[1] != nil || d.Names[2] == nil || len(d.Names[2]) != 0 {
		t.Fatalf("names %+v", d.Names)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.DeepSliceDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if d2.Uints[1] != 2 || d2.Names[1] != nil {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestDeepSliceDocNulls(t *testing.T) {
	in := []byte(`{"uints":null,"uint64s":null,"pnames":null,"pflags":null,"pints":null,"grid":null,"names":null}`)
	var d codectest.DeepSliceDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Uints != nil || d.PNames != nil || d.Grid != nil || d.Names != nil {
		t.Fatalf("want nils %+v", d)
	}
}

func TestBytesStructDocCodegen(t *testing.T) {
	in := []byte(`{"blob":"hi","u16":[1,2],"u32":[3],"meta_grid":[[{"active":true,"score":1}],null],"item_grid":[[{"sku":"A","qty":1,"price":2},null],[]]}`)
	var d codectest.BytesStructDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if string(d.Blob) != "hi" || d.U16[0] != 1 || d.U32[0] != 3 {
		t.Fatalf("scalars %+v", d)
	}
	if len(d.MetaGrid) != 2 || !d.MetaGrid[0][0].Active || d.MetaGrid[1] != nil {
		t.Fatalf("meta_grid %+v", d.MetaGrid)
	}
	if d.ItemGrid[0][0] == nil || d.ItemGrid[0][0].SKU != "A" || d.ItemGrid[0][1] != nil {
		t.Fatalf("item_grid %+v", d.ItemGrid)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.BytesStructDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if string(d2.Blob) != "hi" || d2.U16[1] != 2 {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestBytesStructDocBytesArray(t *testing.T) {
	in := []byte(`{"blob":[104,105],"u16":null,"u32":null,"meta_grid":null,"item_grid":null}`)
	var d codectest.BytesStructDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if string(d.Blob) != "hi" {
		t.Fatalf("blob from array %q", d.Blob)
	}
}

func TestObjectDocCodegen(t *testing.T) {
	in := []byte(`{"meta":{"active":true,"score":1.5},"extra":{"sku":"A","qty":1},"skip":{}}`)
	var d codectest.ObjectDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Meta.Len() != 2 {
		t.Fatalf("meta len=%d", d.Meta.Len())
	}
	active, ok := d.Meta.Get("active")
	if !ok || active.Type() != zjson.TypeBool {
		t.Fatalf("meta.active %#v", active)
	}
	b, _ := active.Bool()
	if !b {
		t.Fatalf("meta.active want true")
	}
	score, ok := d.Meta.Get("score")
	if !ok {
		t.Fatal("meta.score")
	}
	f, _ := score.Float()
	if f != 1.5 {
		t.Fatalf("meta.score %v", f)
	}
	if d.Extra == nil || d.Extra.Len() != 2 {
		t.Fatalf("extra %+v", d.Extra)
	}
	sku, _ := d.Extra.Get("sku")
	ss, _ := sku.String()
	if ss != "A" {
		t.Fatalf("extra.sku %q", ss)
	}
	if d.Skip.Len() != 0 {
		t.Fatalf("skip want empty got %d", d.Skip.Len())
	}
	out, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte(`"skip"`)) {
		t.Fatalf("omitempty skip should be omitted: %s", out)
	}
	var d2 codectest.ObjectDoc
	if err := zjson.Unmarshal(out, &d2); err != nil {
		t.Fatal(err)
	}
	active2, _ := d2.Meta.Get("active")
	b2, _ := active2.Bool()
	if !b2 || d2.Extra == nil {
		t.Fatalf("roundtrip %+v", d2)
	}
}

func TestObjectDocNullExtra(t *testing.T) {
	in := []byte(`{"meta":{"x":1},"extra":null}`)
	var d codectest.ObjectDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Extra != nil {
		t.Fatalf("extra want nil got %+v", d.Extra)
	}
	if d.Meta.Len() != 1 {
		t.Fatalf("meta %+v", d.Meta)
	}
}

func TestObjectDocNullMeta(t *testing.T) {
	in := []byte(`{"meta":null,"extra":{"a":1}}`)
	var d codectest.ObjectDoc
	if err := zjson.Unmarshal(in, &d); err != nil {
		t.Fatal(err)
	}
	if d.Meta.Len() != 0 {
		t.Fatalf("meta after null want empty got %d", d.Meta.Len())
	}
	if d.Extra == nil || d.Extra.Len() != 1 {
		t.Fatalf("extra %+v", d.Extra)
	}
}
