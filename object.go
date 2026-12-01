package zjson

import (
	"fmt"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/gopherust-io/zjson/internal/escape"
	"github.com/gopherust-io/zjson/internal/stream"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Caps sized for Medium-shaped docs so cold Unmarshal fits in Object.local
// without heap growth. Storage is index+array (not slice→array headers):
// pointing a []T at an embedded [N]T forces Object onto the heap under escape
// analysis, which would make cold UnmarshalObject 1-alloc.
const (
	arenaCapEnt    = 32
	arenaCapObjHdr = 8
	arenaCapArrHdr = 4
	arenaCapSticky = 128
	arenaMaxCap    = 1 << 12

	entFlagKeySticky = 1 << 0
)

var arenaPool = sync.Pool{
	New: func() any {
		return &arena{}
	},
}

// Node is a handle into an Object/Array index (offset DOM). String contents
// may alias Unmarshal input until Object.Clone.
type Node struct {
	a   *arena
	idx int // index into ents; -1 if invalid
}

// Object is a JSON object with string keys. Prefer UnmarshalObject into *Object
// over map[string]any when minimizing allocations. Medium-shaped docs decode
// into Object.local with zero heap allocs.
type Object struct {
	a     *arena
	id    int
	self  bool // use local (never store &local in a — that escapes)
	owned bool // a is heap/pooled and owned by this Object (Clone / overflow)
	local arena
}

// Array is a JSON array of Nodes.
type Array struct {
	a  *arena
	id int
}

type objHdr struct {
	head, n int // head index into ents; -1 if empty
}

type arrHdr struct {
	head, n int
}

// ent is one object member or array element: offsets into input (or sticky keys).
type ent struct {
	keyOff, keyEnd uint32
	valOff, valEnd uint32
	typ            Type
	flags          uint8
	next           int32
	ref            int32 // ohdr/ahdr id when Object/Array; else -1
}

// arena is an offset index. Fixed *Stor arrays + counts are used until overflow,
// then spillToHeap moves to slice-backed storage (allocates).
type arena struct {
	input []byte

	stickyN    int
	stickyStor [arenaCapSticky]byte

	entN    int
	entStor [arenaCapEnt]ent

	ohdrN    int
	ohdrStor [arenaCapObjHdr]objHdr

	ahdrN    int
	ahdrStor [arenaCapArrHdr]arrHdr

	heap   bool
	sticky []byte
	ents   []ent
	ohdr   []objHdr
	ahdr   []arrHdr
}

func (o *Object) arena() *arena {
	if o == nil {
		return nil
	}
	if o.self {
		return &o.local
	}
	return o.a
}

func (o *Object) valid() bool {
	if o == nil {
		return false
	}
	a := o.arena()
	return a != nil && o.id >= 0 && o.id < a.ohdrLen()
}

func (a *Array) valid() bool {
	return a != nil && a.a != nil && a.id >= 0 && a.id < a.a.ahdrLen()
}

func (n Node) valid() bool {
	return n.a != nil && n.idx >= 0 && n.idx < n.a.entLen()
}

func (a *arena) entLen() int {
	if a.heap {
		return len(a.ents)
	}
	return a.entN
}

func (a *arena) ohdrLen() int {
	if a.heap {
		return len(a.ohdr)
	}
	return a.ohdrN
}

func (a *arena) ahdrLen() int {
	if a.heap {
		return len(a.ahdr)
	}
	return a.ahdrN
}

func (a *arena) entAt(i int) *ent {
	if a.heap {
		return &a.ents[i]
	}
	return &a.entStor[i]
}

func (a *arena) ohdrAt(i int) *objHdr {
	if a.heap {
		return &a.ohdr[i]
	}
	return &a.ohdrStor[i]
}

func (a *arena) ahdrAt(i int) *arrHdr {
	if a.heap {
		return &a.ahdr[i]
	}
	return &a.ahdrStor[i]
}

// Fixed-path pushes never append (required so &Object.local does not escape).
func (a *arena) pushEntFixed(e ent) (int, bool) {
	if a.entN >= len(a.entStor) {
		return 0, false
	}
	a.entStor[a.entN] = e
	a.entN++
	return a.entN - 1, true
}

func (a *arena) pushOhdrFixed(h objHdr) (int, bool) {
	if a.ohdrN >= len(a.ohdrStor) {
		return 0, false
	}
	a.ohdrStor[a.ohdrN] = h
	a.ohdrN++
	return a.ohdrN - 1, true
}

func (a *arena) pushAhdrFixed(h arrHdr) (int, bool) {
	if a.ahdrN >= len(a.ahdrStor) {
		return 0, false
	}
	a.ahdrStor[a.ahdrN] = h
	a.ahdrN++
	return a.ahdrN - 1, true
}

func (a *arena) pushEntHeap(e ent) int {
	a.ents = append(a.ents, e)
	return len(a.ents) - 1
}

func (a *arena) pushOhdrHeap(h objHdr) int {
	a.ohdr = append(a.ohdr, h)
	return len(a.ohdr) - 1
}

func (a *arena) pushAhdrHeap(h arrHdr) int {
	a.ahdr = append(a.ahdr, h)
	return len(a.ahdr) - 1
}

func (a *arena) pushEnt(e ent) int {
	if a.heap {
		return a.pushEntHeap(e)
	}
	if i, ok := a.pushEntFixed(e); ok {
		return i
	}
	a.spillToHeap()
	return a.pushEntHeap(e)
}

func (a *arena) pushOhdr(h objHdr) int {
	if a.heap {
		return a.pushOhdrHeap(h)
	}
	if i, ok := a.pushOhdrFixed(h); ok {
		return i
	}
	a.spillToHeap()
	return a.pushOhdrHeap(h)
}

func (a *arena) pushAhdr(h arrHdr) int {
	if a.heap {
		return a.pushAhdrHeap(h)
	}
	if i, ok := a.pushAhdrFixed(h); ok {
		return i
	}
	a.spillToHeap()
	return a.pushAhdrHeap(h)
}

func (a *arena) spillToHeap() {
	if a.heap {
		return
	}
	a.ents = append(a.ents[:0], a.entStor[:a.entN]...)
	a.ohdr = append(a.ohdr[:0], a.ohdrStor[:a.ohdrN]...)
	a.ahdr = append(a.ahdr[:0], a.ahdrStor[:a.ahdrN]...)
	if a.stickyN > 0 {
		a.sticky = append(a.sticky[:0], a.stickyStor[:a.stickyN]...)
	}
	a.heap = true
	a.entN, a.ohdrN, a.ahdrN, a.stickyN = 0, 0, 0, 0
}

// errNeedGrow means fixed stor was exhausted; caller should redecode on heap.
var errNeedGrow = fmt.Errorf("zjson: object index overflow")

func (a *arena) reset() {
	a.input = nil
	a.stickyN = 0
	a.entN = 0
	a.ohdrN = 0
	a.ahdrN = 0
	if a.heap {
		a.sticky = a.sticky[:0]
		a.ents = a.ents[:0]
		a.ohdr = a.ohdr[:0]
		a.ahdr = a.ahdr[:0]
		// Prefer fixed stor again when undersized.
		if cap(a.ents) <= arenaCapEnt && cap(a.ohdr) <= arenaCapObjHdr &&
			cap(a.ahdr) <= arenaCapArrHdr && cap(a.sticky) <= arenaCapSticky {
			a.heap = false
			a.ents, a.ohdr, a.ahdr, a.sticky = nil, nil, nil, nil
		}
	}
}

func (a *arena) oversize() bool {
	if !a.heap {
		return false
	}
	return cap(a.ents) > arenaMaxCap ||
		cap(a.ohdr) > arenaMaxCap ||
		cap(a.ahdr) > arenaMaxCap ||
		cap(a.sticky) > arenaMaxCap
}

// Len returns the number of members.
func (o *Object) Len() int {
	if !o.valid() {
		return 0
	}
	return o.arena().ohdrAt(o.id).n
}

// Get returns the value for key (last-wins if duplicates were decoded).
func (o *Object) Get(key string) (Node, bool) {
	if !o.valid() {
		return Node{}, false
	}
	a := o.arena()
	h := a.ohdrAt(o.id)
	found := false
	var out Node
	for i := h.head; i >= 0; i = int(a.entAt(i).next) {
		if a.keyEq(a.entAt(i), key) {
			out = Node{a: a, idx: i}
			found = true
		}
	}
	return out, found
}

// Range calls fn for each key/value in decode order. Stops if fn returns false.
func (o *Object) Range(fn func(key string, v Node) bool) {
	if !o.valid() || fn == nil {
		return
	}
	a := o.arena()
	h := a.ohdrAt(o.id)
	for i := h.head; i >= 0; i = int(a.entAt(i).next) {
		if !fn(a.entKey(a.entAt(i)), Node{a: a, idx: i}) {
			return
		}
	}
}

// Map builds a map[string]any tree (allocates).
func (o *Object) Map() map[string]any {
	if !o.valid() {
		return nil
	}
	a := o.arena()
	h := a.ohdrAt(o.id)
	m := make(map[string]any, h.n)
	for i := h.head; i >= 0; i = int(a.entAt(i).next) {
		m[a.entKey(a.entAt(i))] = Node{a: a, idx: i}.AsAny()
	}
	return m
}

// Clone returns a deep copy that owns all input bytes (safe after input is discarded).
func (o *Object) Clone() *Object {
	if !o.valid() {
		return &Object{}
	}
	na := cloneArena(o.arena())
	return &Object{a: na, id: o.id, owned: true}
}

// Release frees ownership of the backing index. Embedded Object.local is reset;
// an owned pooled arena is returned to the pool. Views derived via Node.Object
// do not own the arena — Release only clears the handle.
func (o *Object) Release() {
	if o == nil {
		return
	}
	if o.self {
		o.local.reset()
	} else if o.owned && o.a != nil {
		releaseArena(o.a)
	}
	*o = Object{}
}

func acquireArena() *arena {
	return arenaPool.Get().(*arena)
}

func releaseArena(a *arena) {
	if a == nil {
		return
	}
	a.reset()
	if a.oversize() {
		return
	}
	arenaPool.Put(a)
}

func cloneArena(src *arena) *arena {
	dst := acquireArena()
	dst.reset()
	dst.input = append([]byte(nil), src.input...)
	n := src.entLen()
	for i := 0; i < n; i++ {
		dst.pushEnt(*src.entAt(i))
	}
	for i := 0; i < src.ohdrLen(); i++ {
		dst.pushOhdr(*src.ohdrAt(i))
	}
	for i := 0; i < src.ahdrLen(); i++ {
		dst.pushAhdr(*src.ahdrAt(i))
	}
	// sticky: copy bytes used by sticky keys
	if src.heap {
		if len(src.sticky) > 0 {
			if !dst.heap {
				dst.spillToHeap()
			}
			dst.sticky = append(dst.sticky[:0], src.sticky...)
		}
	} else if src.stickyN > 0 {
		if src.stickyN <= len(dst.stickyStor) && !dst.heap {
			copy(dst.stickyStor[:src.stickyN], src.stickyStor[:src.stickyN])
			dst.stickyN = src.stickyN
		} else {
			dst.spillToHeap()
			dst.sticky = append(dst.sticky[:0], src.stickyStor[:src.stickyN]...)
		}
	}
	return dst
}

func (a *arena) keySlice(e *ent) []byte {
	if e.keyEnd <= e.keyOff {
		return nil
	}
	if e.flags&entFlagKeySticky != 0 {
		if a.heap {
			return a.sticky[e.keyOff:e.keyEnd]
		}
		return a.stickyStor[e.keyOff:e.keyEnd]
	}
	return a.input[e.keyOff:e.keyEnd]
}

func (a *arena) entKey(e *ent) string {
	b := a.keySlice(e)
	if len(b) == 0 {
		return ""
	}
	return aliasBytes(b)
}

func (a *arena) keyEq(e *ent, key string) bool {
	b := a.keySlice(e)
	if len(b) != len(key) {
		return false
	}
	return string(b) == key
}

// Len returns the number of elements.
func (a *Array) Len() int {
	if !a.valid() {
		return 0
	}
	return a.a.ahdrAt(a.id).n
}

// At returns the i-th element.
func (a *Array) At(i int) (Node, bool) {
	if !a.valid() || i < 0 || i >= a.a.ahdrAt(a.id).n {
		return Node{}, false
	}
	h := a.a.ahdrAt(a.id)
	j := h.head
	for k := 0; k < i; k++ {
		j = int(a.a.entAt(j).next)
	}
	return Node{a: a.a, idx: j}, true
}

// Range calls fn for each index/value. Stops if fn returns false.
func (a *Array) Range(fn func(i int, v Node) bool) {
	if !a.valid() || fn == nil {
		return
	}
	h := a.a.ahdrAt(a.id)
	idx := 0
	for i := h.head; i >= 0; i = int(a.a.entAt(i).next) {
		if !fn(idx, Node{a: a.a, idx: i}) {
			return
		}
		idx++
	}
}

// Type returns the JSON type of the node.
func (v Node) Type() Type {
	if !v.valid() {
		return 0
	}
	return v.a.entAt(v.idx).typ
}

// IsNull reports whether v is JSON null.
func (v Node) IsNull() bool { return v.Type() == TypeNull }

// Bool returns the bool value, or false if not a bool.
func (v Node) Bool() (bool, bool) {
	if !v.valid() {
		return false, false
	}
	e := v.a.entAt(v.idx)
	if e.typ != TypeBool {
		return false, false
	}
	return v.a.input[e.valOff] == 't', true
}

// Float returns the number value, or false if not a number.
func (v Node) Float() (float64, bool) {
	if !v.valid() {
		return 0, false
	}
	e := v.a.entAt(v.idx)
	if e.typ != TypeNumber {
		return 0, false
	}
	f, ok := FastFloat(v.a.input[e.valOff:e.valEnd])
	return f, ok
}

// String returns the string value, or false if not a string.
func (v Node) String() (string, bool) {
	if !v.valid() {
		return "", false
	}
	e := v.a.entAt(v.idx)
	if e.typ != TypeString {
		return "", false
	}
	s, err := anyJSONString(v.a.input[e.valOff:e.valEnd])
	if err != nil {
		return "", false
	}
	return s, true
}

// Object returns the object value, or false if not an object.
func (v Node) Object() (*Object, bool) {
	if !v.valid() {
		return nil, false
	}
	e := v.a.entAt(v.idx)
	if e.typ != TypeObject || e.ref < 0 {
		return nil, false
	}
	return &Object{a: v.a, id: int(e.ref)}, true
}

// Array returns the array value, or false if not an array.
func (v Node) Array() (*Array, bool) {
	if !v.valid() {
		return nil, false
	}
	e := v.a.entAt(v.idx)
	if e.typ != TypeArray || e.ref < 0 {
		return nil, false
	}
	return &Array{a: v.a, id: int(e.ref)}, true
}

// AsAny converts v to map[string]any / []any / scalars (allocates for containers).
func (v Node) AsAny() any {
	if !v.valid() {
		return nil
	}
	switch v.a.entAt(v.idx).typ {
	case TypeNull:
		return nil
	case TypeBool:
		b, _ := v.Bool()
		if b {
			return anyTrue
		}
		return anyFalse
	case TypeNumber:
		f, _ := v.Float()
		return f
	case TypeString:
		s, _ := v.String()
		return s
	case TypeObject:
		o, ok := v.Object()
		if !ok {
			return nil
		}
		return o.Map()
	case TypeArray:
		arr, ok := v.Array()
		if !ok {
			return nil
		}
		h := arr.a.ahdrAt(arr.id)
		out := make([]any, 0, h.n)
		for i := h.head; i >= 0; i = int(arr.a.entAt(i).next) {
			out = append(out, Node{a: arr.a, idx: i}.AsAny())
		}
		return out
	default:
		return nil
	}
}

// UnmarshalObject parses a JSON object (or null) into out without passing
// through any, so Medium-shaped docs stay on Object.local (0 heap allocs).
func UnmarshalObject(data []byte, out *Object) error {
	if out == nil {
		return fmt.Errorf("zjson: UnmarshalObject(nil)")
	}
	return unmarshalObject(data, out)
}

// DecodeObjectAt decodes a JSON object at i into out (reuses out's arena).
// Callers handle JSON null before calling (same contract as DecodeMapAnyAt).
func DecodeObjectAt(data []byte, i int, out *Object) (int, error) {
	return decodeObjectAt(data, i, out)
}

// AppendObject appends JSON for o (invalid → null; empty-valid → {}).
func AppendObject(dst []byte, o *Object) ([]byte, error) {
	return appendMarshalObject(dst, o)
}

func unmarshalObject(data []byte, out *Object) error {
	i := stream.SkipWS(data, 0)
	if i >= len(data) {
		return errTruncated
	}
	switch data[i] {
	case 'n':
		if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
			return fmt.Errorf("zjson: invalid null")
		}
		if j := stream.SkipWS(data, i+4); j < len(data) {
			return fmt.Errorf("zjson: trailing data")
		}
		if out.self {
			*out = Object{}
		} else {
			out.Release()
		}
		return nil
	case '{':
		end, err := decodeObjectAt(data, i, out)
		if err != nil {
			return err
		}
		if j := stream.SkipWS(data, end); j < len(data) {
			if out.self {
				*out = Object{}
			} else if out.a != nil {
				owned := out.owned
				a := out.a
				a.reset()
				*out = Object{a: a, id: -1, owned: owned}
			} else {
				*out = Object{}
			}
			return fmt.Errorf("zjson: trailing data")
		}
		return nil
	default:
		return fmt.Errorf("zjson: cannot unmarshal into Object")
	}
}

