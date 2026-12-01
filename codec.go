package zjson

// Unmarshaler is implemented by types with generated or hand-written decode.
type Unmarshaler interface {
	UnmarshalZJSON([]byte) error
}

// Marshaler is implemented by types with generated or hand-written encode.
type Marshaler interface {
	AppendMarshalZJSON([]byte) ([]byte, error)
}
