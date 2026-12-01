package zjson

import (
	"github.com/gopherust-io/zjson/internal/path"
	"github.com/gopherust-io/zjson/internal/stream"
)

// Get resolves path without building a full DOM (streaming).
// Duplicate keys are first-wins (gjson-compatible). Doc.Get is last-wins.
// Returned Raw/String views alias data for the lifetime of data.
func Get(data []byte, pathStr string) Value {
	r := stream.Get(data, pathStr)
	if !r.OK {
		return Value{index: -1}
	}
	if r.Length {
		return Value{
			inline: true,
			length: true,
			inData: data,
			inTyp:  TypeNumber,
			inLen:  r.Len,
		}
	}
	return Value{
		inline:  true,
		inData:  data,
		inTyp:   mapStreamType(r.Typ),
		inStart: r.Start,
		inEnd:   r.End,
	}
}

func mapStreamType(t stream.Type) Type {
	switch t {
	case stream.Null:
		return TypeNull
	case stream.Bool:
		return TypeBool
	case stream.Number:
		return TypeNumber
	case stream.String:
		return TypeString
	case stream.Object:
		return TypeObject
	case stream.Array:
		return TypeArray
	default:
		return TypeInvalid
	}
}

// Get returns the value at path within the document.
func (d *Doc) Get(pathStr string) Value {
	if d == nil || len(d.nodes) == 0 {
		return Value{index: -1}
	}
	idx, lenQuery := path.GetWithMeta(d.input, d.nodes, pathStr)
	if idx < 0 {
		return Value{index: -1}
	}
	if lenQuery {
		return Value{doc: d, index: idx, length: true}
	}
	return Value{doc: d, index: idx}
}
