package zjson

import "github.com/gopherust-io/zjson/internal/path"

// Get parses data and returns the value at path.
// The returned Value retains the parsed document; prefer Doc.Get for hot paths.
func Get(data []byte, pathStr string) Value {
	doc, err := parseBytes(data, false)
	if err != nil {
		return Value{index: -1}
	}
	return doc.Get(pathStr)
}

// Get returns the value at path within the document.
func (d *Doc) Get(pathStr string) Value {
	if d == nil || len(d.nodes) == 0 {
		return Value{index: -1}
	}
	idx, lenQuery := path.GetWithMeta(d.input, d.nodes, pathStr)
	if idx < 0 {
		return Value{index: -1}
	}
	if lenQuery {
		return Value{doc: d, index: idx, length: true}
	}
	return Value{doc: d, index: idx}
}
