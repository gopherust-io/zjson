# zjson Benchmark Report

**Date:** 2026-11-30 (structural stage2 landed)  
**Machine:** Apple M4 Pro, `darwin/arm64`  
**Go:** 1.27.0  
**Method:** `go test -bench=Validate_Large -benchmem -count=5`, medians  

## Headline

Structural **stage2 is correct** (`Stage2Build` == `Build` on fixtures) but **Index + stage2 is slower** than single-pass on this corpus (~379 MB/s vs ~639 MB/s Valid). Per design, defaults stay on the fast path:

| API | Implementation |
|---|---|
| `Valid` / `Parse` | single-pass (no Index) |
| `ValidStage2` / `ParseStage2` | Index + structural cursor (experimental) |

## Validate Large (medians)

| Library | ns/op | MB/s | vs sonic |
|---|---:|---:|---:|
| encoding/json Valid | 51433 | 1248 | 0.85× |
| sonic Valid | 60255 | 1065 | 1.00× |
| fastjson Parse | 61522 | 1044 | 1.02× |
| **zjson Valid** | **100412** | **639** | **1.67×** |
| jsoniter Valid | 107600 | 597 | 1.79× |
| **zjson Parse** | **108953** | **589** | **1.81×** |
| **zjson ValidStage2** | **169477** | **379** | **2.81×** |
| **zjson ParseStage2** | **171690** | **374** | **2.85×** |
| goccy Valid | 359479 | 179 | 5.97× |

### Success criteria

| Target | Result |
|---|---|
| Valid ≥850 MB/s or ≤1.3× sonic | **Miss** — 639 MB/s (~1.67× sonic) |
| Parse ≥20% faster than ~109 µs | **Miss** — ~109 µs parity (stage2 worse) |
| Stage2 correctness | **Hit** — golden vs Build, suite sample, Valid↔Parse |

## Why stage2 loses today

Stage1 still walks every byte (scalar or experimental SIMD). Stage2 then walks structure again and re-touches string bodies for UTF-8/escape checks. Net ≈ two passes. Until stage1 is cheap enough (real SIMD structural bitsets + stage2 that barely touches string interiors), single-pass wins.

## Next levers

1. SIMD stage1 that emits bitsets/indexes with much less Go loop overhead  
2. Defer/skip string UTF-8 on Valid-only hot path (or SIMD validate)  
3. Stream Get medium (separate track)
