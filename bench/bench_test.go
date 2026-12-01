package bench_test

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/bytedance/sonic"
	gojson "github.com/goccy/go-json"
	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/bench"
	"github.com/gopherust-io/zjson/internal/codectest"
	jsoniter "github.com/json-iterator/go"
	"github.com/tidwall/gjson"
	"github.com/valyala/fastjson"
)

var jsoniterAPI = jsoniter.ConfigCompatibleWithStandardLibrary

func BenchmarkPathGet_Tiny(b *testing.B) {
	data := bench.Tiny
	path := "name"
	b.Run("zjson", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := zjson.Get(data, path)
			if !v.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("gjson", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := gjson.GetBytes(data, path)
			if !v.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			n, err := sonic.Get(data, path)
			if err != nil || !n.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("jsoniter", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := jsoniter.Get(data, path)
			if v.ValueType() == jsoniter.InvalidValue {
				b.Fatal("missing")
			}
		}
	})
}

func BenchmarkParseGet_Medium(b *testing.B) {
	data := bench.Medium
	path := "user.meta.score"
	b.Run("zjson_stream", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := zjson.Get(data, path)
			if !v.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("zjson_dom", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			doc, err := zjson.Parse(data)
			if err != nil {
				b.Fatal(err)
			}
			v := doc.Get(path)
			if !v.Exists() {
				doc.Release()
				b.Fatal("missing")
			}
			doc.Release()
		}
	})
	b.Run("gjson", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := gjson.GetBytes(data, path)
			if !v.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("fastjson", func(b *testing.B) {
		b.ReportAllocs()
		var p fastjson.Parser
		for i := 0; i < b.N; i++ {
			v, err := p.ParseBytes(data)
			if err != nil {
				b.Fatal(err)
			}
			if v.Get("user", "meta", "score") == nil {
				b.Fatal("missing")
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			n, err := sonic.Get(data, "user", "meta", "score")
			if err != nil || !n.Exists() {
				b.Fatal("missing")
			}
		}
	})
	b.Run("jsoniter", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v := jsoniter.Get(data, "user", "meta", "score")
			if v.ValueType() == jsoniter.InvalidValue {
				b.Fatal("missing")
			}
		}
	})
}

func BenchmarkValidate_Large(b *testing.B) {
	data := bench.Large
	b.Run("zjson_valid", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !zjson.Valid(data) {
				b.Fatal("invalid")
			}
		}
	})
	b.Run("zjson_valid_stage2", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !zjson.ValidStage2(data) {
				b.Fatal("invalid")
			}
		}
	})
	b.Run("zjson_parse", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			doc, err := zjson.Parse(data)
			if err != nil {
				b.Fatal(err)
			}
			doc.Release()
		}
	})
	b.Run("zjson_parse_stage2", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			doc, err := zjson.ParseStage2(data)
			if err != nil {
				b.Fatal(err)
			}
			doc.Release()
		}
	})
	b.Run("encoding_json_valid", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !json.Valid(data) {
				b.Fatal("invalid")
			}
		}
	})
	b.Run("fastjson", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		var p fastjson.Parser
		for i := 0; i < b.N; i++ {
			_, err := p.ParseBytes(data)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !sonic.Valid(data) {
				b.Fatal("invalid")
			}
		}
	})
	b.Run("goccy", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !gojson.Valid(data) {
				b.Fatal("invalid")
			}
		}
	})
	b.Run("jsoniter", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for i := 0; i < b.N; i++ {
			if !jsoniterAPI.Valid(data) {
				b.Fatal("invalid")
			}
		}
	})
}

func BenchmarkUnmarshalMap_Medium(b *testing.B) {
	data := bench.Medium
	b.Run("zjson", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := zjson.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_object", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var o zjson.Object
			// UnmarshalObject avoids any-boxing so Object stays stack-allocated.
			if err := zjson.UnmarshalObject(data, &o); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_object_reuse", func(b *testing.B) {
		b.ReportAllocs()
		var o zjson.Object
		for i := 0; i < b.N; i++ {
			if err := zjson.UnmarshalObject(data, &o); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := json.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json_v2", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := jsonv2.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := sonic.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("jsoniter", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := jsoniterAPI.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("goccy", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var m map[string]any
			if err := gojson.Unmarshal(data, &m); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkUnmarshalStruct_Medium(b *testing.B) {
	data := bench.Medium
	b.Run("zjson_codegen", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			// UnmarshalZJSON avoids any-boxing escape (+1 alloc via Unmarshal).
			if err := d.UnmarshalZJSON(data); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_reflect", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := zjson.UnmarshalReflect(data, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := json.Unmarshal(data, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var d codectest.MediumDoc
			if err := sonic.Unmarshal(data, &d); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkMarshalStruct_Medium(b *testing.B) {
	var d codectest.MediumDoc
	if err := json.Unmarshal(bench.Medium, &d); err != nil {
		b.Fatal(err)
	}
	b.Run("zjson_codegen", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := zjson.Marshal(d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_codegen_sized", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := d.MarshalZJSON(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("zjson_codegen_reuse", func(b *testing.B) {
		b.ReportAllocs()
		buf := make([]byte, 0, d.SizeZJSON())
		for i := 0; i < b.N; i++ {
			var err error
			buf, err = d.AppendMarshalZJSON(buf[:0])
			if err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding_json", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := json.Marshal(d); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("sonic", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := sonic.Marshal(d); err != nil {
				b.Fatal(err)
			}
		}
	})
}
