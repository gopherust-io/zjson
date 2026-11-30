// Package tape builds a zero-copy JSON tape from input bytes.
package tape

import (
	"bytes"
	"fmt"
	"unicode/utf8"

	"github.com/gopherust-io/zjson/internal/unescape"
)

// Type of a tape node.
type Type uint8

const (
	Null Type = iota + 1
	Bool
	Number
	String
	Object
	Array
)

// Node is one tape entry. Containers are followed by their children
// depth-first. Jump is the tape index after this node's entire subtree.
type Node struct {
	Type  Type
	Start uint32 // byte offset into input
	End   uint32 // exclusive end offset
	Size  uint32 // array len or object pair count
	Jump  uint32 // next tape index after subtree
}

// Options controls parse limits.
type Options struct {
	MaxDepth int
	MaxNodes int
}

func (o Options) withDefaults() Options {
	if o.MaxDepth <= 0 {
		o.MaxDepth = 512
	}
	if o.MaxNodes <= 0 {
		o.MaxNodes = 1_000_000
	}
	return o
}

// Error is a tape build failure.
type Error struct {
	Offset int
	Msg    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("tape: at %d: %s", e.Offset, e.Msg)
}

// Build constructs a tape for a single JSON value. Trailing non-space is an error.
func Build(data []byte, opts Options) ([]Node, error) {
	return BuildInto(data, nil, opts)
}

// BuildInto is like Build but reuses dst capacity when non-nil.
func BuildInto(data []byte, dst []Node, opts Options) ([]Node, error) {
	return BuildIndexed(data, nil, dst, opts)
}

// BuildIndexed builds a tape, using structural offsets to jump string ends when
// structural is non-nil (from internal/index).
func BuildIndexed(data []byte, structural []uint32, dst []Node, opts Options) ([]Node, error) {
	opts = opts.withDefaults()
	need := 64
	if n := len(structural)/2 + 8; n > need {
		need = n
	}
	if dst == nil {
		dst = make([]Node, 0, need)
	} else {
		dst = dst[:0]
		if cap(dst) < need {
			dst = make([]Node, 0, need)
		}
	}
	p := &parser{
		data:   data,
		opts:   opts,
		nodes:  dst,
		st:     structural,
		record: true,
	}
	p.skipWS()
	if p.i >= len(data) {
		return nil, &Error{Offset: p.i, Msg: "empty input"}
	}
	if err := p.parseValue(0); err != nil {
		return nil, err
	}
	p.skipWS()
	if p.i != len(data) {
		return nil, &Error{Offset: p.i, Msg: "trailing data"}
	}
	return p.nodes, nil
}

type parser struct {
	data   []byte
	i      int
	nodes  []Node
	opts   Options
	st     []uint32
	si     int
	record bool // false = validate only (no tape nodes)
}

func (p *parser) err(msg string) error {
	return &Error{Offset: p.i, Msg: msg}
}

