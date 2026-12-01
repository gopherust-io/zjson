package zjson

import (
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/gopherust-io/zjson/internal/escape"
)

// DecodeMapAnyAt decodes a JSON object at i into map[string]any.
// JSON null is not handled here; callers should check for 'n' first.
func DecodeMapAnyAt(data []byte, i int) (map[string]any, int, error) {
	return decodeMapAnyAt(data, i)
}

// AppendMapStringAny appends a JSON object for m with sorted keys.
// Nil map encodes as null. Values use AppendAny (shapes produced by Unmarshal).
func AppendMapStringAny(dst []byte, m map[string]any) ([]byte, error) {
	if m == nil {
		return append(dst, "null"...), nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	dst = append(dst, '{')
	for i, k := range keys {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = escape.AppendString(dst, k)
		dst = append(dst, ':')
		var err error
		dst, err = AppendAny(dst, m[k])
		if err != nil {
			return dst, err
		}
	}
	return append(dst, '}'), nil
}

// AppendAny appends JSON for dynamic values produced by map/slice any decode
// (nil, bool, float64, string, map[string]any, []any). Other types error.
func AppendAny(dst []byte, v any) ([]byte, error) {
	if v == nil {
		return append(dst, "null"...), nil
	}
	switch x := v.(type) {
	case bool:
		if x {
			return append(dst, "true"...), nil
		}
		return append(dst, "false"...), nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return dst, fmt.Errorf("zjson: unsupported float value")
		}
		return strconv.AppendFloat(dst, x, 'g', -1, 64), nil
	case string:
		return escape.AppendString(dst, x), nil
	case map[string]any:
		return AppendMapStringAny(dst, x)
	case []any:
		return appendSliceAny(dst, x)
	default:
		return dst, fmt.Errorf("zjson: unsupported any type %T", v)
	}
}

func appendSliceAny(dst []byte, s []any) ([]byte, error) {
	if s == nil {
		return append(dst, "null"...), nil
	}
	dst = append(dst, '[')
	for i, el := range s {
		if i > 0 {
			dst = append(dst, ',')
		}
		var err error
		dst, err = AppendAny(dst, el)
		if err != nil {
			return dst, err
		}
	}
	return append(dst, ']'), nil
}
