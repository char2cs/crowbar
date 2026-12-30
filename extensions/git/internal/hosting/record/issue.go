package record

type Issue struct {
	Number int      `json:"number"`
	Title  string   `json:"title"`
	Author string   `json:"author"`
	Mine   bool     `json:"mine"`
	Labels []string `json:"labels"`
	URL    string   `json:"url"`
}
