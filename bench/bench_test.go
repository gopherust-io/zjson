package bench_test

import (
	"encoding/json"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/bench"
	"github.com/tidwall/gjson"
	"github.com/valyala/fastjson"
)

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
}

func BenchmarkValidate_Large(b *testing.B) {
	data := bench.Large
	b.Run("zjson", func(b *testing.B) {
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
}
