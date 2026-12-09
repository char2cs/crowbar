package lifecycle

type DuePayload struct {
	Thread  string `json:"thread"`
	Move    string `json:"move"`
	Prepare string `json:"prepare"`
}
