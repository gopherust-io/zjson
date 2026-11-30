// Package unescape decodes JSON string contents into a reusable buffer.
package unescape

import (
	"fmt"
	"unicode/utf16"
	"unicode/utf8"
)

// Error is an unescape failure.
type Error struct {
	Offset int
	Msg    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("unescape: at %d: %s", e.Offset, e.Msg)
}

// String unescapes a JSON string including surrounding quotes into buf.
// Returns the decoded slice (may be a sub-slice of buf or of s without copy
// when no escapes are present).
func String(s []byte, buf []byte) ([]byte, []byte, error) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return nil, buf, &Error{Offset: 0, Msg: "not a JSON string"}
	}
	return Inner(s[1:len(s)-1], buf)
}

// Inner unescapes JSON string contents (no surrounding quotes).
func Inner(inner []byte, buf []byte) ([]byte, []byte, error) {
	if !needsUnescape(inner) {
		return inner, buf, nil
	}
	buf = buf[:0]
	i := 0
	for i < len(inner) {
		c := inner[i]
		if c != '\\' {
			if c < 0x20 {
				return nil, buf, &Error{Offset: i + 1, Msg: "control character"}
			}
			buf = append(buf, c)
			i++
			continue
		}
		i++
		if i >= len(inner) {
			return nil, buf, &Error{Offset: i, Msg: "truncated escape"}
		}
		switch inner[i] {
		case '"', '\\', '/':
			buf = append(buf, inner[i])
			i++
		case 'b':
			buf = append(buf, '\b')
			i++
		case 'f':
			buf = append(buf, '\f')
			i++
		case 'n':
			buf = append(buf, '\n')
			i++
		case 'r':
			buf = append(buf, '\r')
			i++
		case 't':
			buf = append(buf, '\t')
			i++
		case 'u':
			r, next, err := decodeUTF16(inner, i+1)
			if err != nil {
				return nil, buf, err
			}
			buf = utf8.AppendRune(buf, r)
			i = next
		default:
			return nil, buf, &Error{Offset: i, Msg: "invalid escape"}
		}
	}
	return buf, buf, nil
}

func needsUnescape(s []byte) bool {
	for _, c := range s {
		if c == '\\' || c < 0x20 {
			return true
		}
	}
	return false
}

func decodeUTF16(s []byte, i int) (rune, int, error) {
	r1, next, err := parseHex4(s, i)
	if err != nil {
		return 0, 0, err
	}
	if !utf16.IsSurrogate(r1) {
		return r1, next, nil
	}
	if !isHighSurrogate(r1) {
		return 0, 0, &Error{Offset: i, Msg: "invalid surrogate"}
	}
	if next+1 >= len(s) || s[next] != '\\' || s[next+1] != 'u' {
		return 0, 0, &Error{Offset: i, Msg: "orphan high surrogate"}
	}
	r2, next2, err := parseHex4(s, next+2)
	if err != nil {
		return 0, 0, err
	}
	if !isLowSurrogate(r2) {
		return 0, 0, &Error{Offset: next + 2, Msg: "invalid low surrogate"}
	}
	return utf16.DecodeRune(r1, r2), next2, nil
}

func parseHex4(s []byte, i int) (rune, int, error) {
	if i+4 > len(s) {
		return 0, 0, &Error{Offset: i, Msg: "truncated unicode escape"}
	}
	var r rune
	for j := 0; j < 4; j++ {
		v, ok := unhex(s[i+j])
		if !ok {
			return 0, 0, &Error{Offset: i + j, Msg: "invalid hex"}
		}
		r = r<<4 | rune(v)
	}
	return r, i + 4, nil
}

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

func isHighSurrogate(r rune) bool { return r >= 0xD800 && r <= 0xDBFF }
func isLowSurrogate(r rune) bool  { return r >= 0xDC00 && r <= 0xDFFF }
