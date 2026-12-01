//go:build !zjson_noreflect

package zjson

import (
	"fmt"
	"reflect"
)

// UnmarshalReflect decodes with reflection and ignores Unmarshaler.
// Used by generated UnmarshalZJSON helpers for unsupported field kinds.
func UnmarshalReflect(data []byte, v any) error {
	if m, ok := v.(*map[string]any); ok {
		return unmarshalMapStringAny(data, m)
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("zjson: UnmarshalReflect(non-pointer %T)", v)
	}
	doc, err := Parse(data)
	if err != nil {
		return err
	}
	defer doc.Release()
	return decodeValue(doc.Root(), rv.Elem(), false)
}
