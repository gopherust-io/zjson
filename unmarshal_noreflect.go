//go:build zjson_noreflect

package zjson

import "fmt"

// ErrReflectDisabled is returned by UnmarshalReflect when built with -tags zjson_noreflect.
var ErrReflectDisabled = fmt.Errorf("zjson: UnmarshalReflect disabled (zjson_noreflect)")

// UnmarshalReflect is a stub under zjson_noreflect; use generated Unmarshaler types.
func UnmarshalReflect(data []byte, v any) error {
	_ = data
	_ = v
	return ErrReflectDisabled
}
