//go:build goexperiment.simd

package index

import "simd"

// SIMD is a portable-SIMD structural indexer.
type SIMD struct{}

// Index implements Indexer.
func (SIMD) Index(data []byte, dst []uint32) ([]uint32, error) {
	return SIMDIndex(data, dst)
}

// SIMDIndex uses vector compares to find candidate bytes, then applies the
// same quote/escape state machine as ScalarIndex.
func SIMDIndex(data []byte, dst []uint32) ([]uint32, error) {
	if len(data) == 0 {
		return dst, nil
	}

	var probe simd.Uint8s
	n := probe.Len()
	candidates := make([]uint32, 0, len(data)/4+8)
	tmp := make([]int8, n)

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
		for j := 0; j < n; j++ {
			if tmp[j] != 0 {
				candidates = append(candidates, uint32(i+j))
			}
		}
	}
	for ; i < len(data); i++ {
		c := data[i]
		switch c {
		case '{', '}', '[', ']', ':', ',', '"', '\\':
			candidates = append(candidates, uint32(i))
		}
	}

	return walkCandidates(data, candidates, dst)
}

func walkCandidates(data []byte, candidates []uint32, dst []uint32) ([]uint32, error) {
	inString := false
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
			dst = append(dst, off)
			inString = false
		}
	}
	if inString {
		return dst, errUnclosedString(len(data))
	}
	return dst, nil
}
