package zjson

import (
	"strconv"

	"github.com/gopherust-io/zjson/internal/tape"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Type is the JSON type of a Value.
type Type int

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
	doc    *Doc
	index  int  // tape index; -1 if missing
	length bool // true when path ended with # (container length)

	// Inline stream result (package Get). Lifetime tied to input bytes.
	inline bool
	inData []byte
	inTyp  Type
	inStart, inEnd int
	inLen          int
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
func (v Value) Raw() []byte {
	if !v.Exists() || v.length {
		return nil
	}
	if v.inline {
		return v.inlineRaw()
	}
	return v.doc.rawAt(v.index)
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
