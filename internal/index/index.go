// Package index finds JSON structural character offsets.
package index

// Indexer locates structural bytes in JSON input.
type Indexer interface {
	// Index appends structural offsets into dst and returns the extended slice.
	Index(data []byte, dst []uint32) ([]uint32, error)
}

// Default returns the best available indexer for this build.
func Default() Indexer {
	return defaultIndexer()
}

func isStructural(c byte) bool {
	switch c {
	case '{', '}', '[', ']', ':', ',', '"':
		return true
	default:
		return false
	}
}
