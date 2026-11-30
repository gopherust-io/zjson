package zjson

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

// Value is a handle into a Doc's tape. It does not own memory.
type Value struct {
	doc   *Doc
	index int // tape index; -1 if missing
}

// Exists reports whether the value was found.
func (v Value) Exists() bool {
	return v.doc != nil && v.index >= 0
}

// Type returns the JSON type, or TypeInvalid if missing.
func (v Value) Type() Type {
	if !v.Exists() {
		return TypeInvalid
	}
	return v.doc.typAt(v.index)
}

// Raw returns a zero-copy view of the value bytes (lifetime tied to Doc).
// For strings, returns the unescaped content (may point into Doc's buffer).
func (v Value) Raw() []byte {
	if !v.Exists() {
		return nil
	}
	return v.doc.rawAt(v.index)
}

// String returns an owned copy of the value as a string.
func (v Value) String() string {
	b := v.Raw()
	if b == nil {
		return ""
	}
	return string(b)
}
