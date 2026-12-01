package stream_test

import (
	"errors"
	"testing"

	"github.com/gopherust-io/zjson/internal/stream"
)

func TestBoundValueComplete(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{`{"a":1}`, 7},
		{`[1,2]`, 5},
		{`"hi"`, 4},
		{`true`, 4},
		{`null`, 4},
		{`12.5`, 4},
	}
	for _, tt := range tests {
		end, err := stream.BoundValue([]byte(tt.in), 0, true)
		if err != nil || end != tt.want {
			t.Fatalf("%q end=%d err=%v want %d", tt.in, end, err, tt.want)
		}
	}
}

func TestBoundValueNeedMore(t *testing.T) {
	partials := []string{`{"a":`, `[1,`, `"hi`, `tru`, `12`}
	for _, p := range partials {
		_, err := stream.BoundValue([]byte(p), 0, false)
		if !errors.Is(err, stream.ErrNeedMore) {
			t.Fatalf("%q err=%v", p, err)
		}
	}
	// At EOF, truncated object is syntax.
	_, err := stream.BoundValue([]byte(`{"a":`), 0, true)
	if !errors.Is(err, stream.ErrSyntax) {
		t.Fatalf("eof truncated: %v", err)
	}
}
