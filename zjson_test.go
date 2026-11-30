package zjson_test

import (
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestPackageCompiles(t *testing.T) {
	_, err := zjson.Parse([]byte(`{}`))
	if err == nil {
		t.Fatal("expected stub error")
	}
}
