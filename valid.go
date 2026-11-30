package zjson

import (
	"sync"

	"github.com/gopherust-io/zjson/internal/index"
	"github.com/gopherust-io/zjson/internal/tape"
)

var idxPool = sync.Pool{
	New: func() any {
		buf := make([]uint32, 0, 256)
		return &buf
	},
}

// Valid reports whether data is a single valid JSON value.
// Uses the faster single-pass validator (no tape). Stage2 (Index+cursor) is
// available via ValidStage2 for experiments; on current workloads it is slower.
func Valid(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	return tape.Validate(data, tape.Options{}) == nil
}

// ValidStage2 validates via structural index + stage2 cursor.
func ValidStage2(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	bp := idxPool.Get().(*[]uint32)
	idx := (*bp)[:0]
	var err error
	idx, err = index.Default().Index(data, idx)
	if err != nil {
		*bp = idx
		idxPool.Put(bp)
		return false
	}
	err = tape.Stage2Validate(data, idx, tape.Options{})
	*bp = idx
	idxPool.Put(bp)
	return err == nil
}
