package tape

import "bytes"

// Stage2Validate validates JSON using a structural index without allocating nodes.
func Stage2Validate(data []byte, st []uint32, opts Options) error {
	opts = opts.withDefaults()
	s := &stage2{data: data, st: st, opts: opts, record: false}
	return s.run()
}

// Stage2Build builds a tape from a structural index.
func Stage2Build(data []byte, st []uint32, dst []Node, opts Options) ([]Node, error) {
	opts = opts.withDefaults()
	need := len(st)/2 + 8
	if need < 64 {
		need = 64
	}
	if dst == nil {
		dst = make([]Node, 0, need)
	} else {
		dst = dst[:0]
		if cap(dst) < need {
			dst = make([]Node, 0, need)
		}
	}
	s := &stage2{data: data, st: st, opts: opts, nodes: dst, record: true}
	if err := s.run(); err != nil {
		return nil, err
	}
	return s.nodes, nil
}

type stage2 struct {
	data   []byte
	st     []uint32
	si     int
	pos    int // first unconsumed byte
	opts   Options
	nodes  []Node
	record bool
	depth  int
}

func (s *stage2) err(off int, msg string) error {
	return &Error{Offset: off, Msg: msg}
}

func (s *stage2) run() error {
	s.pos = 0
	s.si = 0
	s.skipWS()
	if s.pos >= len(s.data) {
		return s.err(s.pos, "empty input")
	}
	if err := s.parseValue(); err != nil {
		return err
	}
	s.skipWS()
	if s.pos != len(s.data) {
		return s.err(s.pos, "trailing data")
	}
	if s.si != len(s.st) {
		// Leftover structural means we missed something; usually trailing data.
		return s.err(int(s.st[s.si]), "trailing data")
	}
	return nil
}

func (s *stage2) skipWS() {
	for s.pos < len(s.data) {
		switch s.data[s.pos] {
		case ' ', '\t', '\n', '\r':
			s.pos++
		default:
			return
		}
	}
}

func (s *stage2) syncSI() {
	for s.si < len(s.st) && int(s.st[s.si]) < s.pos {
		s.si++
	}
}

func (s *stage2) parseValue() error {
	if s.depth > s.opts.MaxDepth {
		return s.err(s.pos, "max depth exceeded")
	}
	if s.record && len(s.nodes) >= s.opts.MaxNodes {
		return s.err(s.pos, "max nodes exceeded")
	}
	s.skipWS()
	if s.pos >= len(s.data) {
		return s.err(s.pos, "unexpected end")
	}
	switch s.data[s.pos] {
	case '{':
		return s.parseObject()
	case '[':
		return s.parseArray()
	case '"':
		return s.parseString()
	case 't':
		return s.parseLiteral("true", Bool)
	case 'f':
		return s.parseLiteral("false", Bool)
	case 'n':
		return s.parseLiteral("null", Null)
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return s.parseNumber()
	default:
		return s.err(s.pos, "invalid value")
	}
}

func (s *stage2) push(n Node) int {
	if !s.record {
		return -1
	}
	idx := len(s.nodes)
	s.nodes = append(s.nodes, n)
	return idx
}

func (s *stage2) finish(idx int, end int, size uint32) {
	if !s.record || idx < 0 {
		return
	}
	s.nodes[idx].End = uint32(end)
	s.nodes[idx].Size = size
	s.nodes[idx].Jump = uint32(len(s.nodes))
}

func (s *stage2) consumeStructural(want byte) error {
	s.skipWS()
	if s.pos >= len(s.data) || s.data[s.pos] != want {
		return s.err(s.pos, "expected '"+string(want)+"'")
	}
	s.syncSI()
	if s.si >= len(s.st) || int(s.st[s.si]) != s.pos {
		return s.err(s.pos, "structural mismatch")
	}
	s.si++
	s.pos++
	return nil
}

func (s *stage2) parseObject() error {
	start := s.pos
	if err := s.consumeStructural('{'); err != nil {
		return err
	}
	idx := s.push(Node{Type: Object, Start: uint32(start)})
	s.depth++
	s.skipWS()
	if s.pos < len(s.data) && s.data[s.pos] == '}' {
		if err := s.consumeStructural('}'); err != nil {
			return err
		}
		s.depth--
		s.finish(idx, s.pos, 0)
		return nil
	}
	var pairs uint32
	for {
		s.skipWS()
		if s.pos >= len(s.data) || s.data[s.pos] != '"' {
			return s.err(s.pos, "expected object key")
		}
		if err := s.parseString(); err != nil {
			return err
		}
		if err := s.consumeStructural(':'); err != nil {
			return s.err(s.pos, "expected ':'")
		}
		if err := s.parseValue(); err != nil {
			return err
		}
		pairs++
		s.skipWS()
		if s.pos >= len(s.data) {
			return s.err(s.pos, "unclosed object")
		}
		switch s.data[s.pos] {
		case ',':
			if err := s.consumeStructural(','); err != nil {
				return err
			}
			s.skipWS()
			if s.pos < len(s.data) && s.data[s.pos] == '}' {
				return s.err(s.pos, "trailing comma")
			}
		case '}':
			if err := s.consumeStructural('}'); err != nil {
				return err
			}
			s.depth--
			s.finish(idx, s.pos, pairs)
			return nil
		default:
			return s.err(s.pos, "expected ',' or '}'")
		}
	}
}

