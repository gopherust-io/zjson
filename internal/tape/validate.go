package tape

// Validate checks that data is a single JSON value with no trailing junk.
// It does not allocate a tape.
func Validate(data []byte, opts Options) error {
	return ValidateIndexed(data, nil, opts)
}

// ValidateIndexed is like Validate but uses structural offsets for string ends
// when structural is non-nil (from internal/index).
func ValidateIndexed(data []byte, structural []uint32, opts Options) error {
	opts = opts.withDefaults()
	p := &parser{
		data:   data,
		opts:   opts,
		st:     structural,
		record: false,
	}
	p.skipWS()
	if p.i >= len(data) {
		return &Error{Offset: p.i, Msg: "empty input"}
	}
	if err := p.parseValue(0); err != nil {
		return err
	}
	p.skipWS()
	if p.i != len(data) {
		return &Error{Offset: p.i, Msg: "trailing data"}
	}
	return nil
}
