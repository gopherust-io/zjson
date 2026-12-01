# Trusted + pool bench lane

**Date:** 2026-12-01

## Goal

Measure Medium codegen with `-trusted` and `-pool` without changing the
strict default codecs in `internal/codectest`.

## Design

- Package `internal/codecfast` with Medium-shaped types only (trusted lane).
- `go:generate … -all -pool -trusted`.
- Bench: `zjson_trusted_lane` (warmup, then Get/Unmarshal/Return).
- Strict `codectest` unchanged (`-pool` only).
