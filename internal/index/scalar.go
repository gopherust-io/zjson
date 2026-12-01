package index

// Scalar is a portable structural indexer.
type Scalar struct{}

// Index implements Indexer.
func (Scalar) Index(data []byte, dst []uint32) ([]uint32, error) {
	return ScalarIndex(data, dst)
}

// ScalarIndex finds structural character offsets with quote/escape awareness.
// String interiors are validated here so stage2 need not rescan them.
func ScalarIndex(data []byte, dst []uint32) ([]uint32, error) {
	inString := false
	stringStart := 0
	for i := 0; i < len(data); i++ {
		c := data[i]
		if !inString {
			if isStructural(c) {
				dst = append(dst, uint32(i))
				if c == '"' {
					inString = true
					stringStart = i
				}
			}
			continue
		}
		if c == '\\' {
			if i+1 >= len(data) {
				return dst, errTruncatedEscape(i)
			}
			i++
			continue
		}
		if c == '"' {
			if err := checkStringInner(data[stringStart+1 : i]); err != nil {
				return dst, &indexError{offset: stringStart, msg: err.Error()}
			}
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
	msg    string
	offset int
}

func (e *indexError) Error() string { return e.msg }
func (e *indexError) Offset() int   { return e.offset }

func errTruncatedEscape(off int) error {
	return &indexError{offset: off, msg: "truncated escape"}
}

func errUnclosedString(off int) error {
	return &indexError{offset: off, msg: "unclosed string"}
}
