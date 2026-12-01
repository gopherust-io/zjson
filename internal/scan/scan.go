// Package scan provides a shared JSON string and whitespace scanner.
package scan

import (
	"encoding/binary"
	"math/bits"
	"unicode/utf8"

	"github.com/gopherust-io/zjson/internal/unescape"
)

// Flags describe string content discovered while scanning.
type Flags uint8

const (
	// FlagEscape is set when the string contains a backslash escape (including \u).
	FlagEscape Flags = 1 << iota
	// FlagUnicode is set when a \uXXXX escape appears (needs surrogate/UTF-8 check).
	FlagUnicode
	// FlagNonASCII is set when a byte >= 0x80 appears outside escapes.
	FlagNonASCII
)

// string errors — fixed values, no fmt on the hot path.
type scanError string

func (e scanError) Error() string { return string(e) }

const (
	errTruncatedEscape  scanError = "truncated escape"
	errInvalidEscape    scanError = "invalid escape"
	errUnclosedString   scanError = "unclosed string"
	errControlChar      scanError = "unescaped control character"
	errTruncatedUnicode scanError = "truncated unicode escape"
	errInvalidUnicode   scanError = "invalid unicode escape"
	errInvalidUTF8      scanError = "invalid utf-8"
	errExpectedQuote    scanError = "expected string"
)

const (
	swarLo = 0x0101010101010101
	swarHi = 0x8080808080808080
)

func swarHasZeroByte(v uint64) uint64 {
	return (v - swarLo) & ^v & swarHi
}

// swarIsControl sets the high bit in each lane whose byte is a JSON control
// (0x00–0x1f). UTF-8 bytes 0x80–0x9f must not match: masking to 7 bits would
// otherwise look like a control.
func swarIsControl(v uint64) uint64 {
	m := v & 0x7f7f7f7f7f7f7f7f
	lt := (m - 0x2020202020202020) & ^m & swarHi
	return lt & ^v
}

// ScanString scans a JSON string starting at i (i must point at '"').
// end is the index immediately after the closing quote.
// Pure ASCII with no escapes does not re-scan the interior.
// Escape and non-ASCII content are validated here (including UTF-8 / surrogates).
func ScanString(data []byte, i int) (end int, flags Flags, err error) {
	if i >= len(data) || data[i] != '"' {
		return i, 0, errExpectedQuote
	}
	start := i
	i++
	end, flags, err = scanStringBody(data, i)
	if err != nil {
		return start, 0, err
	}
	if flags&(FlagUnicode|FlagNonASCII) == 0 {
		return end, flags, nil
	}
	inner := data[start+1 : end-1]
	if flags&FlagUnicode != 0 {
		out, _, uerr := unescape.Inner(inner, nil)
		if uerr != nil {
			return start, 0, errInvalidUTF8
		}
		if !utf8.Valid(out) {
			return start, 0, errInvalidUTF8
		}
		return end, flags, nil
	}
	if !utf8.Valid(inner) {
		return start, 0, errInvalidUTF8
	}
	return end, flags, nil
}

func scanStringBody(data []byte, i int) (end int, flags Flags, err error) {
	n := len(data)
	for {
		for i+8 <= n {
			v := binary.LittleEndian.Uint64(data[i:])
			mq := swarHasZeroByte(v ^ 0x2222222222222222)
			ms := swarHasZeroByte(v ^ 0x5c5c5c5c5c5c5c5c)
			mc := swarIsControl(v)
			special := mq | ms | mc
			if special == 0 {
				if v&swarHi != 0 {
					flags |= FlagNonASCII
				}
				i += 8
				continue
			}
			// Process only up to and including the first special byte.
			off := bits.TrailingZeros64(special) >> 3
			for j := 0; j < off; j++ {
				if data[i+j] >= 0x80 {
					flags |= FlagNonASCII
				}
			}
			i += off
			c := data[i]
			switch {
			case c == '"':
				return i + 1, flags, nil
			case c == '\\':
				flags |= FlagEscape
				i++
				if i >= n {
					return i, flags, errTruncatedEscape
				}
				switch data[i] {
				case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
					i++
				case 'u':
					flags |= FlagUnicode
					if i+4 >= n {
						return i, flags, errTruncatedUnicode
					}
					for k := 0; k < 4; k++ {
						i++
						if !isHex(data[i]) {
							return i, flags, errInvalidUnicode
						}
					}
					i++
				default:
					return i, flags, errInvalidEscape
				}
			case c < 0x20:
				return i, flags, errControlChar
			default:
				// Non-ASCII / other — should not be marked special; advance safely.
				if c >= 0x80 {
					flags |= FlagNonASCII
				}
				i++
			}
			goto swarContinue
		}
		// Tail shorter than 8 bytes.
		for i < n {
			c := data[i]
			if c == '"' {
				return i + 1, flags, nil
			}
			if c == '\\' {
				flags |= FlagEscape
				i++
				if i >= n {
					return i, flags, errTruncatedEscape
				}
				switch data[i] {
				case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
					i++
				case 'u':
					flags |= FlagUnicode
					if i+4 >= n {
						return i, flags, errTruncatedUnicode
					}
					for k := 0; k < 4; k++ {
						i++
						if !isHex(data[i]) {
							return i, flags, errInvalidUnicode
						}
					}
					i++
				default:
					return i, flags, errInvalidEscape
				}
				continue
			}
			if c < 0x20 {
				return i, flags, errControlChar
			}
			if c >= 0x80 {
				flags |= FlagNonASCII
			}
			i++
		}
		return i, flags, errUnclosedString
	swarContinue:
	}
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// SkipStringFast finds the end of a JSON string starting at i (at '"') without
// UTF-8 or control validation. Escapes only advance the cursor (one byte after
// '\\'); invalid escapes are not reported. For trusted / -trusted codegen only.
func SkipStringFast(data []byte, i int) (int, bool) {
	if i >= len(data) || data[i] != '"' {
		return i, false
	}
	i++
	n := len(data)
	for i < n {
		c := data[i]
		if c == '"' {
			return i + 1, true
		}
		if c == '\\' {
			i += 2
			if i > n {
				return i, false
			}
			continue
		}
		i++
	}
	return i, false
}

// SkipWS advances i over JSON whitespace (space, tab, LF, CR).
// Kept byte-wise: Medium/pretty docs use short indent runs, where an 8-byte
// SWAR probe costs more than it saves.
func SkipWS(data []byte, i int) int {
	n := len(data)
	for i < n {
		c := data[i]
		if c > ' ' {
			return i
		}
		switch c {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}
