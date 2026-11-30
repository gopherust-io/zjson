package index

// Scalar is a portable structural indexer.
type Scalar struct{}

// Index implements Indexer.
func (Scalar) Index(data []byte, dst []uint32) ([]uint32, error) {
	return ScalarIndex(data, dst)
}

// ScalarIndex finds structural character offsets with quote/escape awareness.
func ScalarIndex(data []byte, dst []uint32) ([]uint32, error) {
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if !inString {
			if isStructural(c) {
				dst = append(dst, uint32(i))
				if c == '"' {
					inString = true
				}
			}
			continue
		}
		// Inside string: only unescaped quote is structural.
		if c == '\\' {
			if i+1 >= len(data) {
				return dst, errTruncatedEscape(i)
			}
			// Skip escaped byte (including \", \\, \uXXXX handled coarsely:
			// for quote detection we only need to skip the next byte;
			// \uXXXX still skips one here — full validate is stage2/unescape.
			i++
			continue
		}
		if c == '"' {
			dst = append(dst, uint32(i))
			inString = false
		}
	}
	if inString {
		return dst, errUnclosedString(len(data))
	}
	return dst, nil
}

type indexError struct {
	offset int
	msg    string
}

func (e *indexError) Error() string { return e.msg }
func (e *indexError) Offset() int   { return e.offset }

func errTruncatedEscape(off int) error {
	return &indexError{offset: off, msg: "truncated escape"}
}

func errUnclosedString(off int) error {
	return &indexError{offset: off, msg: "unclosed string"}
}
