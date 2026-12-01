package zjson

import (
	"github.com/gopherust-io/zjson/internal/index"
	"github.com/gopherust-io/zjson/internal/tape"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Doc holds a parsed JSON document (input + tape).
type Doc struct {
	strCache map[int][]byte
	input    []byte
	nodes    []tape.Node
	idxBuf   []uint32
	escBuf   []byte
}

func (d *Doc) typAt(index int) Type {
	if index < 0 || index >= len(d.nodes) {
		return TypeInvalid
	}
	return mapTapeType(d.nodes[index].Type)
}

func (d *Doc) rawAt(index int) []byte {
	if index < 0 || index >= len(d.nodes) {
		return nil
	}
	n := d.nodes[index]
	switch n.Type {
	case tape.String:
		if cached, ok := d.strCache[index]; ok {
			return cached
		}
		raw := d.input[n.Start:n.End]
		out, newBuf, err := unescape.String(raw, d.escBuf)
		if err != nil {
			return nil
		}
		d.escBuf = newBuf
		if len(out) > 0 && len(d.escBuf) > 0 && &out[0] == &d.escBuf[0] {
			cp := append([]byte(nil), out...)
			if d.strCache == nil {
				d.strCache = make(map[int][]byte)
			}
			d.strCache[index] = cp
			return cp
		}
		return out
	case tape.Object, tape.Array, tape.Number, tape.Bool, tape.Null:
		return d.input[n.Start:n.End]
	default:
		return nil
	}
}

func mapTapeType(t tape.Type) Type {
	switch t {
	case tape.Null:
		return TypeNull
	case tape.Bool:
		return TypeBool
	case tape.Number:
		return TypeNumber
	case tape.String:
		return TypeString
	case tape.Object:
		return TypeObject
	case tape.Array:
		return TypeArray
	default:
		return TypeInvalid
	}
}

// Parse parses JSON bytes into a Doc.
func Parse(data []byte) (*Doc, error) {
	return ParseBytes(data)
}

// ParseBytes parses JSON bytes into a Doc from the pool. Call Release when done.
// Uses single-pass BuildInto (faster than Index+Stage2 on current workloads).
func ParseBytes(data []byte) (*Doc, error) {
	return parseBytes(data, true)
}

// ParseStage2 parses via structural index + stage2 tape build.
func ParseStage2(data []byte) (*Doc, error) {
	if len(data) == 0 {
		return nil, &Error{Offset: 0, Kind: KindEOF, Msg: "empty input"}
	}
	d := acquireDoc()
	d.input = data
	d.idxBuf = d.idxBuf[:0]
	var err error
	d.idxBuf, err = index.Default().Index(data, d.idxBuf)
	if err != nil {
		off := 0
		if ie, ok := err.(interface{ Offset() int }); ok {
			off = ie.Offset()
		}
		d.Release()
		return nil, &Error{Offset: off, Kind: KindSyntax, Msg: err.Error()}
	}
	nodes, err := tape.Stage2Build(data, d.idxBuf, d.nodes, tape.Options{})
	if err != nil {
		d.Release()
		return nil, mapTapeErr(err)
	}
	d.nodes = nodes
	return d, nil
}

func parseBytes(data []byte, pooled bool) (*Doc, error) {
	if len(data) == 0 {
		return nil, &Error{Offset: 0, Kind: KindEOF, Msg: "empty input"}
	}
	var d *Doc
	if pooled {
		d = acquireDoc()
	} else {
		d = &Doc{}
	}
	d.input = data
	nodes, err := tape.BuildInto(data, d.nodes, tape.Options{})
	if err != nil {
		if pooled {
			d.Release()
		}
		return nil, mapTapeErr(err)
	}
	d.nodes = nodes
	return d, nil
}

func mapTapeErr(err error) error {
	if te, ok := err.(*tape.Error); ok {
		kind := KindSyntax
		switch te.Msg {
		case "max depth exceeded":
			kind = KindDepth
		case "max nodes exceeded":
			kind = KindOverflow
		case "truncated escape", "invalid escape", "truncated unicode escape", "invalid unicode escape":
			kind = KindEscape
		case "empty input", "unexpected end":
			kind = KindEOF
		}
		return &Error{Offset: te.Offset, Kind: kind, Msg: te.Msg}
	}
	return &Error{Offset: 0, Kind: KindSyntax, Msg: err.Error()}
}

// Root returns the root value.
func (d *Doc) Root() Value {
	if d == nil || len(d.nodes) == 0 {
		return Value{index: -1}
	}
	return Value{doc: d, index: 0}
}
