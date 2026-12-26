package record

type changePayload struct {
	ID      string  `json:"id"`
	State   State   `json:"state"`
	Version Version `json:"version"`
}
