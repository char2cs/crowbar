package plan

type Item struct {
	ID     string `json:"id,omitempty"`
	Text   string `json:"text"`
	Detail string `json:"detail,omitempty"`
	Status string `json:"status,omitempty"`
}