func decodeObjectAt(data []byte, i int, out *Object) (int, error) {
	if out == nil {
		return i, fmt.Errorf("zjson: DecodeObjectAt(nil)")
	}
	// Prefer fixed embedded / fixed-mode arena (no append → Object stays stack).
	if out.a == nil || out.self {
		out.self = true
		out.owned = false
		out.a = nil
		out.local.input = nil
		out.local.stickyN = 0
		out.local.entN = 0
		out.local.ohdrN = 0
		out.local.ahdrN = 0
		out.local.heap = false
		out.local.input = data
		id, end, err := decodeObjectArenaFixed(&out.local, data, i)
		if err == nil {
			out.id = id
			return end, nil
		}
		if err != errNeedGrow {
			*out = Object{}
			return i, err
		}
		// Fall through to owned heap arena.
		*out = Object{}
	} else {
		a := out.a
		owned := out.owned
		a.reset()
		a.input = data
		id, end, err := decodeObjectArenaHeap(a, data, i)
		if err != nil {
			a.reset()
			*out = Object{a: a, id: -1, owned: owned}
			return i, err
		}
		out.id = id
		return end, nil
	}

	// Overflow / explicit heap path.
	a := acquireArena()
	a.reset()
	a.heap = true
	a.input = data
	id, end, err := decodeObjectArenaHeap(a, data, i)
	if err != nil {
		releaseArena(a)
		*out = Object{}
		return i, err
	}
	out.a = a
	out.id = id
	out.self = false
	out.owned = true
	return end, nil
}

