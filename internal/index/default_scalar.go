//go:build !goexperiment.simd

package index

func defaultIndexer() Indexer { return Scalar{} }
