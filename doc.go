// Package zjson is a high-performance JSON Path/DOM library.
//
// Parse builds a zero-copy tape over the input. Value.Raw shares the input
// (or an internal unescape buffer) and is valid only while the Doc is live.
// Value.String always returns an owned copy.
package zjson