func decodeObjectArenaFixed(a *arena, data []byte, i int) (int, int, error) {
	if i >= len(data) || data[i] != '{' {
		return 0, i, errExpectObject
	}
	i++
	i = stream.SkipWS(data, i)
	head, prev, n := -1, -1, 0
	if i < len(data) && data[i] == '}' {
		id, ok := a.pushOhdrFixed(objHdr{head: -1, n: 0})
		if !ok {
			return 0, i, errNeedGrow
		}
		return id, i + 1, nil
	}
	for {
		i = stream.SkipWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return 0, i, errExpectKey
		}
		kend, ok := stream.SkipString(data, i)
		if !ok {
			return 0, i, errTruncated
		}
		keyOff, keyEnd, flags, err := a.internKeyFixed(data, i, kend)
		if err != nil {
			return 0, i, err
		}
		i = stream.SkipWS(data, kend)
		if i >= len(data) || data[i] != ':' {
			return 0, i, errExpectColon
		}
		i++
		i = stream.SkipWS(data, i)
		e, nxt, err := decodeValueEntFixed(a, data, i)
		if err != nil {
			return 0, nxt, err
		}
		i = nxt
		e.keyOff, e.keyEnd, e.flags = keyOff, keyEnd, flags
		e.next = -1
		idx, ok := a.pushEntFixed(e)
		if !ok {
			return 0, i, errNeedGrow
		}
		if head < 0 {
			head = idx
		} else {
			a.entStor[prev].next = int32(idx)
		}
		prev = idx
		n++
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return 0, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			id, ok := a.pushOhdrFixed(objHdr{head: head, n: n})
			if !ok {
				return 0, i, errNeedGrow
			}
			return id, i + 1, nil
		default:
			return 0, i, errExpectComma
		}
	}
}

