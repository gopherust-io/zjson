package bench_test

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/bytedance/sonic"
	gojson "github.com/goccy/go-json"
	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/bench"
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
