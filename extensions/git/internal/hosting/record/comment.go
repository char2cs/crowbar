package record

type Comment struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Author string `json:"author"`
	Mine   bool   `json:"mine"`
	Text   string `json:"text"`
	URL    string `json:"url"`
}
