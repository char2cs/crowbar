package record

type Detail struct {
	PullRequest
	Text     string    `json:"text"`
	Comments []Comment `json:"comments"`
	Files    []File    `json:"files"`
	Patch    string    `json:"patch"`
	Complete bool      `json:"complete"`
}
