# zjson

[![ci](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml/badge.svg)](https://github.com/gopherust-io/zjson/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gopherust-io/zjson.svg)](https://pkg.go.dev/github.com/gopherust-io/zjson)

High-performance JSON for Go: Path/DOM, `Object` DOM, and codegen struct codecs.

- Codegen: `UnmarshalZJSON` / `AppendMarshalZJSON` / `SizeZJSON` / optional pool (0 alloc warm paths)
- **Trusted lane** (internal/compact JSON): `-trusted -rejectunknown -ordered -nows -pool`
- Path/`Doc` tape, `Object` offset DOM, Valid / streaming Decoder–Encoder
- Strict RFC 8259 by default; JSONTestSuite + fuzz

Requires Go 1.27 (`GOTOOLCHAIN=go1.27.0`).

```bash
go get github.com/gopherust-io/zjson@v0.1.0

GOTOOLCHAIN=go1.27.0 go test ./...
# GOEXPERIMENT=simd only affects ValidStage2 / ParseStage2 (not Valid, Parse, or codegen).
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test ./...
GOTOOLCHAIN=go1.27.0 go test ./bench -bench=. -benchmem
```

Scoreboard and protobuf comparison (different wire — not a JSON ns target): [`bench/REPORT.md`](bench/REPORT.md).

## Path / DOM

```go
doc, err := zjson.Parse(data)
if err != nil { ... }
defer doc.Release()
name := doc.Get("user.name").String()
```

## Codegen codecs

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

**Decode (0 alloc after warmup):** reuse one value, or pool:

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