func (p *parser) skipWS() {
	for p.i < len(p.data) {
		switch p.data[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *parser) parseValue(depth int) error {
	if depth > p.opts.MaxDepth {
		return &Error{Offset: p.i, Msg: "max depth exceeded"}
	}
	if p.record && len(p.nodes) >= p.opts.MaxNodes {
		return &Error{Offset: p.i, Msg: "max nodes exceeded"}
	}
	p.skipWS()
	if p.i >= len(p.data) {
		return p.err("unexpected end")
	}
	switch p.data[p.i] {
	case '{':
		return p.parseObject(depth)
	case '[':
		return p.parseArray(depth)
	case '"':
		return p.parseString()
	case 't':
		return p.parseLiteral("true", Bool)
	case 'f':
		return p.parseLiteral("false", Bool)
	case 'n':
		return p.parseLiteral("null", Null)
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseNumber()
	default:
		return p.err("invalid value")
	}
}

func (p *parser) push(n Node) int {
	if !p.record {
		return -1
	}
	idx := len(p.nodes)
	p.nodes = append(p.nodes, n)
	return idx
}

func (p *parser) finishContainer(idx int, end int, size uint32) {
	if !p.record || idx < 0 {
		return
	}
	p.nodes[idx].End = uint32(end)
	p.nodes[idx].Size = size
	p.nodes[idx].Jump = uint32(len(p.nodes))
}

func (p *parser) parseObject(depth int) error {
	start := p.i
	p.i++ // '{'
	idx := p.push(Node{Type: Object, Start: uint32(start)})
	p.skipWS()
	if p.i < len(p.data) && p.data[p.i] == '}' {
		p.i++
		p.finishContainer(idx, p.i, 0)
		return nil
	}
	var pairs uint32
	for {
		p.skipWS()
		if p.i >= len(p.data) || p.data[p.i] != '"' {
			return p.err("expected object key")
		}
		if err := p.parseString(); err != nil {
			return err
		}
		p.skipWS()
		if p.i >= len(p.data) || p.data[p.i] != ':' {
			return p.err("expected ':'")
		}
		p.i++
		if err := p.parseValue(depth + 1); err != nil {
			return err
		}
		pairs++
		p.skipWS()
		if p.i >= len(p.data) {
			return p.err("unclosed object")
		}
		switch p.data[p.i] {
		case ',':
			p.i++
			p.skipWS()
			if p.i < len(p.data) && p.data[p.i] == '}' {
				return p.err("trailing comma")
			}
		case '}':
			p.i++
			p.finishContainer(idx, p.i, pairs)
			return nil
		default:
			return p.err("expected ',' or '}'")
		}
	}
}

func (p *parser) parseArray(depth int) error {
	start := p.i
	p.i++ // '['
	idx := p.push(Node{Type: Array, Start: uint32(start)})
	p.skipWS()
	if p.i < len(p.data) && p.data[p.i] == ']' {
		p.i++
		p.finishContainer(idx, p.i, 0)
		return nil
	}
	var n uint32
	for {
		if err := p.parseValue(depth + 1); err != nil {
			return err
		}
		n++
		p.skipWS()
		if p.i >= len(p.data) {
			return p.err("unclosed array")
		}
		switch p.data[p.i] {
		case ',':
			p.i++
			p.skipWS()
			if p.i < len(p.data) && p.data[p.i] == ']' {
				return p.err("trailing comma")
			}
		case ']':
			p.i++
			p.finishContainer(idx, p.i, n)
			return nil
		default:
			return p.err("expected ',' or ']'")
		}
	}
}

func (p *parser) parseString() error {
	start := p.i
	if p.data[p.i] != '"' {
		return p.err("expected string")
	}
	if len(p.st) > 0 {
		if err := p.parseStringIndexed(start); err != nil {
			return err
		}
		return nil
	}
	p.i++
	// Fast path: no backslashes before the next quote.
	if rel := bytes.IndexByte(p.data[p.i:], '"'); rel >= 0 {
		seg := p.data[p.i : p.i+rel]
		if bytes.IndexByte(seg, '\\') < 0 {
			nonASCII := false
			for _, c := range seg {
				if c < 0x20 {
					return p.err("unescaped control character")
				}
				if c >= 0x80 {
					nonASCII = true
				}
			}
			if err := validateStringContent(seg, false, nonASCII); err != nil {
				return &Error{Offset: start, Msg: err.Error()}
			}
			end := p.i + rel + 1
			p.i = end
			p.emitString(start, end)
			return nil
		}
	}
	return p.parseStringSlow(start)
}

func (p *parser) emitString(start, end int) {
	p.push(Node{
		Type:  String,
		Start: uint32(start),
		End:   uint32(end),
		Jump:  uint32(len(p.nodes) + 1),
	})
}

// parseStringIndexed uses the structural index: after an opening quote the next
// indexed quote is the closing quote (escapes already handled by the indexer).
func (p *parser) parseStringIndexed(start int) error {
	for p.si < len(p.st) && int(p.st[p.si]) < start {
		p.si++
	}
	if p.si >= len(p.st) || int(p.st[p.si]) != start {
		// Index out of sync — fall back.
		p.i = start
		p.i++
		return p.parseStringSlow(start)
	}
	if p.si+1 >= len(p.st) {
		return p.err("unclosed string")
	}
	closeOff := int(p.st[p.si+1])
	if closeOff <= start || closeOff >= len(p.data) || p.data[closeOff] != '"' {
		p.i = start + 1
		return p.parseStringSlow(start)
	}
	inner := p.data[start+1 : closeOff]
	if bytes.IndexByte(inner, '\\') < 0 {
		nonASCII := false
		for _, c := range inner {
			if c < 0x20 {
				return &Error{Offset: start, Msg: "unescaped control character"}
			}
			if c >= 0x80 {
				nonASCII = true
			}
		}
		if err := validateStringContent(inner, false, nonASCII); err != nil {
			return &Error{Offset: start, Msg: err.Error()}
		}
	} else {
		hasU, nonASCII, err := inspectStringInner(inner)
		if err != nil {
			return &Error{Offset: start, Msg: err.Error()}
		}
		if err := validateStringContent(inner, hasU, nonASCII); err != nil {
			return &Error{Offset: start, Msg: err.Error()}
		}
	}
	end := closeOff + 1
	p.i = end
	p.si += 2
	p.emitString(start, end)
	return nil
}

func inspectStringInner(inner []byte) (hasU, nonASCII bool, err error) {
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c < 0x20 {
			return false, false, fmt.Errorf("unescaped control character")
		}
		if c >= 0x80 {
			nonASCII = true
		}
		if c != '\\' {
			continue
		}
		if i+1 >= len(inner) {
			return false, false, fmt.Errorf("truncated escape")
		}
		i++
		switch inner[i] {
		case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
		case 'u':
			hasU = true
			if i+4 >= len(inner) {
				return false, false, fmt.Errorf("truncated unicode escape")
			}
			for k := 0; k < 4; k++ {
				i++
				if !isHex(inner[i]) {
					return false, false, fmt.Errorf("invalid unicode escape")
				}
			}
		default:
			return false, false, fmt.Errorf("invalid escape")
		}
	}
	return hasU, nonASCII, nil
}

func (p *parser) parseStringSlow(start int) error {
	hasU := false
	nonASCII := false
	for p.i < len(p.data) {
		c := p.data[p.i]
		if c == '"' {
			end := p.i + 1
			inner := p.data[start+1 : p.i]
			if err := validateStringContent(inner, hasU, nonASCII); err != nil {
				return &Error{Offset: start, Msg: err.Error()}
			}
			p.i = end
			p.emitString(start, end)
			return nil
		}
		if c == '\\' {
			p.i++
			if p.i >= len(p.data) {
				return p.err("truncated escape")
			}
			switch p.data[p.i] {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				p.i++
			case 'u':
				hasU = true
				if p.i+4 >= len(p.data) {
					return p.err("truncated unicode escape")
				}
				for k := 0; k < 4; k++ {
					p.i++
					if !isHex(p.data[p.i]) {
						return p.err("invalid unicode escape")
					}
				}
				p.i++
			default:
				return p.err("invalid escape")
			}
			continue
		}
		if c < 0x20 {
			return p.err("unescaped control character")
		}
		if c >= 0x80 {
			nonASCII = true
		}
		p.i++
	}
	return p.err("unclosed string")
}

func (p *parser) parseLiteral(lit string, typ Type) error {
	start := p.i
	if p.i+len(lit) > len(p.data) {
		return p.err("truncated literal")
	}
	for j := 0; j < len(lit); j++ {
		if p.data[p.i+j] != lit[j] {
			return p.err("invalid literal")
		}
	}
	p.i += len(lit)
	p.push(Node{Type: typ, Start: uint32(start), End: uint32(p.i), Jump: uint32(len(p.nodes) + 1)})
	return nil
}

func (p *parser) parseNumber() error {
	start := p.i
	if p.data[p.i] == '-' {
		p.i++
		if p.i >= len(p.data) || !isDigit(p.data[p.i]) {
			return p.err("invalid number")
		}
	}
	if p.i >= len(p.data) {
		return p.err("invalid number")
	}
	if p.data[p.i] == '0' {
		p.i++
	} else if isDigit(p.data[p.i]) {
		for p.i < len(p.data) && isDigit(p.data[p.i]) {
			p.i++
		}
	} else {
		return p.err("invalid number")
	}
	if p.i < len(p.data) && p.data[p.i] == '.' {
		p.i++
		if p.i >= len(p.data) || !isDigit(p.data[p.i]) {
			return p.err("invalid number fraction")
		}
		for p.i < len(p.data) && isDigit(p.data[p.i]) {
			p.i++
		}
	}
	if p.i < len(p.data) && (p.data[p.i] == 'e' || p.data[p.i] == 'E') {
		p.i++
		if p.i < len(p.data) && (p.data[p.i] == '+' || p.data[p.i] == '-') {
			p.i++
		}
		if p.i >= len(p.data) || !isDigit(p.data[p.i]) {
			return p.err("invalid number exponent")
		}
		for p.i < len(p.data) && isDigit(p.data[p.i]) {
			p.i++
		}
	}
	p.push(Node{Type: Number, Start: uint32(start), End: uint32(p.i), Jump: uint32(len(p.nodes) + 1)})
	return nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func validateStringContent(inner []byte, hasU, nonASCII bool) error {
	if hasU {
		out, _, err := unescape.Inner(inner, nil)
		if err != nil {
			return err
		}
		if !utf8.Valid(out) {
			return fmt.Errorf("invalid utf-8")
		}
		return nil
	}
	if nonASCII && !utf8.Valid(inner) {
		return fmt.Errorf("invalid utf-8")
	}
	return nil
}
