# zjson benchmarks

Comparative benches against gjson, fastjson, and `encoding/json`.

## Run

From repo root:

```bash
GOTOOLCHAIN=go1.27.0 go test ./bench -bench=. -benchmem -count=1
```

With portable SIMD:

```bash
GOTOOLCHAIN=go1.27.0 GOEXPERIMENT=simd go test ./bench -bench=. -benchmem -count=1
```

Or:

```bash
GOTOOLCHAIN=go1.27.0 go run ./cmd/zjson-bench
```

## Fairness

- Path get compares `zjson.Get` / `Doc.Get` with `gjson.GetBytes`.
- DOM parse compares `zjson.Parse` with `fastjson.Parser.ParseBytes`.
- Validate compares full parse vs `json.Valid`.
- Do not compare path-only results to full `json.Unmarshal` maps.
