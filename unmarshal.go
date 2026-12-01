package zjson

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

// Unmarshal parses JSON and stores the result in v. v must be a non-nil pointer.
// Types implementing Unmarshaler are decoded via UnmarshalZJSON.
// *map[string]any uses a tape-free single-pass path.
func Unmarshal(data []byte, v any) error {
	if v == nil {
		return fmt.Errorf("zjson: Unmarshal(nil)")
	}
	if m, ok := v.(*map[string]any); ok {
		return unmarshalMapStringAny(data, m)
	}
	if o, ok := v.(*Object); ok {
		return unmarshalObject(data, o)
	}
	// Unmarshaler before reflect.ValueOf: ValueOf forces the pointee onto the
	// heap and adds a cold alloc for codegen types (MediumDoc 3→2).
	if u, ok := v.(Unmarshaler); ok {
		return u.UnmarshalZJSON(data)
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("zjson: Unmarshal(non-pointer %T)", v)
	}
	return UnmarshalReflect(data, v)
}

// unmarshalDecode is used by Decoder.Decode; useNumber maps JSON numbers into
// interface{} / map[string]any / []any as json.Number.
func unmarshalDecode(data []byte, v any, useNumber bool) error {
	if !useNumber {
		return Unmarshal(data, v)
	}
	if v == nil {
		return fmt.Errorf("zjson: Unmarshal(nil)")
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("zjson: Unmarshal(non-pointer %T)", v)
	}
	if u, ok := v.(Unmarshaler); ok {
		return u.UnmarshalZJSON(data)
	}
	doc, err := Parse(data)
	if err != nil {
		return err
	}
	defer doc.Release()
	return decodeValue(doc.Root(), rv.Elem(), true)
}

func decodeValue(jv Value, rv reflect.Value, useNumber bool) error {
	if !jv.Exists() {
		return fmt.Errorf("zjson: missing value")
	}
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			rv.Set(reflect.New(rv.Type().Elem()))
		}
		// Prefer hooks on pointer before descending.
		raw := jv.JSONRaw()
		if ok, err := tryZJSONUnmarshaler(rv, raw); ok {
			return err
		}
		if ok, err := tryJSONUnmarshaler(rv, raw); ok {
			return err
		}
		rv = rv.Elem()
	}
	raw := jv.JSONRaw()
	if ok, err := tryZJSONUnmarshaler(rv, raw); ok {
		return err
	}
	if ok, err := tryJSONUnmarshaler(rv, raw); ok {
		return err
	}
	if !rv.CanSet() && rv.Kind() != reflect.Map && rv.Kind() != reflect.Interface {
		// maps/interfaces handled below; other unsettable is error
		if rv.Kind() != reflect.Slice {
			return fmt.Errorf("zjson: cannot set %s", rv.Type())
		}
	}

	switch rv.Kind() {
	case reflect.Interface:
		if rv.NumMethod() != 0 {
			return fmt.Errorf("zjson: unsupported type %s", rv.Type())
		}
		if jv.Type() == TypeNull {
			rv.Set(reflect.Zero(rv.Type()))
			return nil
		}
		iv, err := decodeAny(jv, useNumber)
		if err != nil {
			return err
		}
		if iv == nil {
			rv.Set(reflect.Zero(rv.Type()))
		} else {
			rv.Set(reflect.ValueOf(iv))
		}
		return nil
	case reflect.Bool:
		return decodeBool(jv, rv)
	case reflect.String:
		return decodeString(jv, rv)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return decodeInt(jv, rv)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return decodeUint(jv, rv)
	case reflect.Float32, reflect.Float64:
		return decodeFloat(jv, rv)
	case reflect.Struct:
		return decodeStruct(jv, rv, useNumber)
	case reflect.Map:
		return decodeMap(jv, rv, useNumber)
	case reflect.Slice:
		return decodeSlice(jv, rv, useNumber)
	case reflect.Array:
		return decodeArray(jv, rv, useNumber)
	default:
		return fmt.Errorf("zjson: unsupported type %s", rv.Type())
	}
}

