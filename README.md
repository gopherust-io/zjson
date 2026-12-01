# zjson

[![ci](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml/badge.svg)](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gopherust-io/zjson.svg)](https://pkg.go.dev/github.com/gopherust-io/zjson)

**High-performance JSON for Go** — codegen struct codecs with **0-alloc** warm paths, zero-copy Path/DOM, and a typed `Object` tree without `map[string]any`.

```bash
go get github.com/gopherust-io/zjson@v0.1.0
```

Requires Go 1.27 (`GOTOOLCHAIN=go1.27.0`).

## Features

- **Codegen codecs** (`zjson-gen`) — `UnmarshalZJSON` / `AppendMarshalZJSON` / `SizeZJSON` / `ResetZJSON` / optional `sync.Pool`
- **Trusted lane** — `-trusted -rejectunknown -ordered -nows -pool` for internal compact JSON (fastest path)
- **Strict by default** — UTF-8 / controls / unescape; RFC 8259; JSONTestSuite + fuzz
- **Zero-copy strings** — `AliasString` / tape `Value.Raw` (lifetime = input / `Doc`)
- **Path API** — gjson-like `doc.Get("user.name")`
- **`Object` / `Array` / `Node`** — typed DOM, no `interface{}` boxing
- **Streaming** — `NewDecoder` / `NewEncoder` (NDJSON, `Token` / `More`)
- **Valid** — fast structural validate; optional SIMD via `GOEXPERIMENT=simd` (stage2 paths)
- **Reflect fallback** — or `-strict` / `-tags zjson_noreflect` to ban it

## Benchmarks

Same **compact Medium** JSON (~237 B), struct decode/encode.  
Apple M4 Pro, `darwin/arm64`, Go 1.27.0, `benchtime=400ms`, **medians of 5**.  
Source: `go test ./bench -bench=BenchmarkMedium_JSON_libs|BenchmarkMarshalStruct_Medium -benchmem -count=5`.

### Unmarshal (struct)

| Library / lane | ns/op | B/op | allocs |
|---|---:|---:|---:|
| **zjson trusted lane** (pool) | **138** | **0** | **0** |
| zjson strict reuse | 202 | 0 | 0 |
| zjson strict pool | 205 | 0 | 0 |
| zjson strict cold | 263 | 272 | 5 |
| goccy/go-json cold | 377 | 608 | 9 |
| json-iterator cold | 503 | 421 | 13 |
| sonic reuse | 528 | ~410 | 3 |
| sonic cold | 589 | ~750 | 8 |
| encoding/json reuse | 1119 | 0 | 0 |
| encoding/json cold | 1232 | 384 | 6 |

Trusted lane is ~**4.3×** sonic cold and ~**8.9×** `encoding/json` cold on this corpus (ns ratio).

### Marshal (struct)

| Library / lane | ns/op | B/op | allocs |
|---|---:|---:|---:|
| **zjson Append reuse** | **131** | **0** | **0** |
| zjson `Marshal(any)` | 208 | 624 | 2 |
| zjson `MarshalZJSON` | 286 | 240 | 1 |
| sonic | 624 | ~374 | 3 |
| encoding/json | 681 | 464 | 3 |

### Valid (Large document)

| Library | ns/op | MB/s | allocs |
|---|---:|---:|---:|
| encoding/json | 46382 | ~1384 | 0 |
| **zjson** | **52539** | **~1222** | **0** |
| sonic | 55871 | ~1149 | 0 |

On this machine `encoding/json.Valid` wins throughput; zjson still beats sonic Valid. Full notes: [`bench/REPORT.md`](bench/REPORT.md).

## Quick start

### Path / DOM

```go
doc, err := zjson.Parse(data)
if err != nil { ... }
defer doc.Release()
name := doc.Get("user.name").String()
```

### Codegen codecs

```go
//go:generate go run github.com/gopherust-io/zjson/cmd/zjson-gen -all -package . -outfile zz_generated_zjson.go
// optional: -strict  -pool  -trusted  -rejectunknown  -ordered  -nows
```

| Flag | Effect |
|---|---|
| *(default)* | Strict `ScanString` (UTF-8 / controls / unescape) |
| `-pool` | `TypeFromZJSONPool` / `ReturnToZJSONPool` on roots |
| `-trusted` | `SkipStringFast` + `AliasString` (no UTF-8/control/unescape) |
| `-rejectunknown` | unknown object keys → `ErrUnknownField` |
| `-ordered` | forward-only keys in struct field order (may omit; no backwards) |
| `-nows` | no whitespace skipping (compact JSON only) |
| `-strict` | Fail if any field needs `UnmarshalReflect` |

**Trusted lane** (fastest decode for trusted compact JSON):

```text
zjson-gen -all -pool -trusted -rejectunknown -ordered -nows -package . -outfile zz_generated_zjson.go
```

**Decode (0 alloc after warmup):**

```go
var d MyDoc
_ = d.UnmarshalZJSON(data) // ResetZJSON + decode; warm reuse keeps slice caps

d := MyDocFromZJSONPool()
_ = d.UnmarshalZJSON(data)
d.ReturnToZJSONPool()
```

**Encode:**

```go
b, err := d.MarshalZJSON() // make(0, SizeZJSON()) — cold 1 alloc

buf := make([]byte, 0, d.SizeZJSON())
buf, err = d.AppendMarshalZJSON(buf[:0]) // warm 0 alloc
```

Use `-trusted` / `-nows` only for trusted compact inputs (e.g. internal services). Keep a strict generate for untrusted JSON.

## Develop

```bash
GOTOOLCHAIN=go1.27.0 go test ./...
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test ./...
cd bench && go test -bench=BenchmarkMedium_JSON_libs -benchmem -count=5
```

## License

MIT — see [LICENSE](LICENSE).
