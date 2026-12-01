// Package zjson is high-performance JSON for Go: Path/DOM, Object DOM, and
// codegen struct codecs (including an optional trusted compact lane).
//
// Parse builds a zero-copy tape over the input. Value.Raw shares the input
// (or an internal unescape buffer) and is valid only while the Doc is live.
// Value.String always returns an owned copy. Value.UnsafeString aliases
// unescaped content (lifetime = input / Doc).
//
// Unmarshal and Marshal provide encoding/json-like codec APIs (json tags).
// Decode priority: zjson.Unmarshaler, then encoding/json.Unmarshaler, then
// reflection. Encode priority: zjson.Marshaler, then encoding/json.Marshaler,
// then reflection. This is not a full encoding/json drop-in, but stdlib
// marshal hooks work on nested values.
//
// Types may implement Unmarshaler / Marshaler for generated fast paths:
//
//	//go:generate go run github.com/gopherust-io/zjson/cmd/zjson-gen -all -package . -outfile zz_generated_zjson.go
//	// or: -type MyType,OtherType
//	// add -strict to fail generation if any field would use UnmarshalReflect
//	// add -trusted for SkipStringFast + AliasString (no UTF-8/control/unescape)
//	// add -pool for root TypeFromZJSONPool / ReturnToZJSONPool (sync.Pool)
//	// add -rejectunknown for ErrUnknownField on unknown object keys
//	// add -ordered for forward-only struct field order (omit OK; no backwards keys)
//	// add -nows to omit SkipWS (compact JSON only)
//
// Trusted lane (internal compact JSON): combine
// -trusted -rejectunknown -ordered -nows -pool. Not for untrusted input.
// Protobuf/binary wires are a different cost model; zjson optimizes JSON text.
//
// Hot paths (after go generate):
//
//	_ = doc.UnmarshalZJSON(data)                    // Reset + decode; reuse caps
//	p := DocFromZJSONPool(); _ = p.UnmarshalZJSON(data); p.ReturnToZJSONPool()
//	b, _ := doc.MarshalZJSON()                      // 1 alloc via SizeZJSON
//	buf, _ = doc.AppendMarshalZJSON(buf[:0])        // 0 alloc when cap enough
//
// Generated UnmarshalZJSON calls ResetZJSON first (replace semantics: slices
// truncated, maps cleared, pointers nilled), then a tape-free single-pass
// At-cursor walk (stream.ScanString/SkipNumber + Fast*; nested structs share
// one index). Slice fields reuse existing capacity (no eager make); pre-size
// or -pool for cold 0-alloc. Prefer UnmarshalZJSON on the value for
// alloc-sensitive paths: zjson.Unmarshal takes any and may add one heap escape
// of the destination. SizeZJSON is exact encoded length; MarshalZJSON does
// make(0, Size) then AppendMarshalZJSON.
//
// Codegen field support: scalars (string/bool/int/int64/float64), nested
// named structs, slices of those scalars plus []uint / []uint16 / []uint32 /
// []uint64, []byte (JSON string on encode; string or number array on decode),
// []*scalar, [][]T (depth 2 for scalar/string/uint/Struct/*Struct), []Struct /
// []*Struct, pointers to scalars or structs, map[string]T and *map[string]T
// for T in {string,bool,int,int64,float64,Struct,any} (encode sorts keys),
// time.Time / *time.Time (encoding/json RFC3339), json.RawMessage /
// *json.RawMessage, and zjson.Object / *zjson.Object (DecodeObjectAt /
// AppendObject; omitempty when Len()==0). Other field types fall back to
// UnmarshalReflect / Marshal unless -strict.
//
// Build with -tags zjson_noreflect to stub UnmarshalReflect (returns
// ErrReflectDisabled). Pair with zjson-gen -strict so generated codecs never
// call it.
//
// Unmarshal into *map[string]any uses a tape-free single-pass path. Unescaped
// object keys and string values alias the input slice (valid while data lives);
// escaped strings are copied. Numbers are float64; bools and null as usual.
//
// For fewer allocations, Unmarshal into *Object instead: a typed JSON object
// tree (Object/Array/Node) without interface{} boxing. Node uses the package
// Type constants (TypeString, TypeObject, …). Strings still alias input until
// Object.Clone(). Object.Map() converts to map[string]any when needed.
// Prefer UnmarshalObject for the hot path: Medium-shaped docs decode into an
// offset index embedded in Object (0 heap allocs). Unmarshal(data, &o) may add
// an alloc because any forces Object to escape. Re-Unmarshal / UnmarshalObject
// into the same *Object reuses storage in place; Object.Release() resets embedded
// storage or returns a Clone-owned arena to a pool (Object/Nodes must not be
// used after Release). Get/String parse from input spans until Object.Clone().
//
// NewDecoder / NewEncoder stream top-level JSON values (NDJSON /
// whitespace-separated). Decoder.UseNumber makes Decode/Token put numbers into
// interface{} as json.Number (package Unmarshal stays float64). Encoder.SetIndent
// pretty-prints Encode output. Decoder also supports Token / More for walking
// large arrays element-by-element without loading the whole array:
//
//	t, _ := dec.Token() // json.Delim('[')
//	for dec.More() {
//	    var item T
//	    _ = dec.Decode(&item)
//	}
//	_, _ = dec.Token() // ']'
package zjson
