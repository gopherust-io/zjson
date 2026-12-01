# Dense SkipWS in codegen

**Date:** 2026-12-01

## Problem

Generated decode calls `stream.SkipWS` after almost every token. On compact
JSON those calls are no-ops with non-trivial call overhead (Medium: several
per key).

## Design (C)

Replace unconditional `i = stream.SkipWS(data, i)` in zjson-gen emit with:

```go
if i < len(data) && data[i] <= ' ' {
    i = stream.SkipWS(data, i)
}
```

Same for `i = stream.SkipWS(data, kend)`-style advances: assign index, then
lazy skip. Pretty/spaced JSON unchanged. No `-compact` mode.

## Out of scope

`-trusted` default, Valid/Object/tape paths, key matching changes.
