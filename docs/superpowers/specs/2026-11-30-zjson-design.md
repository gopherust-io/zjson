# zjson Design

## Goal

High-performance JSON Path/DOM library for Go: zero-copy friendly, low CPU,
RFC 8259 strict by default. Beat gjson/fastjson on parse+get; later layers
add encode and codegen struct unmarshal.

## Architecture

Two-stage parse (simdjson-style):

1. **Stage 1 — structural index:** find `{ } [ ] : , "` outside strings (SIMD when `GOEXPERIMENT=simd`, else scalar).
2. **Stage 2 — tape:** linear token array (type + offsets into input); validate structure.

Public API: `Parse` → `*Doc`; `Doc.Get(path)` / package `Get`; `Value` with `Raw()` (zero-copy, lifetime = Doc) and `String()` (always copy).

## Platforms

- amd64 + arm64: portable `simd` package under `GOEXPERIMENT=simd`
- All GOARCH: scalar indexer (same algorithm, correctness baseline)

## Semantics

- Strict RFC 8259
- Duplicate keys: last-wins
- Trailing data after one value: error
- Invalid UTF-8 / bad escapes / invalid surrogates: reject
- Path miss: `Exists() == false` (not an error)
- Basic gjson path: dots, indexes, `#` length (no `#(...)` filters in MVP)

## Memory

- No stdlib arenas
- Tape bump buffers + `sync.Pool` for `Doc`
- Unescape into reusable Doc buffer

## Out of MVP

Encode, codegen, Compat mode, drop-in encoding/json, archsimd hand kernels, gjson filters.

## Success criteria

- JSONTestSuite y_/n_ + explicit i_ matrix; fuzz without panic
- Path/DOM benches vs gjson/fastjson; alloc gates on pooled hot path
