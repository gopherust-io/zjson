package bench_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/bench"
	"github.com/gopherust-io/zjson/bench/pb"
	"github.com/gopherust-io/zjson/internal/codectest"
	"github.com/gopherust-io/zjson/internal/codecfast"
	"google.golang.org/protobuf/proto"
)

func mediumPB() *pb.MediumDoc {
	return &pb.MediumDoc{
		User: &pb.MediumUser{
			Id:    42,
			Name:  "ann",
			Email: "ann@example.com",
			Roles: []string{"admin", "user"},
			Meta: &pb.MediumMeta{
				Active: true,
				Score:  9.5,
			},
		},
		Items: []*pb.MediumItem{
			{Sku: "A1", Qty: 2, Price: 10.5},
			{Sku: "B2", Qty: 1, Price: 20},
			{Sku: "C3", Qty: 5, Price: 3.14},
		},
		Ok: true,
	}
}

func TestMediumJSONVsProtobufSize(t *testing.T) {
	pretty := bench.Medium
	var d codectest.MediumDoc
	if err := json.Unmarshal(pretty, &d); err != nil {
		t.Fatal(err)
	}
	compact, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := proto.Marshal(mediumPB())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("JSON pretty:  %d B", len(pretty))
	t.Logf("JSON compact: %d B", len(compact))
	t.Logf("protobuf:     %d B", len(wire))
	t.Logf("compact/pb:   %.2fx", float64(len(compact))/float64(len(wire)))
	t.Logf("pretty/pb:    %.2fx", float64(len(pretty))/float64(len(wire)))
	if len(wire) >= len(compact) {
		t.Fatalf("expected protobuf smaller than compact JSON: pb=%d json=%d", len(wire), len(compact))
	}
	// Round-trip sanity.
	var back pb.MediumDoc
	if err := proto.Unmarshal(wire, &back); err != nil {
		t.Fatal(err)
	}
	if back.GetUser().GetName() != "ann" || len(back.GetItems()) != 3 || !back.GetOk() {
		t.Fatalf("%+v", &back)
	}
}

func BenchmarkMedium_JSON_vs_Protobuf(b *testing.B) {
	jsonPretty := bench.Medium
	var d0 codectest.MediumDoc
	if err := json.Unmarshal(jsonPretty, &d0); err != nil {
		b.Fatal(err)
	}
	jsonCompact, err := json.Marshal(d0)
	if err != nil {
		b.Fatal(err)
	}
	pbWire, err := proto.Marshal(mediumPB())
	if err != nil {
		b.Fatal(err)
	}

	b.Logf("sizes: json_pretty=%d json_compact=%d protobuf=%d",
		len(jsonPretty), len(jsonCompact), len(pbWire))

	b.Run("zjson_codegen_pretty", func(b *testing.B) {
		b.SetBytes(int64(len(jsonPretty)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := d.UnmarshalZJSON(jsonPretty); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_codegen_compact", func(b *testing.B) {
		b.SetBytes(int64(len(jsonCompact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := d.UnmarshalZJSON(jsonCompact); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_codegen_compact_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(jsonCompact)))
		b.ReportAllocs()
		var d codectest.MediumDoc
		for i := 0; i < b.N; i++ {
			if err := d.UnmarshalZJSON(jsonCompact); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_codegen_compact_pool", func(b *testing.B) {
		b.SetBytes(int64(len(jsonCompact)))
		b.ReportAllocs()
		d0 := codectest.MediumDocFromZJSONPool()
		if err := d0.UnmarshalZJSON(jsonCompact); err != nil {
			b.Fatal(err)
		}
		d0.ReturnToZJSONPool()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			d := codectest.MediumDocFromZJSONPool()
			if err := d.UnmarshalZJSON(jsonCompact); err != nil {
				b.Fatal(err)
			}
			d.ReturnToZJSONPool()
		}
	})
	b.Run("zjson_trusted_lane", func(b *testing.B) {
		b.SetBytes(int64(len(jsonCompact)))
		b.ReportAllocs()
		d0 := codecfast.MediumDocFromZJSONPool()
		if err := d0.UnmarshalZJSON(jsonCompact); err != nil {
			b.Fatal(err)
		}
		d0.ReturnToZJSONPool()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			d := codecfast.MediumDocFromZJSONPool()
			if err := d.UnmarshalZJSON(jsonCompact); err != nil {
				b.Fatal(err)
			}
			d.ReturnToZJSONPool()
		}
	})
	b.Run("zjson_object_pretty", func(b *testing.B) {
		b.SetBytes(int64(len(jsonPretty)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var o zjson.Object
			if err := zjson.UnmarshalObject(jsonPretty, &o); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("protobuf_stock_unmarshal", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m pb.MediumDoc
			if err := proto.Unmarshal(pbWire, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_unmarshal", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m pb.MediumDoc
			if err := m.UnmarshalVT(pbWire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_unmarshal_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		var m pb.MediumDoc
		for i := 0; i < b.N; i++ {
			m.ResetVT()
			if err := m.UnmarshalVT(pbWire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_unmarshal_unsafe", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m pb.MediumDoc
			if err := m.UnmarshalVTUnsafe(pbWire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_unmarshal_unsafe_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		var m pb.MediumDoc
		for i := 0; i < b.N; i++ {
			m.ResetVT()
			if err := m.UnmarshalVTUnsafe(pbWire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_pool_unmarshal", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			m := pb.MediumDocFromVTPool()
			if err := m.UnmarshalVT(pbWire); err != nil {
				b.Fatal(err)
			}
			m.ReturnToVTPool()
		}
	})
	b.Run("vtprotobuf_pool_unmarshal_unsafe", func(b *testing.B) {
		b.SetBytes(int64(len(pbWire)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			m := pb.MediumDocFromVTPool()
			if err := m.UnmarshalVTUnsafe(pbWire); err != nil {
				b.Fatal(err)
			}
			m.ReturnToVTPool()
		}
	})
	b.Run("protobuf_stock_marshal", func(b *testing.B) {
		msg := mediumPB()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := proto.Marshal(msg); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vtprotobuf_marshal", func(b *testing.B) {
		msg := mediumPB()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := msg.MarshalVT(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_marshal_codegen", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := zjson.Marshal(d0); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func TestMediumProtobufWireStable(t *testing.T) {
	a, err := proto.Marshal(mediumPB())
	if err != nil {
		t.Fatal(err)
	}
	b, err := proto.Marshal(mediumPB())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("protobuf marshal not stable")
	}
}
