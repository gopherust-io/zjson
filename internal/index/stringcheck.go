package index

import (
	"fmt"
	"unicode/utf8"

	"github.com/gopherust-io/zjson/internal/unescape"
)

// checkStringInner validates JSON string contents between quotes (exclusive).
// Called by stage1 so stage2 can trust indexed quote pairs.
func checkStringInner(inner []byte) error {
	hasU := false
	nonASCII := false
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c == '\\' {
			i++
			if i >= len(inner) {
				return fmt.Errorf("truncated escape")
			}
			switch inner[i] {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
			case 'u':
				hasU = true
				if i+4 >= len(inner) {
					return fmt.Errorf("truncated unicode escape")
				}
				for k := 0; k < 4; k++ {
					i++
					if !isHex(inner[i]) {
						return fmt.Errorf("invalid unicode escape")
					}
				}
			default:
				return fmt.Errorf("invalid escape")
			}
			continue
		}
		if c < 0x20 {
			return fmt.Errorf("unescaped control character")
		}
		if c >= 0x80 {
			nonASCII = true
		}
	}
	if hasU {
		out, _, err := unescape.Inner(inner, nil)
		if err != nil {
			return err
		}
		if !utf8.Valid(out) {
			return fmt.Errorf("invalid utf-8")
		}
		return nil
	}
	if nonASCII && !utf8.Valid(inner) {
		return fmt.Errorf("invalid utf-8")
	}
	return nil
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}
