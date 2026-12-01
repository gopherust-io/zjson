package codectest

import (
	"encoding/json"
	"time"

	"github.com/gopherust-io/zjson"
)

// ObjectDoc exercises zjson.Object / *zjson.Object field codegen.
type ObjectDoc struct {
	Meta  zjson.Object  `json:"meta"`
	Extra *zjson.Object `json:"extra"`
	Skip  zjson.Object  `json:"skip,omitempty"`
}

// PtrDoc exercises pointer field codegen.
type PtrDoc struct {
	Name  *string       `json:"name"`
	Count *int          `json:"count"`
	Flag  *bool         `json:"flag"`
	Meta  *MediumMeta   `json:"meta"`
	Items []*MediumItem `json:"items"`
}

// MapDoc exercises typed map[string]T codegen.
type MapDoc struct {
	Labels map[string]string     `json:"labels"`
	Scores map[string]float64    `json:"scores"`
	Flags  map[string]bool       `json:"flags"`
	Counts map[string]int        `json:"counts"`
	Metas  map[string]MediumMeta `json:"metas"`
}

// ExtraDoc exercises time.Time, json.RawMessage, and map[string]any codegen.
type ExtraDoc struct {
	When    time.Time        `json:"when"`
	WhenPtr *time.Time       `json:"when_ptr"`
	Raw     json.RawMessage  `json:"raw"`
	RawPtr  *json.RawMessage `json:"raw_ptr"`
	Extra   map[string]any   `json:"extra"`
}

// SliceMapDoc exercises scalar slices and *map[string]T codegen.
type SliceMapDoc struct {
	Bools  []bool                 `json:"bools"`
	Ints   []int                  `json:"ints"`
	Int64s []int64                `json:"int64s"`
	Floats []float64              `json:"floats"`
	Labels *map[string]string     `json:"labels"`
	Extra  *map[string]any        `json:"extra"`
	Metas  *map[string]MediumMeta `json:"metas"`
}

// DeepSliceDoc exercises []uint*, []*scalar, and [][]T codegen.
type DeepSliceDoc struct {
	Uints   []uint     `json:"uints"`
	Uint64s []uint64   `json:"uint64s"`
	PNames  []*string  `json:"pnames"`
	PFlags  []*bool    `json:"pflags"`
	PInts   []*int     `json:"pints"`
	Grid    [][]int    `json:"grid"`
	Names   [][]string `json:"names"`
}

// BytesStructDoc exercises []byte string form, []uint16/32, and [][]Struct.
type BytesStructDoc struct {
	Blob    []byte          `json:"blob"`
	U16     []uint16        `json:"u16"`
	U32     []uint32        `json:"u32"`
	MetaGrid [][]MediumMeta `json:"meta_grid"`
	ItemGrid [][]*MediumItem `json:"item_grid"`
}
