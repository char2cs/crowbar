package record

type Posted struct {
	Number  int      `json:"number"`
	URL     string   `json:"url,omitempty"`
	Commit  string   `json:"commit,omitempty"`
	Verdict string   `json:"verdict,omitempty"`
	Labels  []string `json:"labels,omitempty"`
	Note    string   `json:"note,omitempty"`
}
