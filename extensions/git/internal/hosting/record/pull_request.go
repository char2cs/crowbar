package record

type PullRequest struct {
	Number int      `json:"number"`
	Title  string   `json:"title"`
	Author string   `json:"author"`
	Mine   bool     `json:"mine"`
	Fork   bool     `json:"fork"`
	Draft  bool     `json:"draft"`
	Branch string   `json:"branch"`
	Labels []string `json:"labels"`
	Commit string   `json:"commit"`
	URL    string   `json:"url"`
}
