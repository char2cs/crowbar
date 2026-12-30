package shape

type Comment struct {
	ID             int64  `json:"id"`
	Body           string `json:"body"`
	State          string `json:"state"`
	HTMLURL        string `json:"html_url"`
	IssueURL       string `json:"issue_url"`
	PullRequestURL string `json:"pull_request_url"`
	User           struct {
		Login string `json:"login"`
	} `json:"user"`
}
