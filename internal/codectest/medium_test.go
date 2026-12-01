package codectest_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/codectest"
)

var mediumJSON = []byte(`{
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

func TestMediumDocCodegen(t *testing.T) {
	var d codectest.MediumDoc
	if err := zjson.Unmarshal(mediumJSON, &d); err != nil {
		t.Fatal(err)
	}
	if d.User.Name != "ann" || d.User.Meta.Score != 9.5 || len(d.Items) != 3 || !d.OK {
		t.Fatalf("%+v", d)
	}
	b, err := zjson.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var d2 codectest.MediumDoc
	if err := zjson.Unmarshal(b, &d2); err != nil {
		t.Fatal(err)
	}
	if d2.User.Email != d.User.Email || len(d2.Items) != 3 {
		t.Fatalf("%+v", d2)
	}
}

func TestMediumDocUnmarshalAllocs(t *testing.T) {
	// Bare cold may allocate via append growth (no eager make). Zero-alloc
	// cold is pre-sized slices or FromZJSONPool (see tests below).
	// zjson.Unmarshal(any) adds +1 escape across packages.
	n := testing.AllocsPerRun(200, func() {
		var d codectest.MediumDoc
		if err := zjson.Unmarshal(mediumJSON, &d); err != nil {
			t.Fatal(err)
		}
		sinkMediumOK = d.OK
		sinkMediumItems = len(d.Items)
	})
	if n > 8 {
		t.Fatalf("cold Unmarshal(any) MediumDoc allocs=%.2f want ≤8", n)
	}
}

func TestMediumDocPresizedColdAllocs(t *testing.T) {
	// Backing allocated outside the measured region (caller-owned buffers).
	items := make([]codectest.MediumItem, 0, 4)
	roles := make([]string, 0, 4)
	n := testing.AllocsPerRun(200, func() {
		d := codectest.MediumDoc{
			User:  codectest.MediumUser{Roles: roles},
			Items: items,
		}
		if err := d.UnmarshalZJSON(mediumJSON); err != nil {
			t.Fatal(err)
		}
		items = d.Items[:0]
		roles = d.User.Roles[:0]
		sinkMediumOK = d.OK
		sinkMediumItems = len(d.Items)
	})
	if n != 0 {
		t.Fatalf("pre-sized cold UnmarshalZJSON allocs=%.2f want 0", n)
	}
}

func TestMediumDocPoolWarmAllocs(t *testing.T) {
	d0 := codectest.MediumDocFromZJSONPool()
	if err := d0.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	d0.ReturnToZJSONPool()

	n := testing.AllocsPerRun(200, func() {
		d := codectest.MediumDocFromZJSONPool()
		if err := d.UnmarshalZJSON(mediumJSON); err != nil {
			t.Fatal(err)
		}
		sinkMediumOK = d.OK
		sinkMediumItems = len(d.Items)
		d.ReturnToZJSONPool()
	})
	if n != 0 {
		t.Fatalf("pool warm UnmarshalZJSON allocs=%.2f want 0", n)
	}
}

func TestMediumDocNilUnmarshaler(t *testing.T) {
	var p *codectest.MediumDoc
	err := zjson.Unmarshal(mediumJSON, p)
	if err == nil {
		t.Fatal("expected error for nil *MediumDoc")
	}
}

func TestMediumDocWarmReuseAllocs(t *testing.T) {
	var d codectest.MediumDoc
	if err := d.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	n := testing.AllocsPerRun(200, func() {
		if err := d.UnmarshalZJSON(mediumJSON); err != nil {
			t.Fatal(err)
		}
		sinkMediumOK = d.OK
		sinkMediumItems = len(d.Items)
	})
	if n != 0 {
		t.Fatalf("warm UnmarshalZJSON MediumDoc allocs=%.2f want 0", n)
	}
}

func TestMediumDocReplaceSemantics(t *testing.T) {
	var d codectest.MediumDoc
	if err := d.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	if err := d.UnmarshalZJSON([]byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	if !d.OK {
		t.Fatal("ok want true")
	}
	if d.User.Name != "" || d.User.ID != 0 || len(d.Items) != 0 || len(d.User.Roles) != 0 {
		t.Fatalf("stale fields after partial unmarshal: %+v", d)
	}
}

func TestMediumDocSizeZJSON(t *testing.T) {
	var d codectest.MediumDoc
	if err := d.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	b, err := d.AppendMarshalZJSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.SizeZJSON(); got != len(b) {
		t.Fatalf("SizeZJSON=%d want %d (%s)", got, len(b), b)
	}
}

func TestMediumDocMarshalZJSONAllocs(t *testing.T) {
	var d codectest.MediumDoc
	if err := d.UnmarshalZJSON(mediumJSON); err != nil {
		t.Fatal(err)
	}
	n := testing.AllocsPerRun(200, func() {
		b, err := d.MarshalZJSON()
		if err != nil {
			t.Fatal(err)
		}
		sinkMarshalLen = len(b)
	})
	if n != 1 {
		t.Fatalf("MarshalZJSON allocs=%.2f want 1", n)
	}

	buf := make([]byte, 0, d.SizeZJSON())
	n = testing.AllocsPerRun(200, func() {
		var err error
		buf, err = d.AppendMarshalZJSON(buf[:0])
		if err != nil {
			t.Fatal(err)
		}
		sinkMarshalLen = len(buf)
	})
	if n != 0 {
		t.Fatalf("AppendMarshalZJSON reuse allocs=%.2f want 0", n)
	}
}

func TestMediumDocRejectsBadString(t *testing.T) {
	var d codectest.MediumDoc
	if err := d.UnmarshalZJSON([]byte(`{"user":{"name":"a` + "\n" + `b"}}`)); err == nil {
		t.Fatal("expected error for raw control in string")
	}
	if err := d.UnmarshalZJSON([]byte(`{"user":{"name":"\x"}}`)); err == nil {
		t.Fatal("expected error for bad escape")
	}
}

var (
	sinkMediumOK    bool
	sinkMediumItems int
	sinkMarshalLen  int
)
