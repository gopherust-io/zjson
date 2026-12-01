# zjson

[![ci](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml/badge.svg)](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gopherust-io/zjson.svg)](https://pkg.go.dev/github.com/gopherust-io/zjson)

**High-performance JSON for Go** — codegen struct codecs with **0-alloc** warm paths, zero-copy Path/DOM, and a typed `Object` tree without `map[string]any`.

```bash
go get github.com/gopherust-io/zjson@v0.1.0
```

Requires Go 1.27 (`GOTOOLCHAIN=go1.27.0`).

## Why zjson

| | |
|---|---|
| **Trusted lane decode** | ~**135 ns**/op, **0 B**, **0 allocs** on Medium compact JSON |
| **Strict reuse / pool** | ~**195–205 ns**, still **0 alloc** |
| **Encode reuse** | `AppendMarshalZJSON` ~**143 ns**, **0 alloc** |
| **Valid (Large)** | ~**0.78×** sonic wall time, **0 alloc** |
| **Path Get** | Competitive with gjson, **0 alloc** |
| **Object DOM** | Medium-shaped docs → **0 heap alloc** (offset arena) |

Numbers: Apple M4 Pro, `darwin/arm64`, Go 1.27, medians — full tables in [`bench/REPORT.md`](bench/REPORT.md).

## Features

- **Codegen codecs** (`zjson-gen`) — `UnmarshalZJSON` / `AppendMarshalZJSON` / `SizeZJSON` / `ResetZJSON` / optional `sync.Pool`
- **Trusted lane** — `-trusted -rejectunknown -ordered -nows -pool` for internal compact JSON (fastest path)
- **Strict by default** — UTF-8 / controls / unescape; RFC 8259; JSONTestSuite + fuzz
- **Zero-copy strings** — `AliasString` / tape `Value.Raw` (lifetime = input / `Doc`)
- **Path API** — gjson-like `doc.Get("user.name")` without building unused subtrees
- **`Object` / `Array` / `Node`** — typed DOM, no `interface{}` boxing; prefer over `map[string]any`
- **Streaming** — `NewDecoder` / `NewEncoder` (NDJSON, `Token` / `More`)
- **Valid** — fast structural validate; optional SIMD via `GOEXPERIMENT=simd` (stage2 paths)
- **Reflect fallback** — or `-strict` / `-tags zjson_noreflect` to ban it

## Performance (Medium document)

Compact Medium (~237 B JSON). Lower is better.

### Decode

| Lane | ns/op | B/op | allocs |
|---:|---:|---:|---:|
| **zjson trusted lane** | **135** | **0** | **0** |
| zjson strict pool | 205 | 0 | 0 |
| zjson strict reuse | 195 | 0 | 0 |
| zjson cold (append growth) | 262 | 272 | 5 |
| zjson `Object` (pretty) | 370 | 0 | 0 |
| encoding/json (struct, prior) | ~1400 | — | — |
| sonic struct (cold, prior) | ~687 | — | — |

Trusted lane ≈ **~1.75 GB/s** on this corpus (`SetBytes`).

### Encode

| Lane | ns/op | B/op | allocs |
|---:|---:|---:|---:|
| **zjson Append reuse** | **143** | **0** | **0** |
| zjson `MarshalZJSON` | 284 | 240 | 1 |
| zjson `Marshal(any)` | ~210 | 624 | 2 |

### vs protobuf (different wire)

Same Medium *shape*; protobuf ~105 B binary vs JSON text. **Not a fair ns race** — shown for context only.

| Lane | ns/op | allocs | wire |
|---:|---:|---:|---|
| zjson trusted lane | 135 | 0 | JSON |
| vtprotobuf unsafe+reuse | 73 | 0 | protobuf |

Use **JSON + zjson** on the edge; **protobuf** for internal RPC if you need that ceiling.

Reproduce:

```bash
cd bench
go test -bench='BenchmarkMedium_JSON_vs_Protobuf|BenchmarkMarshalStruct_Medium' -benchmem -count=5
```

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
# GOEXPERIMENT=simd only affects ValidStage2 / ParseStage2 (not Valid, Parse, or codegen).
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test ./...
GOTOOLCHAIN=go1.27.0 go test ./bench -bench=. -benchmem
```

## License

MIT — see [LICENSE](LICENSE).
