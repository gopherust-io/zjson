# zjson

High-performance JSON Path/DOM library for Go (MVP).

- Two-stage parse mindset: structural index (scalar or portable SIMD) + zero-copy tape
- `Parse` → `*Doc` with `sync.Pool`
- `Get` path API (gjson-like basics: dots, indexes, `#` length)
- `Value.Raw()` zero-copy (lifetime = Doc); `Value.String()` always copies
- Strict RFC 8259; JSONTestSuite + fuzz

Requires Go 1.27 (`GOTOOLCHAIN=go1.27.0`).

```bash
GOTOOLCHAIN=go1.27.0 go test ./...
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test ./...
GOTOOLCHAIN=go1.27.0 go test ./bench -bench=. -benchmem
```

```go
doc, err := zjson.Parse(data)
if err != nil { ... }
defer doc.Release()
name := doc.Get("user.name").String()
```
