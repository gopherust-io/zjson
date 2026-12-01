package zjson

import (
	"bytes"
	"encoding/json"
	"io"
)

// Encoder writes JSON values to an output stream.
type Encoder struct {
	w      io.Writer
	prefix string
	indent string
}

// NewEncoder returns a new encoder that writes to w.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w}
}

// SetIndent instructs the encoder to format each encoded value with
// indentation, as in encoding/json.Encoder.SetIndent.
func (e *Encoder) SetIndent(prefix, indent string) {
	e.prefix = prefix
	e.indent = indent
}

// Encode writes the JSON encoding of v to the stream, followed by a newline.
func (e *Encoder) Encode(v any) error {
	b, err := AppendMarshal(nil, v)
	if err != nil {
		return err
	}
	if e.prefix != "" || e.indent != "" {
		var buf bytes.Buffer
		if err := json.Indent(&buf, b, e.prefix, e.indent); err != nil {
			return err
		}
		b = buf.Bytes()
	}
	b = append(b, '\n')
	_, err = e.w.Write(b)
	return err
}
