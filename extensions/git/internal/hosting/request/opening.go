package request

type Opening struct {
	Repository string   `json:"repository"`
	Title      string   `json:"title"`
	Text       string   `json:"text"`
	Labels     []string `json:"labels"`
	Branch     string   `json:"branch"`
}
