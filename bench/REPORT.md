# zjson Benchmark Report

**Date:** 2026-12-01  
**Machine:** Apple M4 Pro, `darwin/arm64`  
**Go:** 1.27.0  
**Method:** `go test -bench=… -benchmem -benchtime=400ms -count=5`, **medians**  
**Payload (struct):** compact Medium JSON, **237 B** (same bytes for all JSON libraries)

## Unmarshal struct — JSON libraries

Bench: `BenchmarkMedium_JSON_libs`

| Lane | ns/op | B/op | allocs |
|---|---:|---:|---:|
| **zjson trusted lane** | **138** | **0** | **0** |
| zjson strict reuse | 202 | 0 | 0 |
| zjson strict pool | 205 | 0 | 0 |
| zjson strict cold | 263 | 272 | 5 |
| goccy/go-json cold | 377 | 608 | 9 |
| json-iterator cold | 503 | 421 | 13 |
| sonic reuse | 528 | ~410 | 3 |
| sonic cold | 589 | ~750 | 8 |
| encoding/json reuse | 1119 | 0 | 0 |
| encoding/json cold | 1232 | 384 | 6 |

Trusted lane flags: `-trusted -rejectunknown -ordered -nows -pool` (`internal/codecfast`).

## Marshal struct — JSON libraries

Bench: `BenchmarkMarshalStruct_Medium`

| Lane | ns/op | B/op | allocs |
|---|---:|---:|---:|
| **zjson Append reuse** | **131** | **0** | **0** |
| zjson `Marshal(any)` | 208 | 624 | 2 |
| zjson `MarshalZJSON` | 286 | 240 | 1 |
| sonic | 624 | ~374 | 3 |
| encoding/json | 681 | 464 | 3 |

## Valid — Large document

Bench: `BenchmarkValidate_Large`

| Library | ns/op | MB/s | allocs |
|---|---:|---:|---:|
| encoding/json | 46382 | ~1384 | 0 |
| zjson | 52539 | ~1222 | 0 |
| sonic | 55871 | ~1149 | 0 |

## Reproduce

```bash
cd bench
go test -bench='BenchmarkMedium_JSON_libs|BenchmarkMarshalStruct_Medium|BenchmarkValidate_Large' \
  -benchmem -benchtime=400ms -count=5
```

## Notes

- Only JSON-vs-JSON numbers are reported here for marketing/README.
- Protobuf / vtprotobuf comparisons live in `proto_cmp_test.go` (different wire; not a JSON decode target).
