// Package path walks a JSON tape using a gjson-like path syntax.
package path

import (
	"strconv"

	"github.com/gopherust-io/zjson/internal/tape"
	"github.com/gopherust-io/zjson/internal/unescape"
)

// Missing is returned when a path does not resolve.
const Missing = -1

// Get walks nodes starting at root index 0 and returns the tape index of the result.
func Get(input []byte, nodes []tape.Node, pathStr string) int {
	idx, _ := GetWithMeta(input, nodes, pathStr)
	return idx
}

// GetWithMeta resolves path. If the last segment is # on an array/object,
// lengthQuery is true and index refers to that container.
func GetWithMeta(input []byte, nodes []tape.Node, pathStr string) (index int, lengthQuery bool) {
	if len(nodes) == 0 {
		return Missing, false
	}
	if pathStr == "" {
		return 0, false
	}
	if pathStr == "#" {
		return 0, true
	}

	cur := 0
	i := 0
	for i < len(pathStr) {
		if pathStr[i] == '.' {
			i++
			if i >= len(pathStr) {
				return Missing, false
			}
		}
		key, next, ok := readSegment(pathStr, i)
		if !ok {
			return Missing, false
		}
		i = next
		if key == "#" {
			t := nodes[cur].Type
			if t != tape.Array && t != tape.Object {
				return Missing, false
			}
			if i != len(pathStr) {
				return Missing, false
			}
			return cur, true
		}
		cur = step(input, nodes, cur, key)
		if cur < 0 {
			return Missing, false
		}
	}
	return cur, false
}

func readSegment(pathStr string, i int) (string, int, bool) {
	if i >= len(pathStr) {
		return "", i, false
	}
	start := i
	for i < len(pathStr) && pathStr[i] != '.' {
		i++
	}
	return pathStr[start:i], i, true
}

func step(input []byte, nodes []tape.Node, cur int, key string) int {
	if cur < 0 || cur >= len(nodes) {
		return Missing
	}
	n := nodes[cur]
	switch n.Type {
	case tape.Object:
		return findKey(input, nodes, cur, key)
	case tape.Array:
		idx, err := strconv.Atoi(key)
		if err != nil || idx < 0 || idx >= int(n.Size) {
			return Missing
		}
		child := cur + 1
		for k := 0; k < idx; k++ {
			child = int(nodes[child].Jump)
		}
		return child
	default:
		return Missing
	}
}

func findKey(input []byte, nodes []tape.Node, objIdx int, key string) int {
	n := nodes[objIdx]
	child := objIdx + 1
	last := Missing
	for p := uint32(0); p < n.Size; p++ {
		if child >= len(nodes) || nodes[child].Type != tape.String {
			return Missing
		}
		kraw := input[nodes[child].Start:nodes[child].End]
		valIdx := int(nodes[child].Jump)
		if keyMatches(kraw, key) {
			last = valIdx
		}
		child = int(nodes[valIdx].Jump)
	}
	return last // last-wins
}

func keyMatches(jsonString []byte, key string) bool {
	out, _, err := unescape.String(jsonString, nil)
	if err != nil {
		return false
	}
	return string(out) == key
}
