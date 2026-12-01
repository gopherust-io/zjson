package codecfast

//go:generate go run ../../cmd/zjson-gen -all -pool -trusted -rejectunknown -ordered -nows -package . -outfile zz_generated_zjson.go

// MediumDoc matches bench.Medium JSON for the trusted-lane codegen benches.
type MediumDoc struct {
	User  MediumUser   `json:"user"`
	Items []MediumItem `json:"items"`
	OK    bool         `json:"ok"`
}

// MediumUser is the user object in Medium.
type MediumUser struct {
	ID    int        `json:"id"`
	Name  string     `json:"name"`
	Email string     `json:"email"`
	Roles []string   `json:"roles"`
	Meta  MediumMeta `json:"meta"`
}

// MediumMeta is user.meta.
type MediumMeta struct {
	Active bool    `json:"active"`
	Score  float64 `json:"score"`
}

// MediumItem is one items[] element.
type MediumItem struct {
	SKU   string  `json:"sku"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}
