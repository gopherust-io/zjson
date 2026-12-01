package zjson

import (
	"fmt"
	"unsafe"

	"github.com/gopherust-io/zjson/internal/stream"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Pre-boxed bools so map/slice assigns do not allocate per value.
var (
	anyTrue  any = true
	anyFalse any = false
)

func unmarshalMapStringAny(data []byte, out *map[string]any) error {
	i := stream.SkipWS(data, 0)
	if i >= len(data) {
		return errTruncated
	}
	switch data[i] {
	case 'n':
		if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
			return fmt.Errorf("zjson: invalid null")
		}
		if j := stream.SkipWS(data, i+4); j < len(data) {
			return fmt.Errorf("zjson: trailing data")
		}
		*out = nil
		return nil
	case '{':
		m, end, err := decodeMapAnyAt(data, i)
		if err != nil {
			return err
		}
		if j := stream.SkipWS(data, end); j < len(data) {
			return fmt.Errorf("zjson: trailing data")
		}
		*out = m
		return nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal into Go map")
	}
}

func decodeMapAnyAt(data []byte, i int) (map[string]any, int, error) {
	if i >= len(data) || data[i] != '{' {
		return nil, i, errExpectObject
	}
	i++
	i = stream.SkipWS(data, i)
	if i < len(data) && data[i] == '}' {
		return make(map[string]any, 0), i + 1, nil
	}
	m := make(map[string]any, 8)
	for {
		i = stream.SkipWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return nil, i, errExpectKey
		}
		kend, ok := stream.SkipString(data, i)
		if !ok {
			return nil, i, errTruncated
		}
		key := aliasBytes(data[i+1 : kend-1])
		i = stream.SkipWS(data, kend)
		if i >= len(data) || data[i] != ':' {
			return nil, i, errExpectColon
		}
		i++
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return nil, i, errTruncated
		}
		var err error
		switch data[i] {
		case 'n':
			if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
				return nil, i, fmt.Errorf("zjson: invalid null")
			}
			m[key] = nil
			i += 4
		case 't':
			if i+4 > len(data) || data[i+1] != 'r' || data[i+2] != 'u' || data[i+3] != 'e' {
				return nil, i, fmt.Errorf("zjson: invalid bool")
			}
			m[key] = anyTrue
			i += 4
		case 'f':
			if i+5 > len(data) || data[i+1] != 'a' || data[i+2] != 'l' || data[i+3] != 's' || data[i+4] != 'e' {
				return nil, i, fmt.Errorf("zjson: invalid bool")
			}
			m[key] = anyFalse
			i += 5
		case '"':
			kend, ok = stream.SkipString(data, i)
			if !ok {
				return nil, i, errTruncated
			}
			var s string
			s, err = anyJSONString(data[i:kend])
			if err != nil {
				return nil, i, err
			}
			m[key] = s
			i = kend
		case '{':
			var child map[string]any
			child, i, err = decodeMapAnyAt(data, i)
			if err != nil {
				return nil, i, err
			}
			m[key] = child
		case '[':
			var child []any
			child, i, err = decodeSliceAnyAt(data, i)
			if err != nil {
				return nil, i, err
			}
			m[key] = child
		default:
			end := stream.SkipNumber(data, i)
			f, ok := FastFloat(data[i:end])
			if !ok {
				return nil, i, fmt.Errorf("zjson: invalid number")
			}
			m[key] = f
			i = end
		}
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return nil, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			return m, i + 1, nil
		default:
			return nil, i, errExpectComma
		}
	}
}

func decodeSliceAnyAt(data []byte, i int) ([]any, int, error) {
	if i >= len(data) || data[i] != '[' {
		return nil, i, errExpectArray
	}
	i++
	i = stream.SkipWS(data, i)
	if i < len(data) && data[i] == ']' {
		return make([]any, 0), i + 1, nil
	}
	s := make([]any, 0, 4)
	for {
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return nil, i, errTruncated
		}
		var err error
		switch data[i] {
		case 'n':
			if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
				return nil, i, fmt.Errorf("zjson: invalid null")
			}
			s = append(s, nil)
			i += 4
		case 't':
			if i+4 > len(data) || data[i+1] != 'r' || data[i+2] != 'u' || data[i+3] != 'e' {
				return nil, i, fmt.Errorf("zjson: invalid bool")
			}
			s = append(s, anyTrue)
			i += 4
		case 'f':
			if i+5 > len(data) || data[i+1] != 'a' || data[i+2] != 'l' || data[i+3] != 's' || data[i+4] != 'e' {
				return nil, i, fmt.Errorf("zjson: invalid bool")
			}
			s = append(s, anyFalse)
			i += 5
		case '"':
			kend, ok := stream.SkipString(data, i)
			if !ok {
				return nil, i, errTruncated
			}
			var str string
			str, err = anyJSONString(data[i:kend])
			if err != nil {
				return nil, i, err
			}
			s = append(s, str)
			i = kend
		case '{':
			var child map[string]any
			child, i, err = decodeMapAnyAt(data, i)
			if err != nil {
				return nil, i, err
			}
			s = append(s, child)
		case '[':
			var child []any
			child, i, err = decodeSliceAnyAt(data, i)
			if err != nil {
				return nil, i, err
			}
			s = append(s, child)
		default:
			end := stream.SkipNumber(data, i)
			f, ok := FastFloat(data[i:end])
			if !ok {
				return nil, i, fmt.Errorf("zjson: invalid number")
			}
			s = append(s, f)
			i = end
		}
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return nil, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case ']':
			return s, i + 1, nil
		default:
			return nil, i, errExpectComma
		}
	}
}

// anyJSONString returns a Go string for a JSON string literal. Unescaped
// content aliases raw (and thus the Unmarshal input); escaped content is copied.
func anyJSONString(raw []byte) (string, error) {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", fmt.Errorf("zjson: invalid string")
	}
	inner := raw[1 : len(raw)-1]
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			out, _, err := unescape.String(raw, nil)
			if err != nil {
				return "", err
			}
			return string(out), nil
		}
	}
	if len(inner) == 0 {
		return "", nil
	}
	return unsafe.String(unsafe.SliceData(inner), len(inner)), nil
}

func aliasBytes(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}
