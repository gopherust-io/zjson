//go:build goexperiment.simd

package index

import (
	"math/bits"
	"simd"
	"sync"
)

// SIMD is a portable-SIMD structural indexer.
type SIMD struct{}

// Index implements Indexer.
func (SIMD) Index(data []byte, dst []uint32) ([]uint32, error) {
	return SIMDIndex(data, dst)
}

// candPool reuses the candidate offset buffer so SIMDIndex is 0-alloc when
// the caller supplies a pooled dst with enough capacity.
var candPool = sync.Pool{
	New: func() any {
		b := make([]uint32, 0, 1024)
		return &b
	},
}

// SIMDIndex uses vector compares to find candidate bytes, then applies the
// same quote/escape state machine as ScalarIndex.
func SIMDIndex(data []byte, dst []uint32) ([]uint32, error) {
	if len(data) == 0 {
		return dst, nil
	}

	var probe simd.Uint8s
	n := probe.Len()

	cp := candPool.Get().(*[]uint32)
	candidates := (*cp)[:0]
	need := len(data)/4 + 8
	if cap(candidates) < need {
		candidates = make([]uint32, 0, need)
	}

	var tmpBuf [64]int8
	var tmp []int8
	if n <= len(tmpBuf) {
		tmp = tmpBuf[:n]
	} else {
		tmp = make([]int8, n)
	}

	bBrace := simd.BroadcastUint8s('{')
	bBraceC := simd.BroadcastUint8s('}')
	bBrack := simd.BroadcastUint8s('[')
	bBrackC := simd.BroadcastUint8s(']')
	bColon := simd.BroadcastUint8s(':')
	bComma := simd.BroadcastUint8s(',')
	bQuote := simd.BroadcastUint8s('"')
	bSlash := simd.BroadcastUint8s('\\')

	i := 0
	for ; i+n <= len(data); i += n {
		v := simd.LoadUint8s(data[i : i+n])
		mask := v.Equal(bBrace).
			Or(v.Equal(bBraceC)).
			Or(v.Equal(bBrack)).
			Or(v.Equal(bBrackC)).
			Or(v.Equal(bColon)).
			Or(v.Equal(bComma)).
			Or(v.Equal(bQuote)).
			Or(v.Equal(bSlash))
		mask.ToInt8s().Store(tmp)
		// Pack lanes into a bitset and iterate set bits (n ≤ 64).
		var bitmask uint64
		for j := 0; j < n; j++ {
			if tmp[j] != 0 {
				bitmask |= 1 << uint(j)
			}
		}
		for bitmask != 0 {
			j := bits.TrailingZeros64(bitmask)
			candidates = append(candidates, uint32(i+j))
			bitmask &^= 1 << uint(j)
		}
	}
	for ; i < len(data); i++ {
		c := data[i]
		switch c {
		case '{', '}', '[', ']', ':', ',', '"', '\\':
			candidates = append(candidates, uint32(i))
		}
	}

	dst, err := walkCandidates(data, candidates, dst)
	*cp = candidates[:0]
	candPool.Put(cp)
	return dst, err
}

func walkCandidates(data []byte, candidates []uint32, dst []uint32) ([]uint32, error) {
	inString := false
	stringStart := 0
	skipUntil := -1
	for _, off := range candidates {
		o := int(off)
		if o < skipUntil {
			continue
		}
		c := data[o]
		if !inString {
			if c == '\\' {
				continue // backslash outside string is not structural; stage2 rejects
			}
			if isStructural(c) {
				dst = append(dst, off)
				if c == '"' {
					inString = true
					stringStart = o
				}
			}
			continue
		}
		if c == '\\' {
			if o+1 >= len(data) {
				return dst, errTruncatedEscape(o)
			}
			skipUntil = o + 2
			continue
		}
		if c == '"' {
			if err := checkStringInner(data[stringStart+1 : o]); err != nil {
				return dst, &indexError{offset: stringStart, msg: err.Error()}
			}
			dst = append(dst, off)
			inString = false
		}
	}
	if inString {
		return dst, errUnclosedString(len(data))
	}
	return dst, nil
}