func decodeAny(jv Value, useNumber bool) (any, error) {
	switch jv.Type() {
	case TypeNull:
		return nil, nil
	case TypeBool:
		b, ok := jv.Bool()
		if !ok {
			return nil, fmt.Errorf("zjson: invalid bool")
		}
		return b, nil
	case TypeNumber:
		if useNumber {
			return json.Number(string(jv.JSONRaw())), nil
		}
		f, ok := jv.Float()
		if !ok {
			return nil, fmt.Errorf("zjson: invalid number")
		}
		return f, nil
	case TypeString:
		return jv.String(), nil
	case TypeObject:
		m := make(map[string]any, jv.Len())
		var err error
		jv.ForEachObject(func(key string, val Value) bool {
			var v any
			v, err = decodeAny(val, useNumber)
			if err != nil {
				return false
			}
			m[key] = v
			return true
		})
		return m, err
	case TypeArray:
		a := make([]any, 0, jv.Len())
		var err error
		jv.ForEachArray(func(_ int, elem Value) bool {
			var v any
			v, err = decodeAny(elem, useNumber)
			if err != nil {
				return false
			}
			a = append(a, v)
			return true
		})
		return a, err
	default:
		return nil, fmt.Errorf("zjson: invalid value")
	}
}

func decodeBool(jv Value, rv reflect.Value) error {
	if jv.Type() == TypeNull {
		rv.SetBool(false)
		return nil
	}
	if jv.Type() == TypeString {
		s := jv.String()
		b, err := strconv.ParseBool(s)
		if err != nil {
			return fmt.Errorf("zjson: cannot unmarshal string into Go bool")
		}
		rv.SetBool(b)
		return nil
	}
	b, ok := jv.Bool()
	if !ok {
		return fmt.Errorf("zjson: cannot unmarshal %s into Go bool", jv.Type())
	}
	rv.SetBool(b)
	return nil
}

func decodeString(jv Value, rv reflect.Value) error {
	if jv.Type() == TypeNull {
		rv.SetString("")
		return nil
	}
	switch jv.Type() {
	case TypeString:
		rv.SetString(jv.String())
		return nil
	case TypeNumber, TypeBool:
		rv.SetString(string(jv.Raw()))
		return nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal %s into Go string", jv.Type())
	}
}

func decodeInt(jv Value, rv reflect.Value) error {
	if jv.Type() == TypeNull {
		rv.SetInt(0)
		return nil
	}
	var n int64
	var ok bool
	switch jv.Type() {
	case TypeNumber:
		n, ok = jv.Int()
		if !ok {
			// try float trunc
			f, fok := jv.Float()
			if !fok {
				return fmt.Errorf("zjson: invalid number")
			}
			n = int64(f)
			ok = true
		}
	case TypeString:
		var err error
		n, err = strconv.ParseInt(jv.String(), 10, 64)
		ok = err == nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal %s into Go int", jv.Type())
	}
	if !ok {
		return fmt.Errorf("zjson: cannot unmarshal into %s", rv.Type())
	}
	if rv.OverflowInt(n) {
		return fmt.Errorf("zjson: value overflow %s", rv.Type())
	}
	rv.SetInt(n)
	return nil
}

func decodeUint(jv Value, rv reflect.Value) error {
	if jv.Type() == TypeNull {
		rv.SetUint(0)
		return nil
	}
	var n uint64
	var ok bool
	switch jv.Type() {
	case TypeNumber:
		n, ok = jv.Uint()
		if !ok {
			f, fok := jv.Float()
			if !fok || f < 0 {
				return fmt.Errorf("zjson: invalid number")
			}
			n = uint64(f)
			ok = true
		}
	case TypeString:
		var err error
		n, err = strconv.ParseUint(jv.String(), 10, 64)
		ok = err == nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal %s into Go uint", jv.Type())
	}
	if !ok {
		return fmt.Errorf("zjson: cannot unmarshal into %s", rv.Type())
	}
	if rv.OverflowUint(n) {
		return fmt.Errorf("zjson: value overflow %s", rv.Type())
	}
	rv.SetUint(n)
	return nil
}

