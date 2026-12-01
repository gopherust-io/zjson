package zjson

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"

	"github.com/gopherust-io/zjson/internal/escape"
)

// Marshal returns the JSON encoding of v.
func Marshal(v any) ([]byte, error) {
	return AppendMarshal(nil, v)
}

// AppendMarshal appends the JSON encoding of v to dst.
func AppendMarshal(dst []byte, v any) ([]byte, error) {
	if m, ok := v.(Marshaler); ok {
		return m.AppendMarshalZJSON(growMarshalBuf(dst))
	}
	dst = growMarshalBuf(dst)
	switch x := v.(type) {
	case Object:
		return appendMarshalObject(dst, &x)
	case *Object:
		return appendMarshalObject(dst, x)
	case Array:
		return appendMarshalArray(dst, &x)
	case *Array:
		return appendMarshalArray(dst, x)
	case Node:
		return appendMarshalValue(dst, x)
	}
	// Pointer to Marshaler
	rv := reflect.ValueOf(v)
	if rv.IsValid() && rv.Kind() == reflect.Pointer && !rv.IsNil() {
		if m, ok := rv.Interface().(Marshaler); ok {
			return m.AppendMarshalZJSON(dst)
		}
	}
	e := &encoder{ptrSeen: make(map[uintptr]struct{})}
	return e.encode(dst, rv)
}

// growMarshalBuf ensures a non-trivial capacity so append-heavy encoders
// do not pay repeated growslice allocations from a nil/empty dst.
func growMarshalBuf(dst []byte) []byte {
	if cap(dst) >= 256 {
		return dst
	}
	n := make([]byte, len(dst), 512)
	copy(n, dst)
	return n
}

type encoder struct {
	ptrSeen map[uintptr]struct{}
}

func (e *encoder) encode(dst []byte, rv reflect.Value) ([]byte, error) {
	if !rv.IsValid() {
		return append(dst, "null"...), nil
	}
	// Interface unwrap
	for {
		if rv.Kind() == reflect.Interface || rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				return append(dst, "null"...), nil
			}
			if rv.Kind() == reflect.Pointer {
				ptr := rv.Pointer()
				if _, ok := e.ptrSeen[ptr]; ok {
					return dst, fmt.Errorf("zjson: unsupported value: encountered a cycle")
				}
				e.ptrSeen[ptr] = struct{}{}
				defer delete(e.ptrSeen, ptr)
				if out, ok, err := tryZJSONMarshaler(rv, dst); ok {
					return out, err
				}
				if b, ok, err := tryJSONMarshaler(rv); ok {
					if err != nil {
						return dst, err
					}
					return append(dst, b...), nil
				}
			}
			rv = rv.Elem()
			continue
		}
		break
	}
	if out, ok, err := tryZJSONMarshaler(rv, dst); ok {
		return out, err
	}
	if b, ok, err := tryJSONMarshaler(rv); ok {
		if err != nil {
			return dst, err
		}
		return append(dst, b...), nil
	}

	switch rv.Kind() {
	case reflect.Bool:
		if rv.Bool() {
			return append(dst, "true"...), nil
		}
		return append(dst, "false"...), nil
	case reflect.String:
		return escape.AppendString(dst, rv.String()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.AppendInt(dst, rv.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.AppendUint(dst, rv.Uint(), 10), nil
	case reflect.Float32:
		return appendFloat(dst, rv.Float(), 32)
	case reflect.Float64:
		return appendFloat(dst, rv.Float(), 64)
	case reflect.Struct:
		return e.encodeStruct(dst, rv)
	case reflect.Map:
		return e.encodeMap(dst, rv)
	case reflect.Slice:
		return e.encodeSlice(dst, rv)
	case reflect.Array:
		return e.encodeArray(dst, rv)
	default:
		return dst, fmt.Errorf("zjson: unsupported type %s", rv.Type())
	}
}

func appendFloat(dst []byte, f float64, bitSize int) ([]byte, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return dst, fmt.Errorf("zjson: unsupported float value")
	}
	return strconv.AppendFloat(dst, f, 'g', -1, bitSize), nil
}

func (e *encoder) encodeStruct(dst []byte, rv reflect.Value) ([]byte, error) {
	fields := cachedFields(rv.Type())
	dst = append(dst, '{')
	first := true
	for i := range fields.list {
		fi := &fields.list[i]
		fv := fieldByIndex(rv, fi.index)
		if !fv.IsValid() {
			continue
		}
		if fi.omitEmpty && isEmptyValue(fv) {
			continue
		}
		if !first {
			dst = append(dst, ',')
		}
		first = false
		dst = escape.AppendString(dst, fi.name)
		dst = append(dst, ':')
		var err error
		if fi.quoted {
			dst, err = e.encodeQuoted(dst, fv)
		} else {
			dst, err = e.encode(dst, fv)
		}
		if err != nil {
			return dst, err
		}
	}
	dst = append(dst, '}')
	return dst, nil
}

func (e *encoder) encodeQuoted(dst []byte, rv reflect.Value) ([]byte, error) {
	var inner []byte
	var err error
	inner, err = e.encode(nil, rv)
	if err != nil {
		return dst, err
	}
	return escape.AppendString(dst, string(inner)), nil
}

func (e *encoder) encodeMap(dst []byte, rv reflect.Value) ([]byte, error) {
	if rv.IsNil() {
		return append(dst, "null"...), nil
	}
	if rv.Type().Key().Kind() != reflect.String {
		return dst, fmt.Errorf("zjson: map key must be string")
	}
	keys := rv.MapKeys()
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].String() < keys[j].String()
	})
	dst = append(dst, '{')
	for i, k := range keys {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = escape.AppendString(dst, k.String())
		dst = append(dst, ':')
		var err error
		dst, err = e.encode(dst, rv.MapIndex(k))
		if err != nil {
			return dst, err
		}
	}
	dst = append(dst, '}')
	return dst, nil
}

func (e *encoder) encodeSlice(dst []byte, rv reflect.Value) ([]byte, error) {
	if rv.IsNil() {
		return append(dst, "null"...), nil
	}
	if rv.Type().Elem().Kind() == reflect.Uint8 {
		return escape.AppendString(dst, string(rv.Bytes())), nil
	}
	dst = append(dst, '[')
	for i := 0; i < rv.Len(); i++ {
		if i > 0 {
			dst = append(dst, ',')
		}
		var err error
		dst, err = e.encode(dst, rv.Index(i))
		if err != nil {
			return dst, err
		}
	}
	dst = append(dst, ']')
	return dst, nil
}

func (e *encoder) encodeArray(dst []byte, rv reflect.Value) ([]byte, error) {
	dst = append(dst, '[')
	for i := 0; i < rv.Len(); i++ {
		if i > 0 {
			dst = append(dst, ',')
		}
		var err error
		dst, err = e.encode(dst, rv.Index(i))
		if err != nil {
			return dst, err
		}
	}
	dst = append(dst, ']')
	return dst, nil
}

func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	}
	return false
}
