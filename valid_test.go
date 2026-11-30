package zjson_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gopherust-io/zjson"
	"github.com/gopherust-io/zjson/internal/index"
	"github.com/gopherust-io/zjson/internal/tape"
)

func TestValidAgreesWithParse(t *testing.T) {
	cases := []struct {
		in string
		ok bool
	}{
		{`{}`, true},
		{`[]`, true},
		{`{"a":1}`, true},
		{`{"brace":"{[]}:,\"}"}`, true},
		{`{"esc":"\\\"x\\\""}`, true},
		{`{"a":1,}`, false},
		{`[1,]`, false},
		{``, false},
		{`{"a":1}{}`, false},
		{`"hi"`, true},
		{`true`, true},
	}
	for _, tt := range cases {
		doc, err := zjson.Parse([]byte(tt.in))
		parseOK := err == nil
		if parseOK {
			doc.Release()
		}
		got := zjson.Valid([]byte(tt.in))
		if got != tt.ok || got != parseOK {
			t.Fatalf("%q Valid=%v ParseOK=%v want=%v", tt.in, got, parseOK, tt.ok)
		}
	}
}

func TestBuildIndexedMatchesBuild(t *testing.T) {
	in := []byte(`{"x":[1,"a{b}",{"y":"\\u0041"}],"z":true}`)
	st, err := index.ScalarIndex(in, nil)
	if err != nil {
		t.Fatal(err)
	}
	a, err := tape.Build(in, tape.Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := tape.BuildIndexed(in, st, nil, tape.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) {
		t.Fatalf("len %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("node[%d] %#v vs %#v", i, a[i], b[i])
		}
	}
}

func TestValidIndexedAgrees(t *testing.T) {
	cases := []string{`{}`, `{"a":"b{c}"}`, `[1,2,3]`, `"x"`, `true`}
	for _, in := range cases {
		data := []byte(in)
		st, err := index.ScalarIndex(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := tape.ValidateIndexed(data, st, tape.Options{}); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if !zjson.Valid(data) {
			t.Fatalf("%s Valid=false", in)
		}
	}
}

func TestValidSuiteSample(t *testing.T) {
	dir := filepath.Join("testdata", "jsoncheckers")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		if !strings.HasPrefix(name, "y_") && !strings.HasPrefix(name, "n_") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		want := strings.HasPrefix(name, "y_")
		if zjson.Valid(data) != want {
			t.Fatalf("%s Valid=%v want %v", name, zjson.Valid(data), want)
		}
		n++
		if n >= 80 {
			break
		}
	}
}
