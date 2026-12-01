# Cold 0-alloc slices + `-pool`

**Date:** 2026-12-01

## Problem

Codegen `genReuseSlice` used `make([]T, 0, 4)` when `cap==0`, so cold Medium
`UnmarshalZJSON` paid 2 allocs (Roles + Items). Warm reuse was already 0.

## Design

1. **No eager `make` for capacity** — generated decode does `s := field[:0]` and
   grows via `append`. Empty JSON `[]` still becomes non-nil `[]T{}` (encoding/json
   semantics). Bare cold may allocate from growth; caller-owned capacity or a
   prior unmarshal yields 0 for non-empty reusable fields.
2. **`-pool` (opt-in)** — for each root type emit:
   - `zjsonPool_<Type> sync.Pool`
   - `TypeFromZJSONPool() *Type`
   - `(v *Type) ReturnToZJSONPool()` → `ResetZJSON()` + `Put`
   Nested value structs are not pooled separately; slice caps live on the root
   between Get/Return.
3. **codectest** enables `-pool` in `go:generate`.

## Gates

| Scenario | Allocs |
|---|---|
| Warm reuse / pre-sized caller buffers / pool after warmup | 0 |
| Bare cold (nil slices) | append growth OK (no ≤2 crown) |

## Out of scope

Default `-trusted`, SizeZJSON, length-prefix sizing pass, per-nested pools.
