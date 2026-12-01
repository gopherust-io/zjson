package zjson

import (
	"reflect"
	"strings"
	"sync"
)

type fieldInfo struct {
	name      string
	index     []int
	omitEmpty bool
	quoted    bool
}

type structFields struct {
	byName map[string]*fieldInfo
	list   []fieldInfo
}

var fieldCache sync.Map // reflect.Type -> *structFields

func cachedFields(t reflect.Type) *structFields {
	if v, ok := fieldCache.Load(t); ok {
		return v.(*structFields)
	}
	sf := buildFields(t)
	fieldCache.Store(t, sf)
	return sf
}

func buildFields(t reflect.Type) *structFields {
	sf := &structFields{byName: make(map[string]*fieldInfo)}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue // unexported
		}
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts := parseTag(tag)
		if name == "" {
			name = f.Name
		}
		fi := fieldInfo{
			index:     []int{i},
			name:      name,
			omitEmpty: opts.omitEmpty,
			quoted:    opts.quoted,
		}
		sf.list = append(sf.list, fi)
		sf.byName[name] = &sf.list[len(sf.list)-1]
	}
	return sf
}

type tagOpts struct {
	omitEmpty bool
	quoted    bool
}

func parseTag(tag string) (name string, opts tagOpts) {
	if tag == "" {
		return "", tagOpts{}
	}
	parts := strings.Split(tag, ",")
	name = parts[0]
	for _, p := range parts[1:] {
		switch p {
		case "omitempty":
			opts.omitEmpty = true
		case "string":
			opts.quoted = true
		}
	}
	return name, opts
}

func fieldByIndex(v reflect.Value, index []int) reflect.Value {
	for _, i := range index {
		if v.Kind() == reflect.Ptr {
			if v.IsNil() {
				if !v.CanSet() {
					return reflect.Value{}
				}
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}
		v = v.Field(i)
	}
	return v
}
