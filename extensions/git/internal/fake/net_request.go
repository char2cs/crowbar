package fake

type NetRequest struct {
	Method    string
	URL       string
	Headers   []Pair
	Body      []byte
	TimeoutMs *uint32
}
