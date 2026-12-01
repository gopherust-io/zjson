package zjson

import (
	"strconv"
	"unsafe"

	"github.com/gopherust-io/zjson/internal/tape"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Type is the JSON type of a Value / Object node (uint8 keeps ent packed).
type Type uint8

const (
	TypeInvalid Type = iota
	TypeNull
	TypeBool
	TypeNumber
	TypeString
	TypeObject
	TypeArray
)

func (t Type) String() string {
	switch t {
	case TypeNull:
		return "null"
	case TypeBool:
		return "bool"
	case TypeNumber:
		return "number"
	case TypeString:
		return "string"
	case TypeObject:
		return "object"
	case TypeArray:
		return "array"
	default:
		return "invalid"
	}
}

// Value is a handle into a Doc's tape, or an inline stream result.
type Value struct {
	doc     *Doc
	inData  []byte
	index   int
	inTyp   Type
	inStart int
	inEnd   int
	inLen   int
	length  bool
	inline  bool
}

// Exists reports whether the value was found.
func (v Value) Exists() bool {
	if v.inline {
		return true
	}
	return v.doc != nil && v.index >= 0
}

// Type returns the JSON type, or TypeInvalid if missing.
func (v Value) Type() Type {
	if !v.Exists() {
		return TypeInvalid
	}
	if v.length {
		return TypeNumber
	}
	if v.inline {
		return v.inTyp
	}
	return v.doc.typAt(v.index)
}

// Raw returns a zero-copy view of the value bytes.
// For strings this is the unescaped content (no surrounding quotes).
func (v Value) Raw() []byte {
	if !v.Exists() || v.length {
		return nil
	}
	if v.inline {
		return v.inlineRaw()
	}
	return v.doc.rawAt(v.index)
}

// JSONRaw returns the raw JSON encoding of the value including quotes for strings.
// Suitable for encoding/json.Unmarshaler.
func (v Value) JSONRaw() []byte {
	if !v.Exists() || v.length {
		return nil
	}
	if v.inline {
		return v.inData[v.inStart:v.inEnd]
	}
	n := v.doc.nodes[v.index]
	return v.doc.input[n.Start:n.End]
}

func (v Value) inlineRaw() []byte {
	tok := v.inData[v.inStart:v.inEnd]
	if v.inTyp != TypeString {
		return tok
	}
	out, _, err := unescape.String(tok, nil)
	if err != nil {
		return nil
	}
	return out
}

// String returns an owned copy of the value as text.
func (v Value) String() string {
	if v.length {
		return strconv.Itoa(v.Len())
	}
	b := v.Raw()
	if b == nil {
		return ""
	}
	return string(b)
}

// UnsafeString returns the string value without copying when Raw aliases the
// input (no escapes). The result is valid only while the underlying input
// (or Doc) lives. Prefer String when retaining the value.
func (v Value) UnsafeString() string {
	if v.length {
		return strconv.Itoa(v.Len())
	}
	b := v.Raw()
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// Bytes returns an owned copy of Raw.
func (v Value) Bytes() []byte {
	b := v.Raw()
	if b == nil {
		return nil
	}
	return append([]byte(nil), b...)
}

// Bool returns the boolean value.
func (v Value) Bool() (bool, bool) {
	if v.Type() != TypeBool {
		return false, false
	}
	raw := v.Raw()
	if string(raw) == "true" {
		return true, true
	}
	if string(raw) == "false" {
		return false, true
	}
	return false, false
}

// Int returns a signed integer parsed from a number.
func (v Value) Int() (int64, bool) {
	if v.length {
		return int64(v.Len()), true
	}
	if v.Type() != TypeNumber {
		return 0, false
	}
	n, err := strconv.ParseInt(string(v.Raw()), 10, 64)
	return n, err == nil
}

// Uint returns an unsigned integer parsed from a number.
func (v Value) Uint() (uint64, bool) {
	if v.length {
		return uint64(v.Len()), true
	}
	if v.Type() != TypeNumber {
		return 0, false
	}
	n, err := strconv.ParseUint(string(v.Raw()), 10, 64)
	return n, err == nil
}

// Float returns a float parsed from a number.
func (v Value) Float() (float64, bool) {
	if v.Type() != TypeNumber {
		return 0, false
	}
	if v.length {
		return float64(v.Len()), true
	}
	n, err := strconv.ParseFloat(string(v.Raw()), 64)
	return n, err == nil
}

// Len returns object pair count or array length.
func (v Value) Len() int {
	if !v.Exists() {
		return 0
	}
	if v.inline {
		if v.length {
			return v.inLen
		}
		return 0
	}
	return v.containerLen()
}

func (v Value) containerLen() int {
	if v.length {
		n := v.doc.nodes[v.index]
		if n.Type == tape.Object || n.Type == tape.Array {
			return int(n.Size)
		}
		return 0
	}
	n := v.doc.nodes[v.index]
	if n.Type == tape.Object || n.Type == tape.Array {
		return int(n.Size)
	}
	return 0
}

// Index returns the i-th array element (tape-backed values only).
func (v Value) Index(i int) Value {
	if v.inline || v.Type() != TypeArray || i < 0 {
		return Value{index: -1}
	}
	n := v.doc.nodes[v.index]
	if i >= int(n.Size) {
		return Value{index: -1}
	}
	child := v.index + 1
	for k := 0; k < i; k++ {
		child = int(v.doc.nodes[child].Jump)
	}
	return Value{doc: v.doc, index: child}
}

// ForEachArray calls fn for each array element. Stop if fn returns false.
// Tape-backed values only.
func (v Value) ForEachArray(fn func(i int, elem Value) bool) {
	if v.inline || v.Type() != TypeArray || fn == nil {
		return
	}
	n := v.doc.nodes[v.index]
	child := v.index + 1
	for i := 0; i < int(n.Size); i++ {
		if !fn(i, Value{doc: v.doc, index: child}) {
			return
		}
		child = int(v.doc.nodes[child].Jump)
	}
}

// ForEachObject calls fn for each object pair (last-wins not applied; every
// pair is visited in order). Stop if fn returns false. Tape-backed only.
func (v Value) ForEachObject(fn func(key string, val Value) bool) {
	v.ForEachObjectRaw(func(key []byte, val Value) bool {
		return fn(string(key), val)
	})
}

// ForEachObjectRaw is like ForEachObject but passes key bytes without copying.
// key is valid only for the duration of the callback.
func (v Value) ForEachObjectRaw(fn func(key []byte, val Value) bool) {
	if v.inline || v.Type() != TypeObject || fn == nil {
		return
	}
	n := v.doc.nodes[v.index]
	child := v.index + 1
	for p := uint32(0); p < n.Size; p++ {
		keyIdx := child
		valIdx := int(v.doc.nodes[keyIdx].Jump)
		key := v.doc.rawAt(keyIdx)
		if !fn(key, Value{doc: v.doc, index: valIdx}) {
			return
		}
		child = int(v.doc.nodes[valIdx].Jump)
	}
}

// GetKey returns the object value for key (last-wins). Tape-backed only.
func (v Value) GetKey(key string) Value {
	if v.inline || v.Type() != TypeObject {
		return Value{index: -1}
	}
	n := v.doc.nodes[v.index]
	child := v.index + 1
	last := -1
	for p := uint32(0); p < n.Size; p++ {
		keyIdx := child
		valIdx := int(v.doc.nodes[keyIdx].Jump)
		if string(v.doc.rawAt(keyIdx)) == key {
			last = valIdx
		}
		child = int(v.doc.nodes[valIdx].Jump)
	}
	if last < 0 {
		return Value{index: -1}
	}
	return Value{doc: v.doc, index: last}
}