func (s *stage2) parseArray() error {
	start := s.pos
	if err := s.consumeStructural('['); err != nil {
		return err
	}
	idx := s.push(Node{Type: Array, Start: uint32(start)})
	s.depth++
	s.skipWS()
	if s.pos < len(s.data) && s.data[s.pos] == ']' {
		if err := s.consumeStructural(']'); err != nil {
			return err
		}
		s.depth--
		s.finish(idx, s.pos, 0)
		return nil
	}
	var n uint32
	for {
		if err := s.parseValue(); err != nil {
			return err
		}
		n++
		s.skipWS()
		if s.pos >= len(s.data) {
			return s.err(s.pos, "unclosed array")
		}
		switch s.data[s.pos] {
		case ',':
			if err := s.consumeStructural(','); err != nil {
				return err
			}
			s.skipWS()
			if s.pos < len(s.data) && s.data[s.pos] == ']' {
				return s.err(s.pos, "trailing comma")
			}
		case ']':
			if err := s.consumeStructural(']'); err != nil {
				return err
			}
			s.depth--
			s.finish(idx, s.pos, n)
			return nil
		default:
			return s.err(s.pos, "expected ',' or ']'")
		}
	}
}

func (s *stage2) parseString() error {
	start := s.pos
	if s.data[start] != '"' {
		return s.err(start, "expected string")
	}
	s.syncSI()
	if s.si >= len(s.st) || int(s.st[s.si]) != start {
		return s.err(start, "structural mismatch")
	}
	if s.si+1 >= len(s.st) {
		return s.err(start, "unclosed string")
	}
	closeOff := int(s.st[s.si+1])
	if closeOff <= start || closeOff >= len(s.data) || s.data[closeOff] != '"' {
		return s.err(start, "unclosed string")
	}
	inner := s.data[start+1 : closeOff]
	if err := validateIndexedString(inner); err != nil {
		return s.err(start, err.Error())
	}
	s.si += 2
	s.pos = closeOff + 1
	s.push(Node{
		Type:  String,
		Start: uint32(start),
		End:   uint32(s.pos),
		Jump:  uint32(len(s.nodes) + 1),
	})
	return nil
}

func validateIndexedString(inner []byte) error {
	if bytes.IndexByte(inner, '\\') < 0 {
		nonASCII := false
		for _, c := range inner {
			if c < 0x20 {
				return errMsg("unescaped control character")
			}
			if c >= 0x80 {
				nonASCII = true
			}
		}
		return validateStringContent(inner, false, nonASCII)
	}
	hasU, nonASCII, err := inspectStringInner(inner)
	if err != nil {
		return err
	}
	return validateStringContent(inner, hasU, nonASCII)
}

type errMsg string

func (e errMsg) Error() string { return string(e) }

func (s *stage2) parseLiteral(lit string, typ Type) error {
	start := s.pos
	if s.pos+len(lit) > len(s.data) {
		return s.err(s.pos, "truncated literal")
	}
	for j := 0; j < len(lit); j++ {
		if s.data[s.pos+j] != lit[j] {
			return s.err(s.pos, "invalid literal")
		}
	}
	s.pos += len(lit)
	// Gap check: only whitespace until next structural (if any).
	if err := s.ensureGapClean(); err != nil {
		return err
	}
	s.push(Node{Type: typ, Start: uint32(start), End: uint32(s.pos), Jump: uint32(len(s.nodes) + 1)})
	return nil
}

func (s *stage2) parseNumber() error {
	start := s.pos
	// Reuse same grammar as single-pass parser via local scan.
	i := s.pos
	data := s.data
	if data[i] == '-' {
		i++
		if i >= len(data) || !isDigit(data[i]) {
			return s.err(s.pos, "invalid number")
		}
	}
	if i >= len(data) {
		return s.err(s.pos, "invalid number")
	}
	if data[i] == '0' {
		i++
	} else if isDigit(data[i]) {
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	} else {
		return s.err(s.pos, "invalid number")
	}
	if i < len(data) && data[i] == '.' {
		i++
		if i >= len(data) || !isDigit(data[i]) {
			return s.err(s.pos, "invalid number fraction")
		}
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	}
	if i < len(data) && (data[i] == 'e' || data[i] == 'E') {
		i++
		if i < len(data) && (data[i] == '+' || data[i] == '-') {
			i++
		}
		if i >= len(data) || !isDigit(data[i]) {
			return s.err(s.pos, "invalid number exponent")
		}
		for i < len(data) && isDigit(data[i]) {
			i++
		}
	}
	s.pos = i
	if err := s.ensureGapClean(); err != nil {
		return err
	}
	s.push(Node{Type: Number, Start: uint32(start), End: uint32(s.pos), Jump: uint32(len(s.nodes) + 1)})
	return nil
}

// ensureGapClean verifies that from s.pos to the next structural there is only whitespace.
func (s *stage2) ensureGapClean() error {
	s.syncSI()
	end := len(s.data)
	if s.si < len(s.st) {
		end = int(s.st[s.si])
	}
	for p := s.pos; p < end; p++ {
		switch s.data[p] {
		case ' ', '\t', '\n', '\r':
		default:
			return s.err(p, "invalid value")
		}
	}
	return nil
}
