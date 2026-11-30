package zjson_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
)

func FuzzParse(f *testing.F) {
	dir := filepath.Join("testdata", "jsoncheckers")
	entries, err := os.ReadDir(dir)
	if err != nil {
		f.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
		n++
		if n >= 64 {
			break
		}
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`{"a":1}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		doc, err := zjson.Parse(data)
		if err != nil {
			return
		}
		_ = doc.Root().Type()
		_ = doc.Get("a.b.0")
		doc.Release()
	})
}
