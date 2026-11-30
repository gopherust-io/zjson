# zjson Benchmark Report

**Date:** 2026-11-30  
**Machine:** Apple M4 Pro, `darwin/arm64`  
**Go:** 1.27.0 (`GOTOOLCHAIN=go1.27.0`)  
**Method:** `go test -bench=. -benchmem -count=5`, medians below  
**Module:** `github.com/gopherust-io/zjson/bench`

## Summary

| Scenario | Leader | zjson | Notes |
|---|---|---|---|
| Path get (tiny) | **gjson** 31 ns | **47.5 ns, 0 alloc** | zjson beats sonic/jsoniter; ~1.5× behind gjson |
| Path get (medium) | **gjson** 122 ns | stream **394 ns** / DOM **585 ns** | sonic 138 ns; zjson stream 0 alloc |
| Validate (large ~2.3MB) | **json.Valid** ~1286 MB/s | **~601 MB/s, 0 alloc** | sonic/fastjson ~1100 MB/s |
| Unmarshal `map` (medium) | **sonic** 952 ns | n/a (MVP decode Path/DOM only) | json/v2 1.7 µs; stdlib 3.5 µs |

zjson MVP strength today: **zero-alloc path get** and pooled DOM. Gaps: full-parse throughput vs sonic/fastjson/`json.Valid`, and no typed/map unmarshal yet.

---

## 1. PathGet — Tiny (`{"id":1,"name":"ann",...}`, path `name`)

| Library | ns/op | B/op | allocs/op | vs gjson |
|---|---:|---:|---:|---:|
| gjson | 31.1 | 5 | 1 | 1.00× |
| **zjson** | **47.5** | **0** | **0** | **1.53×** |
| sonic | 60.0 | 8 | 1 | 1.93× |
| jsoniter | 88.0 | 76 | 6 | 2.83× |

**Takeaway:** Among path APIs, zjson is #2 on latency and #1 on allocations.

---

## 2. Parse/Get — Medium (~nested user/items, path `user.meta.score`)

| Library | ns/op | B/op | allocs/op | vs gjson |
|---|---:|---:|---:|---:|
| gjson | 121.5 | 3 | 1 | 1.00× |
| sonic | 137.5 | 8 | 1 | 1.13× |
| fastjson (DOM+get) | 298.5 | 0 | 0 | 2.46× |
| **zjson_stream** | **393.9** | **0** | **0** | **3.24×** |
| jsoniter | 558.5 | 496 | 25 | 4.60× |
| **zjson_dom** | **584.8** | **0** | **0** | **4.81×** |

**Takeaway:** Streaming `zjson.Get` is competitive with jsoniter and beats it on allocs; still ~3× behind gjson/sonic on this nested path. DOM parse+get pays for a full tape (expected).

---

## 3. Validate — Large (~array of 200 medium docs)

| Library | ns/op | MB/s | B/op | allocs/op | vs json.Valid |
|---|---:|---:|---:|---:|---:|
| encoding/json Valid | 49933 | 1286 | 0 | 0 | 1.00× |
| fastjson Parse | 58056 | 1106 | 85 | 0 | 1.16× |
| sonic Valid | 58294 | 1101 | 2 | 0 | 1.17× |
| jsoniter Valid | 100378 | 640 | 17604 | 3800 | 2.01× |
| **zjson Parse** | **106877** | **601** | **0** | **0** | **2.14×** |
| goccy Valid | 341942 | 188 | 694642 | 16814 | 6.85× |

**Takeaway:** zjson full parse is ~2× slower than `json.Valid` / sonic Valid. Fair note: zjson builds a reusable tape (heavier than validate-only). Next win: index-driven builder / validate-only mode.

---

## 4. Unmarshal `map[string]any` — Medium

| Library | ns/op | B/op | allocs/op | vs sonic |
|---|---:|---:|---:|---:|
| sonic | 952 | 3078 | 22 | 1.00× |
| goccy | 1452 | 3418 | 78 | 1.53× |
| jsoniter | 1606 | 3000 | 89 | 1.69× |
| encoding/json/v2 | 1704 | 2536 | 53 | 1.79× |
| encoding/json | 3531 | 2936 | 81 | 3.71× |

**Takeaway:** Not applicable to zjson MVP (no unmarshal API yet). Baseline for codegen/unmarshal phase.

---

## How to reproduce

```bash
cd bench
GOTOOLCHAIN=go1.27.0 go test -bench=. -benchmem -count=5
```

Optional SIMD experiment (index package; Parse path not index-driven yet):

```bash
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test -bench=. -benchmem -count=5
```

## Fairness notes

- Path get ≠ full unmarshal.
- `zjson_dom` builds a complete tape; `zjson_stream` skips unused branches.
- `json.Valid` / `sonic.Valid` do not build a DOM; zjson `Parse` does.
- Competitors: gjson, fastjson, sonic, json-iterator, goccy/go-json, encoding/json, encoding/json/v2.