func decodeFloat(jv Value, rv reflect.Value) error {
	if jv.Type() == TypeNull {
		rv.SetFloat(0)
		return nil
	}
	var f float64
	var ok bool
	switch jv.Type() {
	case TypeNumber:
		f, ok = jv.Float()
	case TypeString:
		var err error
		f, err = strconv.ParseFloat(jv.String(), 64)
		ok = err == nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal %s into Go float", jv.Type())
	}
	if !ok {
		return fmt.Errorf("zjson: cannot unmarshal into %s", rv.Type())
	}
	if rv.OverflowFloat(f) {
		return fmt.Errorf("zjson: value overflow %s", rv.Type())
	}
	rv.SetFloat(f)
	return nil
}

func decodeStruct(jv Value, rv reflect.Value, useNumber bool) error {
	if jv.Type() == TypeNull {
		rv.Set(reflect.Zero(rv.Type()))
		return nil
	}
	if jv.Type() != TypeObject {
		return fmt.Errorf("zjson: cannot unmarshal %s into Go struct", jv.Type())
	}
	fields := cachedFields(rv.Type())
	var err error
	jv.ForEachObject(func(key string, val Value) bool {
		fi, ok := fields.byName[key]
		if !ok {
			return true
		}
		fv := fieldByIndex(rv, fi.index)
		if !fv.IsValid() || !fv.CanSet() && fv.Kind() != reflect.Pointer {
			return true
		}
		if fi.quoted && val.Type() == TypeString {
			err = decodeQuoted(val.String(), fv)
			return err == nil
		}
		err = decodeValue(val, fv, useNumber)
		return err == nil
	})
	return err
}

func decodeQuoted(s string, rv reflect.Value) error {
	switch rv.Kind() {
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		rv.SetBool(b)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return err
		}
		rv.SetInt(n)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return err
		}
		rv.SetUint(n)
		return nil
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		rv.SetFloat(f)
		return nil
	case reflect.String:
		rv.SetString(s)
		return nil
	default:
		return fmt.Errorf("zjson: ,string into %s", rv.Type())
	}
}

func decodeMap(jv Value, rv reflect.Value, useNumber bool) error {
	if jv.Type() == TypeNull {
		rv.Set(reflect.Zero(rv.Type()))
		return nil
	}
	if jv.Type() != TypeObject {
		return fmt.Errorf("zjson: cannot unmarshal %s into Go map", jv.Type())
	}
	if rv.Type().Key().Kind() != reflect.String {
		return fmt.Errorf("zjson: map key must be string")
	}
	if rv.IsNil() {
		rv.Set(reflect.MakeMap(rv.Type()))
	}
	elemType := rv.Type().Elem()
	var err error
	jv.ForEachObject(func(key string, val Value) bool {
		elem := reflect.New(elemType).Elem()
		err = decodeValue(val, elem, useNumber)
		if err != nil {
			return false
		}
		rv.SetMapIndex(reflect.ValueOf(key), elem)
		return true
	})
	return err
}

func decodeSlice(jv Value, rv reflect.Value, useNumber bool) error {
	if jv.Type() == TypeNull {
		rv.Set(reflect.Zero(rv.Type()))
		return nil
	}
	// []byte special-case: JSON string
	if rv.Type().Elem().Kind() == reflect.Uint8 && jv.Type() == TypeString {
		rv.SetBytes([]byte(jv.String()))
		return nil
	}
	if jv.Type() != TypeArray {
		return fmt.Errorf("zjson: cannot unmarshal %s into Go slice", jv.Type())
	}
	n := jv.Len()
	slice := reflect.MakeSlice(rv.Type(), n, n)
	var err error
	jv.ForEachArray(func(i int, elem Value) bool {
		err = decodeValue(elem, slice.Index(i), useNumber)
		return err == nil
	})
	if err != nil {
		return err
	}
	rv.Set(slice)
	return nil
}

func decodeArray(jv Value, rv reflect.Value, useNumber bool) error {
	if jv.Type() == TypeNull {
		rv.Set(reflect.Zero(rv.Type()))
		return nil
	}
	if jv.Type() != TypeArray {
		return fmt.Errorf("zjson: cannot unmarshal %s into Go array", jv.Type())
	}
	n := jv.Len()
	if n > rv.Len() {
		n = rv.Len()
	}
	var err error
	jv.ForEachArray(func(i int, elem Value) bool {
		if i >= n {
			return false
		}
		err = decodeValue(elem, rv.Index(i), useNumber)
		return err == nil
	})
	return err
}