func decodeArrayArenaFixed(a *arena, data []byte, i int) (int, int, error) {
	if i >= len(data) || data[i] != '[' {
		return 0, i, errExpectArray
	}
	i++
	i = stream.SkipWS(data, i)
	head, prev, n := -1, -1, 0
	if i < len(data) && data[i] == ']' {
		id, ok := a.pushAhdrFixed(arrHdr{head: -1, n: 0})
		if !ok {
			return 0, i, errNeedGrow
		}
		return id, i + 1, nil
	}
	for {
		i = stream.SkipWS(data, i)
		e, nxt, err := decodeValueEntFixed(a, data, i)
		if err != nil {
			return 0, nxt, err
		}
		i = nxt
		e.next = -1
		idx, ok := a.pushEntFixed(e)
		if !ok {
			return 0, i, errNeedGrow
		}
		if head < 0 {
			head = idx
		} else {
			a.entStor[prev].next = int32(idx)
		}
		prev = idx
		n++
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return 0, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case ']':
			id, ok := a.pushAhdrFixed(arrHdr{head: head, n: n})
			if !ok {
				return 0, i, errNeedGrow
			}
			return id, i + 1, nil
		default:
			return 0, i, errExpectComma
		}
	}
}

func decodeValueEntFixed(a *arena, data []byte, i int) (ent, int, error) {
	if i >= len(data) {
		return ent{}, i, errTruncated
	}
	start := i
	switch data[i] {
	case 'n':
		if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
			return ent{}, i, fmt.Errorf("zjson: invalid null")
		}
		return ent{typ: TypeNull, valOff: uint32(start), valEnd: uint32(i + 4), next: -1, ref: -1}, i + 4, nil
	case 't':
		if i+4 > len(data) || data[i+1] != 'r' || data[i+2] != 'u' || data[i+3] != 'e' {
			return ent{}, i, fmt.Errorf("zjson: invalid bool")
		}
		return ent{typ: TypeBool, valOff: uint32(start), valEnd: uint32(i + 4), next: -1, ref: -1}, i + 4, nil
	case 'f':
		if i+5 > len(data) || data[i+1] != 'a' || data[i+2] != 'l' || data[i+3] != 's' || data[i+4] != 'e' {
			return ent{}, i, fmt.Errorf("zjson: invalid bool")
		}
		return ent{typ: TypeBool, valOff: uint32(start), valEnd: uint32(i + 5), next: -1, ref: -1}, i + 5, nil
	case '"':
		end, _, err := stream.ScanString(data, i)
		if err != nil {
			return ent{}, i, err
		}
		return ent{typ: TypeString, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: -1}, end, nil
	case '{':
		id, end, err := decodeObjectArenaFixed(a, data, i)
		if err != nil {
			return ent{}, end, err
		}
		return ent{typ: TypeObject, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: int32(id)}, end, nil
	case '[':
		id, end, err := decodeArrayArenaFixed(a, data, i)
		if err != nil {
			return ent{}, end, err
		}
		return ent{typ: TypeArray, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: int32(id)}, end, nil
	default:
		end := stream.SkipNumber(data, i)
		if _, ok := FastFloat(data[i:end]); !ok {
			return ent{}, i, fmt.Errorf("zjson: invalid number")
		}
		return ent{typ: TypeNumber, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: -1}, end, nil
	}
}

