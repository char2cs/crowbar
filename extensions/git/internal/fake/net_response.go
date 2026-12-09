package fake

type NetResponse struct {
	Status  uint16
	Headers []Pair
	Body    []byte
}
