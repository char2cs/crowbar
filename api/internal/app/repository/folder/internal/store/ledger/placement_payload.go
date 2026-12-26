package ledger

type placementPayload struct {
	Thread string `json:"thread"`
	Folder string `json:"folder"`
	Parent string `json:"parent"`
	Order  int    `json:"order"`
}
