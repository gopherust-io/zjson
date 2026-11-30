package bench

// Tiny is a small object (~80B).
var Tiny = []byte(`{"id":1,"name":"ann","ok":true,"n":null}`)

// Medium is a nested document (~1KB).
var Medium = []byte(`{
  "user": {
    "id": 42,
    "name": "ann",
    "email": "ann@example.com",
    "roles": ["admin", "user"],
    "meta": {"active": true, "score": 9.5}
  },
  "items": [
    {"sku": "A1", "qty": 2, "price": 10.5},
    {"sku": "B2", "qty": 1, "price": 20},
    {"sku": "C3", "qty": 5, "price": 3.14}
  ],
  "ok": true
}`)

// Large is Medium repeated into a bigger payload.
var Large = makeLarge()

func makeLarge() []byte {
	const n = 200
	buf := make([]byte, 0, len(Medium)*n+32)
	buf = append(buf, '[')
	for i := 0; i < n; i++ {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, Medium...)
	}
	buf = append(buf, ']')
	return buf
}