func decodeObjectArenaHeap(a *arena, data []byte, i int) (int, int, error) {
	if i >= len(data) || data[i] != '{' {
		return 0, i, errExpectObject
	}
	i++
	i = stream.SkipWS(data, i)
	head, prev, n := -1, -1, 0
	if i < len(data) && data[i] == '}' {
		return a.pushOhdrHeap(objHdr{head: -1, n: 0}), i + 1, nil
	}
	for {
		i = stream.SkipWS(data, i)
		if i >= len(data) || data[i] != '"' {
			return 0, i, errExpectKey
		}
		kend, ok := stream.SkipString(data, i)
		if !ok {
			return 0, i, errTruncated
		}
		keyOff, keyEnd, flags, err := a.internKeyHeap(data, i, kend)
		if err != nil {
			return 0, i, err
		}
		i = stream.SkipWS(data, kend)
		if i >= len(data) || data[i] != ':' {
			return 0, i, errExpectColon
		}
		i++
		i = stream.SkipWS(data, i)
		e, nxt, err := decodeValueEntHeap(a, data, i)
		if err != nil {
			return 0, nxt, err
		}
		i = nxt
		e.keyOff, e.keyEnd, e.flags = keyOff, keyEnd, flags
		e.next = -1
		idx := a.pushEntHeap(e)
		if head < 0 {
			head = idx
		} else {
			a.ents[prev].next = int32(idx)
		}
		prev = idx
		n++
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return 0, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case '}':
			return a.pushOhdrHeap(objHdr{head: head, n: n}), i + 1, nil
		default:
			return 0, i, errExpectComma
		}
	}
}

