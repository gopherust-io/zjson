package bench_test

import (
	"encoding/json"
	"testing"

	"github.com/bytedance/sonic"
	gojson "github.com/goccy/go-json"
	"github.com/gopherust-io/zjson/bench"
	"github.com/gopherust-io/zjson/internal/codectest"
	"github.com/gopherust-io/zjson/internal/codecfast"
)

// BenchmarkMedium_JSON_libs compares JSON libraries on the same compact Medium payload.
func BenchmarkMedium_JSON_libs(b *testing.B) {
	var d0 codectest.MediumDoc
	if err := json.Unmarshal(bench.Medium, &d0); err != nil {
		b.Fatal(err)
	}
	compact, err := json.Marshal(d0)
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("compact_json_bytes=%d", len(compact))

	b.Run("zjson_trusted_lane", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		w := codecfast.MediumDocFromZJSONPool()
		if err := w.UnmarshalZJSON(compact); err != nil {
			b.Fatal(err)
		}
		w.ReturnToZJSONPool()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			d := codecfast.MediumDocFromZJSONPool()
			if err := d.UnmarshalZJSON(compact); err != nil {
				b.Fatal(err)
			}
			d.ReturnToZJSONPool()
		}
	})
	b.Run("zjson_strict_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		var d codectest.MediumDoc
		for i := 0; i < b.N; i++ {
			if err := d.UnmarshalZJSON(compact); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_strict_pool", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		w := codectest.MediumDocFromZJSONPool()
		if err := w.UnmarshalZJSON(compact); err != nil {
			b.Fatal(err)
		}
		w.ReturnToZJSONPool()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			d := codectest.MediumDocFromZJSONPool()
			if err := d.UnmarshalZJSON(compact); err != nil {
				b.Fatal(err)
			}
			d.ReturnToZJSONPool()
		}
	})
	b.Run("zjson_strict_cold", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := d.UnmarshalZJSON(compact); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		var d codectest.MediumDoc
		for i := 0; i < b.N; i++ {
			if err := sonic.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic_cold", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := sonic.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json_reuse", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		var d codectest.MediumDoc
		for i := 0; i < b.N; i++ {
			if err := json.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json_cold", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := json.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("jsoniter_cold", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := jsoniterAPI.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("goccy_cold", func(b *testing.B) {
		b.SetBytes(int64(len(compact)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := gojson.Unmarshal(compact, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
}
