package codectest

// Person is a sample type for codegen round-trips.
// Generate via: go generate ./internal/codectest (see medium.go).

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	OK   bool   `json:"ok,omitempty"`
}
