package record

const (
	OnPullRequest = "pull-request"
	OnIssue       = "issue"
)

type Comment struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	On     string `json:"on"`
	Author string `json:"author"`
	Mine   bool   `json:"mine"`
	Text   string `json:"text"`
	URL    string `json:"url"`
}
