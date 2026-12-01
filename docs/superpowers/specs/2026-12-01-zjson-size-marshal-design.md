# SizeZJSON + MarshalZJSON

**Date:** 2026-12-01

## API

- `(v T) SizeZJSON() int` — exact JSON byte length (mirrors AppendMarshal).
- `(v *T) MarshalZJSON() ([]byte, error)` — `AppendMarshalZJSON(make([]byte, 0, Size))`.
- `AppendMarshalZJSON` unchanged for buffer reuse (warm 0 alloc).

## Notes

- String size via `escape.StringSize` (same rules as AppendString).
- Numbers sized with stack scratch + `strconv.Append*`.
- `zjson.Marshal(any)` / `growMarshalBuf` unchanged.
