package zjson

// Doc holds a parsed JSON document (input + tape).
type Doc struct {
	input []byte
	// filled by later tasks
}

func (d *Doc) typAt(index int) Type {
	_ = index
	return TypeInvalid
}

func (d *Doc) rawAt(index int) []byte {
	_ = index
	return nil
}

// Parse parses JSON bytes into a Doc.
func Parse(data []byte) (*Doc, error) {
	return ParseBytes(data)
}

// ParseBytes parses JSON bytes into a Doc.
func ParseBytes(data []byte) (*Doc, error) {
	if len(data) == 0 {
		return nil, &Error{Offset: 0, Kind: KindEOF, Msg: "empty input"}
	}
	// Stub: full parse wired in later tasks.
	return nil, &Error{Offset: 0, Kind: KindSyntax, Msg: "not implemented"}
}
