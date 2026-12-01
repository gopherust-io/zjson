package zjson

import (
	"errors"
	"strconv"
	"unsafe"

	"github.com/gopherust-io/zjson/internal/scan"
	"github.com/gopherust-io/zjson/internal/stream"
	"github.com/gopherust-io/zjson/internal/unescape"
)

var (
	// Exported for generated codecs.
	ErrExpectObject = errors.New("zjson: expected object")
	ErrExpectArray  = errors.New("zjson: expected array")
	ErrExpectKey    = errors.New("zjson: expected object key")
	ErrExpectColon  = errors.New("zjson: expected ':'")
	ErrTruncated     = errors.New("zjson: truncated JSON")
	ErrExpectComma   = errors.New("zjson: expected ',' or end")
	ErrUnknownField  = errors.New("zjson: unknown field")

	errExpectObject = ErrExpectObject
	errExpectArray  = ErrExpectArray
	errExpectKey    = ErrExpectKey
	errExpectColon  = ErrExpectColon
	errTruncated    = ErrTruncated
	errExpectComma  = ErrExpectComma
)

// ObjectStart skips leading WS and '{' on a JSON object. Returns position after '{'.
func ObjectStart(data []byte) (int, error) {
	i := stream.SkipWS(data, 0)
	if i >= len(data) || data[i] != '{' {
		return 0, errExpectObject
	}
	return i + 1, nil
}

// ObjectNext reads the next key/value from pos (after '{' or after a previous ',').
// When done, next is past '}' and key/val are nil.
// After the last field, next points at '}' so the following call returns done.
func ObjectNext(data []byte, pos int) (key, val []byte, next int, done bool, err error) {
	i := stream.SkipWS(data, pos)
	if i >= len(data) {
		return nil, nil, i, false, errTruncated
	}
	if data[i] == '}' {
		return nil, nil, i + 1, true, nil
	}
	if data[i] != '"' {
		return nil, nil, i, false, errExpectKey
	}
	kend, err := stream.BoundValue(data, i, true)
	if err != nil {
		return nil, nil, i, false, err
	}
	key = data[i+1 : kend-1]
	i = stream.SkipWS(data, kend)
	if i >= len(data) || data[i] != ':' {
		return nil, nil, i, false, errExpectColon
	}
	i++
	i = stream.SkipWS(data, i)
	vend, err := stream.BoundValue(data, i, true)
	if err != nil {
		return nil, nil, i, false, err
	}
	val = data[i:vend]
	i = stream.SkipWS(data, vend)
	if i >= len(data) {
		return nil, nil, i, false, errTruncated
	}
	switch data[i] {
	case ',':
		return key, val, i + 1, false, nil
	case '}':
		return key, val, i, false, nil
	default:
		return nil, nil, i, false, errExpectComma
	}
}

// ArrayStart skips leading WS and '[' on a JSON array. Returns position after '['.
func ArrayStart(data []byte) (int, error) {
	i := stream.SkipWS(data, 0)
	if i >= len(data) || data[i] != '[' {
		return 0, errExpectArray
	}
	return i + 1, nil
}

// ArrayNext reads the next element from pos (after '[' or after a previous ',').
// When done, next is past ']' and elem is nil.
// After the last element, next points at ']' so the following call returns done.
func ArrayNext(data []byte, pos int) (elem []byte, next int, done bool, err error) {
	i := stream.SkipWS(data, pos)
	if i >= len(data) {
		return nil, i, false, errTruncated
	}
	if data[i] == ']' {
		return nil, i + 1, true, nil
	}
	end, err := stream.BoundValue(data, i, true)
	if err != nil {
		return nil, i, false, err
	}
	elem = data[i:end]
	i = stream.SkipWS(data, end)
	if i >= len(data) {
		return nil, i, false, errTruncated
	}
	switch data[i] {
	case ',':
		return elem, i + 1, false, nil
	case ']':
		return elem, i, false, nil
	default:
		return nil, i, false, errExpectComma
	}
}

// ScanObject walks a JSON object in data (must start at '{') and calls fn for
// each key/value raw span (key is unquoted bytes; val is full JSON encoding).
// fn returning false stops the walk with no error.
func ScanObject(data []byte, fn func(key, val []byte) bool) error {
	pos, err := ObjectStart(data)
	if err != nil {
		return err
	}
	for {
		key, val, next, done, err := ObjectNext(data, pos)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if !fn(key, val) {
			return nil
		}
		pos = next
	}
}

// ScanArray walks a JSON array and calls fn for each element raw span.
func ScanArray(data []byte, fn func(i int, elem []byte) bool) error {
	pos, err := ArrayStart(data)
	if err != nil {
		return err
	}
	idx := 0
	for {
		elem, next, done, err := ArrayNext(data, pos)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		if !fn(idx, elem) {
			return nil
		}
		idx++
		pos = next
	}
}

