package tape

// Validate checks that data is a single JSON value with no trailing junk.
// It does not allocate a tape (single-pass recursive validator).
func Validate(data []byte, opts Options) error {
	opts = opts.withDefaults()
	p := &parser{
		data:   data,
		opts:   opts,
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

// ValidateIndexed validates using a structural index (stage2 cursor).
func ValidateIndexed(data []byte, structural []uint32, opts Options) error {
	if structural == nil {
		return Validate(data, opts)
	}
	return Stage2Validate(data, structural, opts)
}
