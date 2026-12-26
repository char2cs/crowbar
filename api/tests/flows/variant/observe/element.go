package observe

type Element struct {
	ID     string   `json:"id"`
	Text   string   `json:"text"`
	States []string `json:"states"`
}