func decodeArrayArenaHeap(a *arena, data []byte, i int) (int, int, error) {
	if i >= len(data) || data[i] != '[' {
		return 0, i, errExpectArray
	}
	i++
	i = stream.SkipWS(data, i)
	head, prev, n := -1, -1, 0
	if i < len(data) && data[i] == ']' {
		return a.pushAhdrHeap(arrHdr{head: -1, n: 0}), i + 1, nil
	}
	for {
		i = stream.SkipWS(data, i)
		e, nxt, err := decodeValueEntHeap(a, data, i)
		if err != nil {
			return 0, nxt, err
		}
		i = nxt
		e.next = -1
		idx := a.pushEntHeap(e)
		if head < 0 {
			head = idx
		} else {
			a.ents[prev].next = int32(idx)
		}
		prev = idx
		n++
		i = stream.SkipWS(data, i)
		if i >= len(data) {
			return 0, i, errTruncated
		}
		switch data[i] {
		case ',':
			i++
		case ']':
			return a.pushAhdrHeap(arrHdr{head: head, n: n}), i + 1, nil
		default:
			return 0, i, errExpectComma
		}
	}
}

func decodeValueEntHeap(a *arena, data []byte, i int) (ent, int, error) {
	if i >= len(data) {
		return ent{}, i, errTruncated
	}
	start := i
	switch data[i] {
	case 'n':
		if i+4 > len(data) || data[i+1] != 'u' || data[i+2] != 'l' || data[i+3] != 'l' {
			return ent{}, i, fmt.Errorf("zjson: invalid null")
		}
		return ent{typ: TypeNull, valOff: uint32(start), valEnd: uint32(i + 4), next: -1, ref: -1}, i + 4, nil
	case 't':
		if i+4 > len(data) || data[i+1] != 'r' || data[i+2] != 'u' || data[i+3] != 'e' {
			return ent{}, i, fmt.Errorf("zjson: invalid bool")
		}
		return ent{typ: TypeBool, valOff: uint32(start), valEnd: uint32(i + 4), next: -1, ref: -1}, i + 4, nil
	case 'f':
		if i+5 > len(data) || data[i+1] != 'a' || data[i+2] != 'l' || data[i+3] != 's' || data[i+4] != 'e' {
			return ent{}, i, fmt.Errorf("zjson: invalid bool")
		}
		return ent{typ: TypeBool, valOff: uint32(start), valEnd: uint32(i + 5), next: -1, ref: -1}, i + 5, nil
	case '"':
		end, _, err := stream.ScanString(data, i)
		if err != nil {
			return ent{}, i, err
		}
		return ent{typ: TypeString, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: -1}, end, nil
	case '{':
		id, end, err := decodeObjectArenaHeap(a, data, i)
		if err != nil {
			return ent{}, end, err
		}
		return ent{typ: TypeObject, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: int32(id)}, end, nil
	case '[':
		id, end, err := decodeArrayArenaHeap(a, data, i)
		if err != nil {
			return ent{}, end, err
		}
		return ent{typ: TypeArray, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: int32(id)}, end, nil
	default:
		end := stream.SkipNumber(data, i)
		if _, ok := FastFloat(data[i:end]); !ok {
			return ent{}, i, fmt.Errorf("zjson: invalid number")
		}
		return ent{typ: TypeNumber, valOff: uint32(start), valEnd: uint32(end), next: -1, ref: -1}, end, nil
	}
}

