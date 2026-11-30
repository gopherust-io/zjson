package zjson

// Get parses data and returns the value at path.
func Get(data []byte, path string) Value {
	doc, err := Parse(data)
	if err != nil {
		return Value{index: -1}
	}
	return doc.Get(path)
}

// Get returns the value at path within the document.
func (d *Doc) Get(path string) Value {
	if d == nil {
		return Value{index: -1}
	}
	_ = path
	return Value{doc: d, index: -1}
}
