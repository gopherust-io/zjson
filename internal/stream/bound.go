package stream

import (
	"errors"

	"github.com/gopherust-io/zjson/internal/scan"
)

// ErrNeedMore means the buffer does not yet contain a complete JSON value.
var ErrNeedMore = errors.New("stream: need more data")

// ErrSyntax means the bytes cannot start/continue a valid JSON value.
var ErrSyntax = errors.New("stream: syntax error")

// SkipWS returns the index of the first non-whitespace byte at or after i.
func SkipWS(data []byte, i int) int {
	return skipWS(data, i)
}

// SkipString returns the index after a JSON string starting at i (i at '"').
// On scan error (control, bad escape, unclosed), ok is false.
func SkipString(data []byte, i int) (int, bool) {
	return skipString(data, i)
}

// SkipStringFast skips a string without UTF-8/control validation (trusted path).
func SkipStringFast(data []byte, i int) (int, bool) {
	return scan.SkipStringFast(data, i)
}

// Flags and FlagEscape are re-exported for generated codecs.
type Flags = scan.Flags

const FlagEscape = scan.FlagEscape

// ScanString is the strict string scanner used by codegen and Object decode.
func ScanString(data []byte, i int) (end int, flags Flags, err error) {
	return scan.ScanString(data, i)
}

// SkipNumber returns the index after a JSON number starting at i.
func SkipNumber(data []byte, i int) int {
	return skipNumber(data, i)
}

// BoundValue finds the end (exclusive) of one JSON value starting at i.
// If the value is incomplete and atEOF is false, returns ErrNeedMore.
// If atEOF and still incomplete, returns ErrSyntax (truncated).
func BoundValue(data []byte, i int, atEOF bool) (end int, err error) {
	if i >= len(data) {
		if atEOF {
			return i, ErrSyntax
		}
		return i, ErrNeedMore
	}
	c := data[i]
	if !isValueStart(c) {
		return i, ErrSyntax
	}
	// Partial literals need more data (or syntax at EOF).
	if !atEOF {
		switch c {
		case 't':
			if i+4 > len(data) {
				return i, ErrNeedMore
			}
		case 'f':
			if i+5 > len(data) {
				return i, ErrNeedMore
			}
		case 'n':
			if i+4 > len(data) {
				return i, ErrNeedMore
			}
		}
	}
	end, ok := skipValue(data, i)
	if ok {
		// Numbers may look complete at buffer end but continue in the next chunk.
		if !atEOF && isNumberStart(data[i]) && end == len(data) {
			return end, ErrNeedMore
		}
		return end, nil
	}
	if atEOF {
		return end, ErrSyntax
	}
	return end, ErrNeedMore
}

func isNumberStart(c byte) bool {
	return c == '-' || (c >= '0' && c <= '9')
}

func isValueStart(c byte) bool {
	switch c {
	case '{', '[', '"', 't', 'f', 'n', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	default:
		return false
	}
}
