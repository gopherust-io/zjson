package zjson

import "sync"

var docPool = sync.Pool{
	New: func() any { return &Doc{} },
}

// Release returns the Doc to the pool. The Doc must not be used after Release.
func (d *Doc) Release() {
	if d == nil {
		return
	}
	d.reset()
	docPool.Put(d)
}

func (d *Doc) reset() {
	d.input = nil
	d.nodes = d.nodes[:0]
	d.idxBuf = d.idxBuf[:0]
	d.escBuf = d.escBuf[:0]
	clear(d.strCache)
}

func acquireDoc() *Doc {
	return docPool.Get().(*Doc)
}