func (a *arena) internKeyFixed(data []byte, start, end int) (off, endu uint32, flags uint8, err error) {
	if end-start < 2 {
		return 0, 0, 0, fmt.Errorf("zjson: invalid string")
	}
	inner := data[start+1 : end-1]
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			out, _, uerr := unescape.String(data[start:end], nil)
			if uerr != nil {
				return 0, 0, 0, uerr
			}
			if !utf8.Valid(out) {
				return 0, 0, 0, fmt.Errorf("zjson: invalid utf-8")
			}
			if a.stickyN+len(out) > len(a.stickyStor) {
				return 0, 0, 0, errNeedGrow
			}
			off0 := a.stickyN
			copy(a.stickyStor[a.stickyN:], out)
			a.stickyN += len(out)
			return uint32(off0), uint32(a.stickyN), entFlagKeySticky, nil
		}
		if inner[i] >= 0x80 {
			if !utf8.Valid(inner) {
				return 0, 0, 0, fmt.Errorf("zjson: invalid utf-8")
			}
			break
		}
	}
	return uint32(start + 1), uint32(end - 1), 0, nil
}

func (a *arena) internKeyHeap(data []byte, start, end int) (off, endu uint32, flags uint8, err error) {
	if end-start < 2 {
		return 0, 0, 0, fmt.Errorf("zjson: invalid string")
	}
	inner := data[start+1 : end-1]
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' {
			out, _, uerr := unescape.String(data[start:end], nil)
			if uerr != nil {
				return 0, 0, 0, uerr
			}
			if !utf8.Valid(out) {
				return 0, 0, 0, fmt.Errorf("zjson: invalid utf-8")
			}
			off0 := len(a.sticky)
			a.sticky = append(a.sticky, out...)
			return uint32(off0), uint32(len(a.sticky)), entFlagKeySticky, nil
		}
		if inner[i] >= 0x80 {
			if !utf8.Valid(inner) {
				return 0, 0, 0, fmt.Errorf("zjson: invalid utf-8")
			}
			break
		}
	}
	return uint32(start + 1), uint32(end - 1), 0, nil
}

