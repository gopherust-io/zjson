# zjson benchmarks

Comparative benches against:

| Library | Path get | Validate | Unmarshal map |
|---|---|---|---|
| zjson | yes | Parse | — (MVP) |
| gjson | yes | — | — |
| fastjson | DOM get | Parse | — |
| sonic | Get | Valid | Unmarshal |
| json-iterator | Get | Valid | Unmarshal |
| goccy/go-json | — | Valid | Unmarshal |
| encoding/json | — | Valid | Unmarshal |
| encoding/json/v2 | — | — | Unmarshal |

## Run

```bash
cd bench
GOTOOLCHAIN=go1.27.0 go test -bench=. -benchmem -count=1
```

Crown Medium JSON vs protobuf / marshal reuse:

```bash
go test -bench='BenchmarkMedium_JSON_vs_Protobuf|BenchmarkMarshalStruct_Medium' -benchmem -count=5
```

See [REPORT.md](REPORT.md) for medians (trusted+pool decode, Append marshal reuse, vtproto).

With portable SIMD (affects zjson index package / future parse path):

```bash
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test -bench=. -benchmem -count=1
```

## Fairness

- Path get is not comparable to full `Unmarshal` into `map[string]any`.
- `zjson_dom` builds a full tape; `zjson_stream` / `zjson.Get` skip unused branches.
- sonic/jsoniter path APIs take path segments; gjson/zjson use dotted paths.
- Protobuf wire is denser than JSON; vtproto ns are not a JSON decode target.
