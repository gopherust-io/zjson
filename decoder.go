package zjson

import (
	"encoding/json"
	"io"
	"strconv"

	"github.com/gopherust-io/zjson/internal/stream"
)

const (
	decMinRead = 512
	decSlideAt = 4096
)

// Decoder reads and decodes JSON values from an input stream.
type Decoder struct {
	r         io.Reader
	err       error
	buf       []byte
	stack     []byte
	off       int
	atEOF     bool
	useNumber bool
}

// NewDecoder returns a new decoder that reads from r.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r, buf: make([]byte, 0, 4096)}
}

// UseNumber causes the Decoder to unmarshal a number into an interface{} as a
// json.Number instead of as a float64.
func (d *Decoder) UseNumber() {
	d.useNumber = true
}

// More reports whether there is another element in the current array or object.
func (d *Decoder) More() bool {
	if d.err != nil && d.err != io.EOF {
		return false
	}
	if err := d.prepare(); err != nil {
		return false
	}
	if d.off >= len(d.buf) {
		return false
	}
	c := d.buf[d.off]
	if len(d.stack) == 0 {
		return true
	}
	top := d.stack[len(d.stack)-1]
	if top == '[' {
		return c != ']'
	}
	return c != '}'
}

// Token returns the next JSON token in the input stream.
// Delimiters are encoding/json.Delim; commas and colons are elided.
func (d *Decoder) Token() (any, error) {
	if d.err != nil {
		return nil, d.err
	}
	for {
		if err := d.prepare(); err != nil {
			d.err = err
			return nil, err
		}
		if d.off >= len(d.buf) {
			d.err = io.EOF
			return nil, io.EOF
		}
		c := d.buf[d.off]
		switch c {
		case ',':
			d.off++
			continue
		case ':':
			d.off++
			continue
		case '[':
			d.off++
			d.stack = append(d.stack, '[')
			return json.Delim('['), nil
		case ']':
			d.off++
			if err := d.pop('['); err != nil {
				d.err = err
				return nil, err
			}
			return json.Delim(']'), nil
		case '{':
			d.off++
			d.stack = append(d.stack, '{')
			return json.Delim('{'), nil
		case '}':
			d.off++
			if err := d.pop('{'); err != nil {
				d.err = err
				return nil, err
			}
			return json.Delim('}'), nil
		default:
			end, berr := d.boundOne()
			if berr != nil {
				d.err = berr
				return nil, berr
			}
			raw := d.buf[d.off:end]
			d.off = end
			tok, err := tokenFromRaw(raw, d.useNumber)
			if err != nil {
				d.err = err
				return nil, err
			}
			return tok, nil
		}
	}
}

// Decode reads the next JSON value from its input and stores it in v.
// Inside an array/object opened via Token, decodes one element/value.
// On end of stream with no value left, returns io.EOF.
func (d *Decoder) Decode(v any) error {
	if d.err != nil {
		return d.err
	}
	for {
		if err := d.prepare(); err != nil {
			if err == io.EOF {
				d.err = io.EOF
			} else {
				d.err = err
			}
			return err
		}
		if d.off >= len(d.buf) {
			d.err = io.EOF
			return io.EOF
		}
		// Closing delim is not a Decode target.
		c := d.buf[d.off]
		if c == ']' || c == '}' || c == ',' || c == ':' {
			d.err = &Error{Offset: d.off, Kind: KindSyntax, Msg: "unexpected character in Decode"}
			return d.err
		}
		end, berr := d.boundOne()
		if berr != nil {
			d.err = &Error{Offset: d.off, Kind: KindSyntax, Msg: berr.Error()}
			return d.err
		}
		raw := d.buf[d.off:end]
		d.off = end
		if err := unmarshalDecode(raw, v, d.useNumber); err != nil {
			d.err = err
			return err
		}
		// Elide trailing comma before next More/Token/Decode.
		if err := d.prepare(); err != nil && err != io.EOF {
			d.err = err
			return err
		}
		if d.off < len(d.buf) && d.buf[d.off] == ',' {
			d.off++
		}
		return nil
	}
}

func (d *Decoder) pop(want byte) error {
	n := len(d.stack)
	if n == 0 || d.stack[n-1] != want {
		return &Error{Offset: d.off, Kind: KindSyntax, Msg: "unexpected delimiter"}
	}
	d.stack = d.stack[:n-1]
	return nil
}

func (d *Decoder) prepare() error {
	for {
		d.slide()
		d.off = stream.SkipWS(d.buf, d.off)
		if d.off < len(d.buf) {
			return nil
		}
		if err := d.more(); err != nil {
			return err
		}
	}
}

func (d *Decoder) boundOne() (int, error) {
	for {
		end, berr := stream.BoundValue(d.buf, d.off, d.atEOF)
		if berr == stream.ErrNeedMore {
			if d.atEOF {
				return end, stream.ErrSyntax
			}
			if err := d.more(); err != nil {
				if err == io.EOF {
					d.atEOF = true
					continue
				}
				return end, err
			}
			continue
		}
		return end, berr
	}
}

func tokenFromRaw(raw []byte, useNumber bool) (any, error) {
	if len(raw) == 0 {
		return nil, &Error{Kind: KindSyntax, Msg: "empty token"}
	}
	switch raw[0] {
	case '"':
		var s string
		if err := Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		return s, nil
	case 't':
		return true, nil
	case 'f':
		return false, nil
	case 'n':
		return nil, nil
	case '{', '[':
		// Composite: return raw as json.RawMessage for Token parity with reading value.
		return json.RawMessage(append([]byte(nil), raw...)), nil
	default:
		if useNumber {
			return json.Number(string(raw)), nil
		}
		f, err := strconv.ParseFloat(string(raw), 64)
		if err != nil {
			return nil, err
		}
		return f, nil
	}
}

func (d *Decoder) slide() {
	if d.off == 0 {
		return
	}
	if d.off < decSlideAt && d.off < len(d.buf)/2 {
		return
	}
	n := copy(d.buf, d.buf[d.off:])
	d.buf = d.buf[:n]
	d.off = 0
}

func (d *Decoder) more() error {
	if d.atEOF {
		return io.EOF
	}
	if cap(d.buf)-len(d.buf) < decMinRead {
		nbuf := make([]byte, len(d.buf), len(d.buf)*2+decMinRead)
		copy(nbuf, d.buf)
		d.buf = nbuf
	}
	n, err := d.r.Read(d.buf[len(d.buf):cap(d.buf)])
	d.buf = d.buf[:len(d.buf)+n]
	if n > 0 && err == io.EOF {
		d.atEOF = true
		return nil
	}
	if err == io.EOF {
		d.atEOF = true
		if len(d.buf) == d.off {
			return io.EOF
		}
		return nil
	}
	return err
}
