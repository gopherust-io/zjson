package tape

import "github.com/gopherust-io/zjson/internal/scan"

// Validate checks that data is a single JSON value with no trailing junk.
// It does not allocate a tape (single-pass recursive validator).
func Validate(data []byte, opts Options) error {
	opts = opts.withDefaults()
	i := scan.SkipWS(data, 0)
	if i >= len(data) {
		return &Error{Offset: i, Msg: "empty input"}
	}
	end, err := validateValue(data, i, 0, opts.MaxDepth)
	if err != nil {
		return err
	}
	end = scan.SkipWS(data, end)
	if end != len(data) {
		return &Error{Offset: end, Msg: "trailing data"}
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
