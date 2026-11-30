# zjson Benchmark Report

**Date:** 2026-11-30 (post Valid + BuildIndexed)  
**Machine:** Apple M4 Pro, `darwin/arm64`  
**Go:** 1.27.0 (`GOTOOLCHAIN=go1.27.0`)  
**Method:** `go test -bench=. -benchmem -count=5`, medians below  
**Module:** `github.com/gopherust-io/zjson/bench`

## Summary

| Scenario | Leader | zjson | Notes |
|---|---|---|---|
| Path get (tiny) | **gjson** 32.5 ns | **49.2 ns, 0 alloc** | beats sonic/jsoniter |
| Path get (medium) | **gjson** 126 ns | stream **377 ns** / DOM **605 ns** | sonic 148 ns |
| Validate (large) | **json.Valid** ~1243 MB/s | **Valid ~636 MB/s** / Parse ~587 MB/s | Valid is new zero-DOM API |
| Unmarshal `map` | **sonic** 997 ns | n/a (MVP) | — |

### What shipped in this iteration

- `zjson.Valid` — single-pass, no tape allocation
- `tape.Validate` / `ValidateIndexed` + `tape.BuildIndexed` (index-assisted string ends)
- Public `Parse` stays **single-pass `BuildInto`**: stage1+stage2 double-scan was ~40% slower on this corpus; indexed APIs remain tested for the next SIMD-heavy pass

### Targets vs result

| Target | Result |
|---|---|
| Valid within 1.3× sonic (~850 MB/s) | **Miss** — ~636 MB/s (~1.96× sonic) |
| Parse ≥20% faster than ~107 µs | **Miss** — ~109 µs (parity; indexed path regressed) |
| Suite + 0-alloc pooled Parse | **Hit** |

---

## 1. PathGet — Tiny

| Library | ns/op | B/op | allocs/op | vs gjson |
|---|---:|---:|---:|---:|
| gjson | 32.5 | 5 | 1 | 1.00× |
| **zjson** | **49.2** | **0** | **0** | **1.51×** |
| sonic | 62.0 | 8 | 1 | 1.91× |
| jsoniter | 88.9 | 76 | 6 | 2.73× |

---

## 2. Parse/Get — Medium

| Library | ns/op | B/op | allocs/op | vs gjson |
|---|---:|---:|---:|---:|
| gjson | 125.6 | 3 | 1 | 1.00× |
| sonic | 147.5 | 8 | 1 | 1.17× |
| fastjson | 310.2 | 0 | 0 | 2.47× |
| **zjson_stream** | **376.7** | **0** | **0** | **3.00×** |
| jsoniter | 598.4 | 496 | 25 | 4.76× |
| **zjson_dom** | **605.2** | **0** | **0** | **4.82×** |

---

## 3. Validate — Large

| Library | ns/op | MB/s | B/op | allocs/op | vs json.Valid |
|---|---:|---:|---:|---:|---:|
| encoding/json Valid | 51638 | 1243 | 0 | 0 | 1.00× |
| fastjson Parse | 60608 | 1059 | 88 | 0 | 1.17× |
| sonic Valid | 60787 | 1056 | 2 | 0 | 1.18× |
| **zjson Valid** | **101000** | **636** | **0** | **0** | **1.96×** |
| jsoniter Valid | 103371 | 621 | 17604 | 3800 | 2.00× |
| **zjson Parse** | **109280** | **587** | **67** | **0** | **2.12×** |
| goccy Valid | 358828 | 179 | 694645 | 16814 | 6.95× |

---

## 4. Unmarshal `map[string]any` — Medium

| Library | ns/op | B/op | allocs/op | vs sonic |
|---|---:|---:|---:|---:|
| sonic | 997 | 3074 | 22 | 1.00× |
| goccy | 1473 | 3418 | 78 | 1.48× |
| jsoniter | 1607 | 3000 | 89 | 1.61× |
| encoding/json/v2 | 1742 | 2536 | 53 | 1.75× |
| encoding/json | 3587 | 2936 | 81 | 3.60× |

---

## Reproduce

```bash
cd bench
GOTOOLCHAIN=go1.27.0 go test -bench=. -benchmem -count=5
```

## Next performance levers

1. SIMD stage1 that feeds a **lighter** stage2 (no full content rescan)
2. Tighter Valid hot loop (word-wise structural / UTF-8)
3. Stream Get medium path (still ~3× gjson)
