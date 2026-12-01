// Package stream resolves JSON paths without building a full tape.
// Assumes well-formed JSON for the skip fast path (like gjson); malformed
// input yields a miss rather than a detailed parse error.
package stream

import (
	"strconv"

	"github.com/gopherust-io/zjson/internal/scan"
)

// Result is a zero-copy span into the input.
type Result struct {
	Start, End int
	Len        int
	Typ        Type
	Length     bool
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
		end, typ, ok := boundValue(data, i)
		if !ok {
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
		if len(seg) == 1 && seg[0] == '#' {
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
	end, typ, ok := boundValue(data, i)
	if !ok {
		return Result{}
	}
	return Result{Start: start, End: end, Typ: typ, OK: true}
}

func skipWS(data []byte, i int) int {
	return scan.SkipWS(data, i)
}

func boundValue(data []byte, i int) (int, Type, bool) {
	if i >= len(data) {
		return i, Invalid, false
	}
	switch data[i] {
	case '{':
		end, ok := skipContainer(data, i)
		return end, Object, ok
	case '[':
		end, ok := skipContainer(data, i)
		return end, Array, ok
	case '"':
		end, ok := skipString(data, i)
		return end, String, ok
	case 't':
		if i+4 <= len(data) && data[i+1] == 'r' && data[i+2] == 'u' && data[i+3] == 'e' {
			return i + 4, Bool, true
		}
	case 'f':
		if i+5 <= len(data) && data[i+1] == 'a' && data[i+2] == 'l' && data[i+3] == 's' && data[i+4] == 'e' {
			return i + 5, Bool, true
		}
	case 'n':
		if i+4 <= len(data) && data[i+1] == 'u' && data[i+2] == 'l' && data[i+3] == 'l' {
			return i + 4, Null, true
		}
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return skipNumber(data, i), Number, true
	}
	return i, Invalid, false
}

func skipValue(data []byte, i int) (int, bool) {
	end, _, ok := boundValue(data, i)
	return end, ok
}

func skipString(data []byte, i int) (int, bool) {
	end, _, err := scan.ScanString(data, i)
	if err != nil {
		return i, false
	}
	return end, true
}

func skipNumber(data []byte, i int) int {
	i++
	for i < len(data) {
		c := data[i]
		if (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
			i++
			continue
		}
		break
	}
	return i
}

// skipContainer skips {…} or […] with an iterative depth counter.
func skipContainer(data []byte, i int) (int, bool) {
	depth := 1
	i++
	for i < len(data) {
		c := data[i]
		if c == '"' {
			var ok bool
			i, ok = skipString(data, i)
			if !ok {
				return i, false
			}
			continue
		}
		if c == '{' || c == '[' {
			depth++
		} else if c == '}' || c == ']' {
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
		i++
	}
	return i, false
}

func findObjectKey(data []byte, i int, key string) (int, bool) {
	// i points at '{'
	i++
	i = skipWS(data, i)
	if i < len(data) && data[i] == '}' {
		return i, false
	}
	keyLen := len(key)
	for {
		i = skipWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return i, false
		}
		ks := i
		ke, ok := skipString(data, i)
		if !ok {
			return i, false
		}
		match := keyEqualLen(data[ks+1:ke-1], key, keyLen)
		i = skipWS(data, ke)
		if i >= len(data) || data[i] != ':' {
			return i, false
		}
		i++
		i = skipWS(data, i)
		if match {
			// First-wins (gjson-compatible): return value start immediately.
			return i, true
		}
		ve, ok := skipValue(data, i)
		if !ok {
			return i, false
		}
		i = skipWS(data, ve)
		if i >= len(data) {
			return i, false
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			return i, false
		default:
			return i, false
		}
	}
}

func findArrayIndex(data []byte, i int, want int) (int, bool) {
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
		var ok bool
		i, ok = skipValue(data, i)
		if !ok {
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
			i = skipWS(data, i)
			var ok bool
			i, ok = skipString(data, i)
			if !ok {
				return 0, i, false
			}
			i = skipWS(data, i)
			if i >= len(data) || data[i] != ':' {
				return 0, i, false
			}
			i++
			i = skipWS(data, i)
			i, ok = skipValue(data, i)
			if !ok {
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
			i = skipWS(data, i)
			var ok bool
			i, ok = skipValue(data, i)
			if !ok {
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

// keyEqualLen compares a JSON string body (no surrounding quotes) to key.
func keyEqualLen(inner []byte, key string, keyLen int) bool {
	if len(inner) == keyLen {
		for i := 0; i < keyLen; i++ {
			c := inner[i]
			if c == '\\' {
				return slowKeyEqual(inner, key)
			}
			if c != key[i] {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			return slowKeyEqual(inner, key)
		}
	}
	return false
}

func slowKeyEqual(inner []byte, key string) bool {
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
			return false
		}
		if j >= len(key) || key[j] != want {
			return false
		}
		j++
	}
	return j == len(key)
}
