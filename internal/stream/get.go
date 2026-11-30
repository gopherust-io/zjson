// Package stream resolves JSON paths without building a full tape.
package stream

import (
	"strconv"
)

// Result is a zero-copy span into the input.
type Result struct {
	Start, End int
	Typ        Type
	Len        int  // set when Length is true
	Length     bool // path ended with #
	OK         bool
}

// Type mirrors JSON kinds used by stream results.
type Type uint8

const (
	Invalid Type = iota
	Null
	Bool
	Number
	String
	Object
	Array
)

// Get finds path in data. On miss, OK is false.
func Get(data []byte, path string) Result {
	if len(data) == 0 {
		return Result{}
	}
	i := skipWS(data, 0)
	if i >= len(data) {
		return Result{}
	}
	if path == "" {
		start := i
		end, typ, err := boundValue(data, i)
		if err != nil {
			return Result{}
		}
		return Result{Start: start, End: end, Typ: typ, OK: true}
	}
	return walkPath(data, i, path)
}

func walkPath(data []byte, i int, path string) Result {
	ps, pe := 0, 0
	for ps < len(path) {
		for pe < len(path) && path[pe] != '.' {
			pe++
		}
		if pe == ps {
			return Result{}
		}
		seg := path[ps:pe]
		last := pe >= len(path)
		i = skipWS(data, i)
		if i >= len(data) {
			return Result{}
		}
		if seg == "#" {
			if !last {
				return Result{}
			}
			n, _, ok := countContainer(data, i)
			if !ok {
				return Result{}
			}
			return Result{Start: i, End: i, Typ: Number, Len: n, Length: true, OK: true}
		}
		switch data[i] {
		case '{':
			pos, ok := findObjectKey(data, i, seg)
			if !ok {
				return Result{}
			}
			i = pos
		case '[':
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 {
				return Result{}
			}
			pos, ok := findArrayIndex(data, i, idx)
			if !ok {
				return Result{}
			}
			i = pos
		default:
			return Result{}
		}
		if last {
			break
		}
		pe++
		ps = pe
	}
	i = skipWS(data, i)
	start := i
	end, typ, err := boundValue(data, i)
	if err != nil {
		return Result{}
	}
	return Result{Start: start, End: end, Typ: typ, OK: true}
}