func appendMarshalObject(dst []byte, o *Object) ([]byte, error) {
	if o == nil || !o.valid() {
		return append(dst, "null"...), nil
	}
	a := o.arena()
	h := a.ohdrAt(o.id)
	if h.n == 0 {
		return append(dst, '{', '}'), nil
	}
	type kv struct {
		k string
		i int
	}
	pairs := make([]kv, 0, h.n)
	for i := h.head; i >= 0; i = int(a.entAt(i).next) {
		pairs = append(pairs, kv{k: a.entKey(a.entAt(i)), i: i})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].k < pairs[j].k })
	dst = append(dst, '{')
	for i, p := range pairs {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = escape.AppendString(dst, p.k)
		dst = append(dst, ':')
		var err error
		dst, err = appendMarshalValue(dst, Node{a: a, idx: p.i})
		if err != nil {
			return dst, err
		}
	}
	return append(dst, '}'), nil
}

func appendMarshalArray(dst []byte, a *Array) ([]byte, error) {
	if a == nil || !a.valid() {
		return append(dst, "null"...), nil
	}
	h := a.a.ahdrAt(a.id)
	dst = append(dst, '[')
	first := true
	for i := h.head; i >= 0; i = int(a.a.entAt(i).next) {
		if !first {
			dst = append(dst, ',')
		}
		first = false
		var err error
		dst, err = appendMarshalValue(dst, Node{a: a.a, idx: i})
		if err != nil {
			return dst, err
		}
	}
	return append(dst, ']'), nil
}

func appendMarshalValue(dst []byte, v Node) ([]byte, error) {
	if !v.valid() {
		return dst, fmt.Errorf("zjson: invalid Node type")
	}
	e := v.a.entAt(v.idx)
	switch e.typ {
	case TypeObject:
		o, _ := v.Object()
		return appendMarshalObject(dst, o)
	case TypeArray:
		arr, _ := v.Array()
		return appendMarshalArray(dst, arr)
	case TypeNull, TypeBool, TypeNumber, TypeString:
		return append(dst, v.a.input[e.valOff:e.valEnd]...), nil
	default:
		return dst, fmt.Errorf("zjson: invalid Node type")
	}
}
