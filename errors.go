package zjson

import "fmt"

// Kind classifies parse failures.
type Kind int

const (
	KindSyntax Kind = iota + 1
	KindUTF8
	KindDepth
	KindOverflow
	KindEOF
	KindEscape
)

func (k Kind) String() string {
	switch k {
	case KindSyntax:
		return "syntax"
	case KindUTF8:
		return "utf8"
	case KindDepth:
		return "depth"
	case KindOverflow:
		return "overflow"
	case KindEOF:
		return "eof"
	case KindEscape:
		return "escape"
	default:
		return "unknown"
	}
}

// Error is a parse error with byte offset.
type Error struct {
	Msg    string
	Offset int
	Kind   Kind
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Msg == "" {
		return fmt.Sprintf("zjson: %s at offset %d", e.Kind, e.Offset)
	}
	return fmt.Sprintf("zjson: %s at offset %d: %s", e.Kind, e.Offset, e.Msg)
}
