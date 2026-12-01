package zjson

import (
	"encoding/json"
	"reflect"
)

func tryJSONUnmarshaler(rv reflect.Value, data []byte) (handled bool, err error) {
	u, ok := asJSONUnmarshaler(rv)
	if !ok {
		return false, nil
	}
	return true, u.UnmarshalJSON(data)
}

func asJSONUnmarshaler(rv reflect.Value) (json.Unmarshaler, bool) {
	if !rv.IsValid() {
		return nil, false
	}
	if u, ok := rv.Interface().(json.Unmarshaler); ok {
		return u, true
	}
	if rv.Kind() != reflect.Pointer && rv.CanAddr() {
		if u, ok := rv.Addr().Interface().(json.Unmarshaler); ok {
			return u, true
		}
	}
	return nil, false
}

func tryZJSONUnmarshaler(rv reflect.Value, data []byte) (handled bool, err error) {
	if u, ok := asZJSONUnmarshaler(rv); ok {
		return true, u.UnmarshalZJSON(data)
	}
	return false, nil
}

func asZJSONUnmarshaler(rv reflect.Value) (Unmarshaler, bool) {
	if !rv.IsValid() {
		return nil, false
	}
	if u, ok := rv.Interface().(Unmarshaler); ok {
		return u, true
	}
	if rv.Kind() != reflect.Pointer && rv.CanAddr() {
		if u, ok := rv.Addr().Interface().(Unmarshaler); ok {
			return u, true
		}
	}
	return nil, false
}

func tryJSONMarshaler(rv reflect.Value) (data []byte, handled bool, err error) {
	m, ok := asJSONMarshaler(rv)
	if !ok {
		return nil, false, nil
	}
	b, err := m.MarshalJSON()
	return b, true, err
}

func asJSONMarshaler(rv reflect.Value) (json.Marshaler, bool) {
	if !rv.IsValid() {
		return nil, false
	}
	if m, ok := rv.Interface().(json.Marshaler); ok {
		return m, true
	}
	if rv.Kind() != reflect.Pointer && rv.CanAddr() {
		if m, ok := rv.Addr().Interface().(json.Marshaler); ok {
			return m, true
		}
	}
	return nil, false
}

func tryZJSONMarshaler(rv reflect.Value, dst []byte) (out []byte, handled bool, err error) {
	if m, ok := asZJSONMarshaler(rv); ok {
		b, err := m.AppendMarshalZJSON(dst)
		return b, true, err
	}
	return dst, false, nil
}

func asZJSONMarshaler(rv reflect.Value) (Marshaler, bool) {
	if !rv.IsValid() {
		return nil, false
	}
	if m, ok := rv.Interface().(Marshaler); ok {
		return m, true
	}
	if rv.Kind() != reflect.Pointer && rv.CanAddr() {
		if m, ok := rv.Addr().Interface().(Marshaler); ok {
			return m, true
		}
	}
	return nil, false
}
