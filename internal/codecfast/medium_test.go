package codecfast_test

import (
	"errors"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codecfast"
)

// Compact only: codecs are generated with -nows (trusted lane).
var mediumJSON = []byte(`{"user":{"id":42,"name":"ann","email":"ann@example.com","roles":["admin","user"],"meta":{"active":true,"score":9.5}},"items":[{"sku":"A1","qty":2,"price":10.5},{"sku":"B2","qty":1,"price":20},{"sku":"C3","qty":5,"price":3.14}],"ok":true}`)

func TestMediumDocTrustedPoolWarmAllocs(t *testing.T) {
	d0 := codecfast.MediumDocFromZJSONPool()
	if err := d0.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	d0.ReturnToZJSONPool()

	n := testing.AllocsPerRun(200, func() {
		d := codecfast.MediumDocFromZJSONPool()
		if err := d.UnmarshalZJSON(mediumJSON); err != nil {
			t.Fatal(err)
		}
		sinkOK = d.OK
		sinkItems = len(d.Items)
		d.ReturnToZJSONPool()
	})
	if n != 0 {
		t.Fatalf("trusted pool warm allocs=%.2f want 0", n)
	}
}

func TestMediumDocTrustedRoundtrip(t *testing.T) {
	var d codecfast.MediumDoc
	if err := d.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	if d.User.Name != "ann" || len(d.Items) != 3 || !d.OK {
		t.Fatalf("%+v", d)
	}
}

func TestMediumDocNoWSRejectsPretty(t *testing.T) {
	var d codecfast.MediumDoc
	err := d.UnmarshalZJSON([]byte("{\n\"ok\":true}"))
	if err == nil {
		t.Fatal("pretty JSON must fail under -nows")
	}
}

func TestMediumDocRejectUnknown(t *testing.T) {
	var d codecfast.MediumDoc
	err := d.UnmarshalZJSON([]byte(`{"ok":true,"nope":1}`))
	if !errors.Is(err, zjson.ErrUnknownField) {
		t.Fatalf("err=%v want ErrUnknownField", err)
	}
}

func TestMediumDocOrderedOutOfOrder(t *testing.T) {
	// -ordered is forward-only: earlier key after a later one → unknown.
	var d codecfast.MediumDoc
	err := d.UnmarshalZJSON([]byte(`{"ok":true,"user":{"id":1,"name":"x","email":"","roles":[],"meta":{"active":false,"score":0}}}`))
	if !errors.Is(err, zjson.ErrUnknownField) {
		t.Fatalf("err=%v want ErrUnknownField (ok before user)", err)
	}
}

func TestMediumDocOrderedSkipField(t *testing.T) {
	var d codecfast.MediumDoc
	if err := d.UnmarshalZJSON([]byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	if !d.OK {
		t.Fatal("ok not set")
	}
}

var (
	sinkOK    bool
	sinkItems int
)