// FastString decodes a JSON string literal to a Go string without copying when
// there are no escapes (aliases raw[1:len-1]). On scan/unescape error returns "".
func FastString(raw []byte) string {
	if len(raw) < 2 || raw[0] != '"' {
		return ""
	}
	end, flags, err := scan.ScanString(raw, 0)
	if err != nil || end != len(raw) {
		return ""
	}
	return StringFromSpan(raw[:end], flags)
}

// StringFromSpan converts a scanned JSON string span (including quotes) using
// flags from stream.ScanString / scan.ScanString. FlagEscape unescapes;
// otherwise aliases the interior (empty → "").
func StringFromSpan(raw []byte, flags stream.Flags) string {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return ""
	}
	if flags&stream.FlagEscape != 0 {
		out, _, err := unescape.String(raw, nil)
		if err != nil {
			return ""
		}
		return string(out)
	}
	return AliasString(raw)
}

// AliasString aliases the interior of a quoted JSON string span without
// unescaping or validation. Used by zjson-gen -trusted after SkipStringFast.
// Escapes remain as literal backslash sequences in the returned string.
func AliasString(raw []byte) string {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return ""
	}
	inner := raw[1 : len(raw)-1]
	if len(inner) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(inner), len(inner))
}

// FastInt parses a JSON number literal as int64 (digit loop; no strconv).
func FastInt(raw []byte) (int64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if raw[0] == '-' {
		neg = true
		i++
		if i >= len(raw) {
			return 0, false
		}
	}
	var n int64
	for ; i < len(raw); i++ {
		c := raw[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int64(c - '0')
		if n > (1<<63-1-d)/10 {
			return 0, false
		}
		n = n*10 + d
	}
	if neg {
		n = -n
	}
	return n, true
}

// FastUint parses a JSON number literal as uint64 (rejects negatives).
func FastUint(raw []byte) (uint64, bool) {
	n, ok := FastInt(raw)
	if !ok || n < 0 {
		return 0, false
	}
	return uint64(n), true
}

// ConsumeInt parses a JSON number at data[i] as int64 in one pass.
// On decimals/exponents it still advances past the number but ok=false.
func ConsumeInt(data []byte, i int) (int64, int, bool) {
	start := i
	if i >= len(data) {
		return 0, i, false
	}
	neg := false
	if data[i] == '-' {
		neg = true
		i++
		if i >= len(data) || data[i] < '0' || data[i] > '9' {
			return 0, stream.SkipNumber(data, start), false
		}
	} else if data[i] < '0' || data[i] > '9' {
		return 0, i, false
	}
	var n int64
	for i < len(data) {
		c := data[i]
		if c < '0' || c > '9' {
			break
		}
		d := int64(c - '0')
		if n > (1<<63-1-d)/10 {
			return 0, stream.SkipNumber(data, start), false
		}
		n = n*10 + d
		i++
	}
	if i < len(data) {
		switch data[i] {
		case '.', 'e', 'E', '+', '-':
			return 0, stream.SkipNumber(data, start), false
		}
	}
	if neg {
		n = -n
	}
	return n, i, true
}

// ConsumeUint parses a JSON number at data[i] as uint64 (rejects negatives).
func ConsumeUint(data []byte, i int) (uint64, int, bool) {
	n, end, ok := ConsumeInt(data, i)
	if !ok || n < 0 {
		return 0, end, false
	}
	return uint64(n), end, true
}

// ConsumeFloat parses a JSON number at data[i] as float64 (one SkipNumber + FastFloat).
func ConsumeFloat(data []byte, i int) (float64, int, bool) {
	if i >= len(data) {
		return 0, i, false
	}
	end := stream.SkipNumber(data, i)
	f, ok := FastFloat(data[i:end])
	return f, end, ok
}

// pow10f supports FastFloat's decimal path (frac digits 0..18).
var pow10f = [...]float64{
	1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18,
}

// FastFloat parses a JSON number literal as float64.
// Integers and plain decimals (no exponent, ≤18+18 digits) avoid strconv.
func FastFloat(raw []byte) (float64, bool) {
	n := len(raw)
	if n == 0 {
		return 0, false
	}
	// Hot short forms (Medium: 9.5, 10.5, 3.14, …) — unrolled, no loops.
	if n <= 8 {
		if f, ok := fastFloatShort(raw); ok {
			return f, true
		}
	}
	i := 0
	neg := false
	if raw[0] == '-' {
		neg = true
		i++
		if i >= n {
			return 0, false
		}
	}
	if raw[i] < '0' || raw[i] > '9' {
		return 0, false
	}
	var ip uint64
	idig := 0
	if raw[i] == '0' {
		i++
		idig = 1
		if i < n && raw[i] >= '0' && raw[i] <= '9' {
			return 0, false
		}
	} else {
		for i < n {
			c := raw[i]
			if c < '0' || c > '9' {
				break
			}
			if idig >= 18 {
				return parseFloatStrconv(raw)
			}
			ip = ip*10 + uint64(c-'0')
			i++
			idig++
		}
	}

	var fp uint64
	fdig := 0
	if i < n && raw[i] == '.' {
		i++
		if i >= n || raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
		for i < n {
			c := raw[i]
			if c < '0' || c > '9' {
				break
			}
			if fdig >= 18 {
				return parseFloatStrconv(raw)
			}
			fp = fp*10 + uint64(c-'0')
			i++
			fdig++
		}
	}
	if i < n {
		c := raw[i]
		if c == 'e' || c == 'E' {
			return parseFloatStrconv(raw)
		}
		return 0, false
	}

	var f float64
	if fdig == 0 {
		f = float64(ip)
	} else {
		f = float64(ip) + float64(fp)/pow10f[fdig]
	}
	if neg {
		f = -f
	}
	return f, true
}

func parseFloatStrconv(raw []byte) (float64, bool) {
	f, err := strconv.ParseFloat(unsafe.String(unsafe.SliceData(raw), len(raw)), 64)
	return f, err == nil
}

// fastFloatShort handles common short literals via integer mantissa / 10^k
// (avoids irreps like 5*0.1). ok=false → general path.
func fastFloatShort(raw []byte) (float64, bool) {
	neg := false
	if raw[0] == '-' {
		neg = true
		raw = raw[1:]
		if len(raw) == 0 {
			return 0, false
		}
	}
	n := len(raw)
	var mant uint64
	var scale int
	switch n {
	case 1:
		c := raw[0]
		if c < '0' || c > '9' {
			return 0, false
		}
		mant = uint64(c - '0')
	case 2:
		a, b := raw[0], raw[1]
		if a < '0' || a > '9' || b < '0' || b > '9' {
			return 0, false
		}
		mant = uint64(a-'0')*10 + uint64(b-'0')
	case 3:
		if raw[1] == '.' { // d.d
			a, b := raw[0], raw[2]
			if a < '0' || a > '9' || b < '0' || b > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*10 + uint64(b-'0')
			scale = 1
			break
		}
		a, b, c := raw[0], raw[1], raw[2]
		if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' {
			return 0, false
		}
		mant = uint64(a-'0')*100 + uint64(b-'0')*10 + uint64(c-'0')
	case 4:
		switch {
		case raw[1] == '.': // d.dd
			a, b, c := raw[0], raw[2], raw[3]
			if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*100 + uint64(b-'0')*10 + uint64(c-'0')
			scale = 2
		case raw[2] == '.': // dd.d
			a, b, c := raw[0], raw[1], raw[3]
			if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*100 + uint64(b-'0')*10 + uint64(c-'0')
			scale = 1
		default:
			return 0, false
		}
	case 5:
		switch {
		case raw[1] == '.': // d.ddd
			a, b, c, d := raw[0], raw[2], raw[3], raw[4]
			if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' || d < '0' || d > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*1000 + uint64(b-'0')*100 + uint64(c-'0')*10 + uint64(d-'0')
			scale = 3
		case raw[2] == '.': // dd.dd
			a, b, c, d := raw[0], raw[1], raw[3], raw[4]
			if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' || d < '0' || d > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*1000 + uint64(b-'0')*100 + uint64(c-'0')*10 + uint64(d-'0')
			scale = 2
		case raw[3] == '.': // ddd.d
			a, b, c, d := raw[0], raw[1], raw[2], raw[4]
			if a < '0' || a > '9' || b < '0' || b > '9' || c < '0' || c > '9' || d < '0' || d > '9' {
				return 0, false
			}
			mant = uint64(a-'0')*1000 + uint64(b-'0')*100 + uint64(c-'0')*10 + uint64(d-'0')
			scale = 1
		default:
			return 0, false
		}
	default:
		return 0, false
	}
	f := float64(mant)
	if scale != 0 {
		f /= pow10f[scale]
	}
	if neg {
		f = -f
	}
	return f, true
}

// FastBool parses true/false.
func FastBool(raw []byte) (bool, bool) {
	switch len(raw) {
	case 4:
		if raw[0] == 't' && raw[1] == 'r' && raw[2] == 'u' && raw[3] == 'e' {
			return true, true
		}
	case 5:
		if raw[0] == 'f' && raw[1] == 'a' && raw[2] == 'l' && raw[3] == 's' && raw[4] == 'e' {
			return false, true
		}
	}
	return false, false
}

// ArrayLen counts elements in a JSON array without allocating.
func ArrayLen(raw []byte) int {
	n := 0
	_ = ScanArray(raw, func(int, []byte) bool {
		n++
		return true
	})
	return n
}