func skipWS(data []byte, i int) int {
	for i < len(data) {
		switch data[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

func boundValue(data []byte, i int) (int, Type, error) {
	if i >= len(data) {
		return i, Invalid, errUnexpected
	}
	switch data[i] {
	case '{':
		end, err := skipObject(data, i)
		return end, Object, err
	case '[':
		end, err := skipArray(data, i)
		return end, Array, err
	case '"':
		end, err := skipString(data, i)
		return end, String, err
	case 't':
		if matchLiteral(data, i, "true") {
			return i + 4, Bool, nil
		}
	case 'f':
		if matchLiteral(data, i, "false") {
			return i + 5, Bool, nil
		}
	case 'n':
		if matchLiteral(data, i, "null") {
			return i + 4, Null, nil
		}
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		end, err := skipNumber(data, i)
		return end, Number, err
	}
	return i, Invalid, errUnexpected
}

func skipValue(data []byte, i int) (int, error) {
	end, _, err := boundValue(data, i)
	return end, err
}

func matchLiteral(data []byte, i int, lit string) bool {
	if i+len(lit) > len(data) {
		return false
	}
	for j := 0; j < len(lit); j++ {
		if data[i+j] != lit[j] {
			return false
		}
	}
	return true
}

func skipString(data []byte, i int) (int, error) {
	if i >= len(data) || data[i] != '"' {
		return i, errUnexpected
	}
	i++
	for i < len(data) {
		c := data[i]
		if c == '"' {
			return i + 1, nil
		}
		if c == '\\' {
			i += 2
			continue
		}
		if c < 0x20 {
			return i, errUnexpected
		}
		i++
	}
	return i, errUnexpected
}

func skipNumber(data []byte, i int) (int, error) {
	start := i
	if data[i] == '-' {
		i++
	}
	if i >= len(data) {
		return start, errUnexpected
	}
	if data[i] == '0' {
		i++
	} else if data[i] >= '1' && data[i] <= '9' {
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	} else {
		return start, errUnexpected
	}
	if i < len(data) && data[i] == '.' {
		i++
		if i >= len(data) || data[i] < '0' || data[i] > '9' {
			return start, errUnexpected
		}
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}
	if i < len(data) && (data[i] == 'e' || data[i] == 'E') {
		i++
		if i < len(data) && (data[i] == '+' || data[i] == '-') {
			i++
		}
		if i >= len(data) || data[i] < '0' || data[i] > '9' {
			return start, errUnexpected
		}
		for i < len(data) && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}
	return i, nil
}

func skipObject(data []byte, i int) (int, error) {
	if data[i] != '{' {
		return i, errUnexpected
	}
	i++
	i = skipWS(data, i)
	if i < len(data) && data[i] == '}' {
		return i + 1, nil
	}
	for {
		i = skipWS(data, i)
		var err error
		i, err = skipString(data, i)
		if err != nil {
			return i, err
		}
		i = skipWS(data, i)
		if i >= len(data) || data[i] != ':' {
			return i, errUnexpected
		}
		i++
		i = skipWS(data, i)
		i, err = skipValue(data, i)
		if err != nil {
			return i, err
		}
		i = skipWS(data, i)
		if i >= len(data) {
			return i, errUnexpected
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			return i + 1, nil
		default:
			return i, errUnexpected
		}
	}
}

func skipArray(data []byte, i int) (int, error) {
	if data[i] != '[' {
		return i, errUnexpected
	}
	i++
	i = skipWS(data, i)
	if i < len(data) && data[i] == ']' {
		return i + 1, nil
	}
	for {
		var err error
		i = skipWS(data, i)
		i, err = skipValue(data, i)
		if err != nil {
			return i, err
		}
		i = skipWS(data, i)
		if i >= len(data) {
			return i, errUnexpected
		}
		switch data[i] {
		case ',':
			i++
		case ']':
			return i + 1, nil
		default:
			return i, errUnexpected
		}
	}
}

func findObjectKey(data []byte, i int, key string) (int, bool) {
	if data[i] != '{' {
		return i, false
	}
	i++
	i = skipWS(data, i)
	if i < len(data) && data[i] == '}' {
		return i, false
	}
	last := -1
	for {
		i = skipWS(data, i)
		ks := i
		ke, err := skipString(data, i)
		if err != nil {
			return i, false
		}
		match := keyEqual(data[ks:ke], key)
		i = skipWS(data, ke)
		if i >= len(data) || data[i] != ':' {
			return i, false
		}
		i++
		i = skipWS(data, i)
		vs := i
		ve, err := skipValue(data, i)
		if err != nil {
			return i, false
		}
		if match {
			last = vs
		}
		i = skipWS(data, ve)
		if i >= len(data) {
			return i, false
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			if last < 0 {
				return i, false
			}
			return last, true
		default:
			return i, false
		}
	}
}

func findArrayIndex(data []byte, i int, want int) (int, bool) {
	if data[i] != '[' {
		return i, false
	}
	i++
	i = skipWS(data, i)
	if i < len(data) && data[i] == ']' {
		return i, false
	}
	idx := 0
	for {
		i = skipWS(data, i)
		if idx == want {
			return i, true
		}
		var err error
		i, err = skipValue(data, i)
		if err != nil {
			return i, false
		}
		idx++
		i = skipWS(data, i)
		if i >= len(data) {
			return i, false
		}
		switch data[i] {
		case ',':
			i++
		case ']':
			return i, false
		default:
			return i, false
		}
	}
}

func countContainer(data []byte, i int) (int, int, bool) {
	i = skipWS(data, i)
	if i >= len(data) {
		return 0, i, false
	}
	switch data[i] {
	case '{':
		n := 0
		i++
		i = skipWS(data, i)
		if i < len(data) && data[i] == '}' {
			return 0, i + 1, true
		}
		for {
			var err error
			i = skipWS(data, i)
			i, err = skipString(data, i)
			if err != nil {
				return 0, i, false
			}
			i = skipWS(data, i)
			if i >= len(data) || data[i] != ':' {
				return 0, i, false
			}
			i++
			i = skipWS(data, i)
			i, err = skipValue(data, i)
			if err != nil {
				return 0, i, false
			}
			n++
			i = skipWS(data, i)
			if i >= len(data) {
				return 0, i, false
			}
			switch data[i] {
			case ',':
				i++
			case '}':
				return n, i + 1, true
			default:
				return 0, i, false
			}
		}
	case '[':
		n := 0
		i++
		i = skipWS(data, i)
		if i < len(data) && data[i] == ']' {
			return 0, i + 1, true
		}
		for {
			var err error
			i = skipWS(data, i)
			i, err = skipValue(data, i)
			if err != nil {
				return 0, i, false
			}
			n++
			i = skipWS(data, i)
			if i >= len(data) {
				return 0, i, false
			}
			switch data[i] {
			case ',':
				i++
			case ']':
				return n, i + 1, true
			default:
				return 0, i, false
			}
		}
	default:
		return 0, i, false
	}
}

func keyEqual(jsonStr []byte, key string) bool {
	if len(jsonStr) < 2 || jsonStr[0] != '"' || jsonStr[len(jsonStr)-1] != '"' {
		return false
	}
	inner := jsonStr[1 : len(jsonStr)-1]
	for _, c := range inner {
		if c == '\\' {
			return slowKeyEqual(inner, key)
		}
	}
	return string(inner) == key
}

func slowKeyEqual(inner []byte, key string) bool {
	// Compare with minimal unescape for common escapes.
	j := 0
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c != '\\' {
			if j >= len(key) || key[j] != c {
				return false
			}
			j++
			continue
		}
		i++
		if i >= len(inner) {
			return false
		}
		var want byte
		switch inner[i] {
		case '"', '\\', '/':
			want = inner[i]
		case 'n':
			want = '\n'
		case 't':
			want = '\t'
		case 'r':
			want = '\r'
		case 'b':
			want = '\b'
		case 'f':
			want = '\f'
		default:
			return false // \u keys: fall back via full compare in path package; rare
		}
		if j >= len(key) || key[j] != want {
			return false
		}
		j++
	}
	return j == len(key)
}

type streamError struct{}

func (streamError) Error() string { return "stream" }

var errUnexpected = streamError{}
