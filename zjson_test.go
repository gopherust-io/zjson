package zjson_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestPackageCompiles(t *testing.T) {
	doc, err := zjson.Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	doc.Release()
}
