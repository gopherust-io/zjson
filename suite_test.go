package zjson_test

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
)

func TestJSONTestSuite(t *testing.T) {
	dir := filepath.Join("testdata", "jsoncheckers")
	acceptI := loadIAccept(t, filepath.Join(dir, "i_accept.txt"))

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(name, func(t *testing.T) {
			doc, err := zjson.Parse(data)
			switch {
			case strings.HasPrefix(name, "y_"):
				if err != nil {
					t.Fatalf("must accept: %v", err)
				}
				doc.Release()
			case strings.HasPrefix(name, "n_"):
				if err == nil {
					doc.Release()
					t.Fatal("must reject")
				}
			case strings.HasPrefix(name, "i_"):
				wantAccept := acceptI[name]
				if wantAccept {
					if err != nil {
						t.Fatalf("matrix accept: %v", err)
					}
					doc.Release()
				} else if err == nil {
					doc.Release()
					// default: reject implementation-defined unless listed
					t.Fatal("matrix reject expected")
				}
			}
		})
	}
}

func loadIAccept(t *testing.T, path string) map[string]bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := make(map[string]bool)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[line] = true
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
