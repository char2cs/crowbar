package request

type Commit struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Text  string `json:"text"`
}
