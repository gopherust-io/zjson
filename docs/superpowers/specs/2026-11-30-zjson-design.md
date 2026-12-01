# zjson Design

## Goal

High-performance JSON Path/DOM library for Go: zero-copy friendly, low CPU,
RFC 8259 strict by default. Beat gjson/fastjson on parse+get; encode and
codegen struct unmarshal are first-class layers.

## Architecture

Two-stage parse (simdjson-style):

1. **Stage 1 — structural index:** find `{ } [ ] : , "` outside strings (SIMD when `GOEXPERIMENT=simd`, else scalar).
2. **Stage 2 — tape:** linear token array (type + offsets into input); validate structure.

Public API:

- `Parse` → `*Doc`; `Doc.Get(path)` / package `Get`
- `Value` with `Raw()` (zero-copy, lifetime = Doc), `String()` (always copy), `UnsafeString()` (alias when unescaped)
- `Valid` (single-pass default); `ValidStage2` experimental
- `Unmarshal` / `Marshal` / `AppendMarshal` (reflection; `json` tags)
- Decode hooks: `zjson.Unmarshaler` → `encoding/json.Unmarshaler` → reflection
- Encode hooks: `zjson.Marshaler` → `encoding/json.Marshaler` → reflection
- `cmd/zjson-gen` (`-type` or `-all`, optional `-strict`): tape-free `UnmarshalZJSON` / `appendMarshal*` for scalars, nested structs, scalar/uint/byte/ptr-scalar/depth-2 slices (incl. `[][]Struct`), struct slices, pointers, typed `map[string]T` / `*map[string]T` / `map[string]any`, `time.Time`, `json.RawMessage`, `zjson.Object` / `*zjson.Object`; reflect fallback for unsupported fields (refused under `-strict`)
- Build tag `zjson_noreflect`: stubs `UnmarshalReflect` (`ErrReflectDisabled`); use with `-strict` codegen for a no-reflect decode contract
- `*map[string]any` Unmarshal: tape-free single-pass; unescaped keys/strings alias input
- `*Object` Unmarshal: lazy offset DOM (`Object` / `Array` / `Node`) without `any` boxing; index records byte spans into input; accessors parse on demand; unescaped strings alias input until `Object.Clone()`; `Object.Map()` escape hatch to `map[string]any`; Marshal appends raw value spans; Medium cold `UnmarshalObject` is 0-alloc via embedded index+array stor; overflow uses pooled heap arena; `Object.Release()` resets local or pools owned arenas
- `NewDecoder` / `NewEncoder` — NDJSON-style top-level values; `Decoder.Token` / `More` for huge-array iteration; `Decoder.UseNumber` (`json.Number` into `any`); `Encoder.SetIndent`

## Platforms

- amd64 + arm64: portable `simd` package under `GOEXPERIMENT=simd`
- All GOARCH: scalar indexer (same algorithm, correctness baseline)

## Semantics

- Strict RFC 8259
- Duplicate keys: last-wins
- Trailing data after one value: error
- Invalid UTF-8 / bad escapes / invalid surrogates: reject
- Path miss: `Exists() == false` (not an error)
- Basic gjson path: dots, indexes, `#` length (no `#(...)` filters)
- Unmarshal/Marshal: `json` tags (`name`, `-`, `omitempty`, `string`); unknown fields ignored; map keys sorted on encode; numbers into `any` as `float64`
- Stdlib `UnmarshalJSON`/`MarshalJSON` honored under zjson hooks (not a full Compat drop-in)

## Memory

- No stdlib arenas
- Tape bump buffers + `sync.Pool` for `Doc`
- Unescape into reusable Doc buffer
- Codegen FastString aliases unescaped string content into the input slice

## Out of scope (still)

Full `encoding/json` Compat drop-in, `json.Number` / `UseNumber`, indent Encoder,
archsimd hand kernels, gjson `#(...)` filters.

## Success criteria

- JSONTestSuite y_/n_ + explicit i_ matrix; fuzz without panic
- Path/DOM benches vs gjson/fastjson; alloc gates on pooled hot path
- Valid Large ≤1.0× sonic (hit ~0.78× / ~1443 MB/s)
- Codec round-trips vs `encoding/json` on fixture matrix; codegen path used when generated
- Medium struct codegen Unmarshal ≤1.0× sonic and ≤2 allocs via UnmarshalZJSON (ns ~0.43×; 2 allocs = Items+Roles slices; Unmarshal(any) may +1 escape)
- Medium struct codegen Marshal ≤3 allocs and ≤1.05× sonic (hit ~2 allocs, ~0.33×)
- Medium `map[string]any` Unmarshal ≤1.3× sonic ns (hit ~0.76×); plain map stays ~32 allocs
- Medium cold `UnmarshalObject` 0 alloc / 0 B (lazy Object; ~0.37× sonic map ns); reuse 0 allocs
- `Decoder.Token`/`More` + per-element Decode for large arrays
