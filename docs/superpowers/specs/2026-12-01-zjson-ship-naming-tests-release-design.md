# zjson ship: naming, tests, benches, release

**Date:** 2026-12-01  
**Remote:** https://github.com/gopherust-io/zjson  
**Version:** v0.1.0 (first public tag)

## Naming (no public breaking renames)

### Keep (public / generated into user packages)
`UnmarshalZJSON`, `AppendMarshalZJSON`, `MarshalZJSON`, `SizeZJSON`, `ResetZJSON`, `TypeFromZJSONPool`, `ReturnToZJSONPool`, `AliasString`, `Consume*`, `Fast*`, `ErrUnknownField`, zjson-gen flags (`-trusted`, `-pool`, `-nows`, …).

### Change
| Area | From | To |
|---|---|---|
| README / doc.go headline | “Path/DOM library (MVP)” | High-performance JSON for Go: Path/DOM + codegen codecs; trusted lane documented |
| Protobuf framing | implied ns race | Explicit: different wire; not a JSON decode target |
| Trusted preset name (docs) | ad-hoc flag list | **Trusted lane** = `-trusted -rejectunknown -ordered -nows -pool` |
| Test package | `internal/codectesttrusted` | `internal/codecfast` (same generate flags; import paths in bench updated) |
| Gen local (`-ordered`) | emitted `zf` | `ord` (next field index) — generated only |
| Bench subnames | keep stable where possible | Add aliases/comments; optional clearer `trusted_lane` sub-bench name alongside existing |

## Tests
- Cover `ConsumeInt`/`ConsumeFloat`/`ConsumeUint` edges (done partial → complete).
- `codecfast`: nows / ordered / rejectunknown / pool warm 0-alloc (migrate existing).
- Root: `ErrUnknownField` export smoke if missing.
- Ensure `*.test` binaries gitignored; not committed.

## Benches
- Refresh Medium crown (trusted lane + strict pool/reuse/cold + marshal + vtproto row).
- Update `bench/REPORT.md` medians; README points at trusted lane + REPORT.

## Release
1. `.gitignore` hygiene  
2. `git remote add origin` → gopherust-io/zjson  
3. Commit on `main`, push  
4. Tag `v0.1.0` + `gh release create` with notes (JSON focus, trusted lane, vs protobuf caveat)

## Non-goals
- Renaming public `*ZJSON` methods  
- Own binary wire  
- Further micro-opts before tag  
