# zjson Benchmark Report

**Date:** 2026-12-01 (v0.1.0 crown: trusted lane, `codecfast`)  
**Machine:** Apple M4 Pro, `darwin/arm64`  
**Go:** 1.27.0  
**Method:** `go test -bench=… -benchmem -benchtime=300ms -count=5`, medians  

## Crown scoreboard

| Lane | Gate | Result |
|---|---|---|
| Valid Large | ≤0.85× sonic, 0 alloc | **Hit** — ~0.78×, 0 (prior) |
| Path Get Tiny / Medium | ≤1.0× gjson, 0 alloc | **Hit** (prior) |
| Object cold / reuse | 0 alloc, ≤0.7× sonic map | **Hit** (prior) |
| Struct decode reuse / pool | 0 alloc | **Hit** — ~195–205 ns |
| Struct decode **trusted lane** | 0 alloc | **Hit** — **~135 ns** |
| Struct marshal **Append reuse** | 0 alloc | **Hit** — **~143 ns** (prior) |
| Struct marshal `MarshalZJSON` | 1 alloc | **Hit** — prior ~284 ns / 240 B |
| `map[string]any` | use `*Object` | N/A |

Bare cold `UnmarshalZJSON` may allocate via slice `append` growth (~5 allocs); zero-alloc cold needs pre-sized slices or pool warmup.

## Headline

- **Decode hot path:** trusted lane (`-trusted -rejectunknown -ordered -nows -pool`) — **0 alloc** / ~**135 ns** compact Medium.
- **Encode hot path:** `AppendMarshalZJSON` into reused buf — **0 alloc** / ~**143 ns**; `MarshalZJSON` (Size+make) — **1 alloc**.
- **vs vtprotobuf** (protobuf wire ~105 B vs JSON compact ~237 B): trusted JSON ~**1.85×** `UnmarshalVTUnsafe` reuse (~73 ns). Different wire — not a JSON decode target.
- `Object` sizeof ~1400 (`Type` uint8, `ent` 28).

## Medium: JSON codegen vs protobuf

| Lane | ns/op | B/op | allocs | notes |
|---|---:|---:|---:|---|
| **zjson trusted lane** | **135** | **0** | **0** | compact JSON |
| zjson compact pool (strict) | 205 | 0 | 0 | |
| zjson compact reuse (strict) | 195 | 0 | 0 | |
| zjson compact cold | 262 | 272 | 5 | append growth |
| zjson pretty cold | 306 | 272 | 5 | |
| zjson Object pretty | 370 | 0 | 0 | |
| protobuf stock unmarshal | 378 | 637 | 18 | |
| vtprotobuf unmarshal | 230 | 558 | 17 | |
| vtprotobuf reuse | 117 | 37 | 7 | |
| vtprotobuf unsafe | 188 | 520 | 10 | |
| **vtprotobuf unsafe+reuse** | **73** | **0** | **0** | protobuf wire |
| vtprotobuf pool unsafe | 79 | 0 | 0 | |

| Marshal lane | ns/op | B/op | allocs |
|---|---:|---:|---:|
| **zjson Append reuse** | **143** | **0** | **0** |
| zjson `MarshalZJSON` | 284 | 240 | 1 |
| zjson `Marshal(any)` | ~210 | 624 | 2 |
| vtprotobuf `MarshalVT` | 60 | 112 | 1 |
| protobuf stock marshal | 205 | 112 | 1 |

## Notes

- Trusted lane package under test: `internal/codecfast`.
- Codegen: `ResetZJSON`, optional `-pool` / `-trusted` / `-rejectunknown` / `-ordered` / `-nows`, `SizeZJSON` + `MarshalZJSON`, `ConsumeInt`/`ConsumeFloat`.
- Prefer JSON for edge APIs; protobuf/vtproto for internal binary RPC — do not treat ~73 ns as a JSON target.
