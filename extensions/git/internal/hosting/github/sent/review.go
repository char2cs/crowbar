package sent

type Review struct {
	CommitID string   `json:"commit_id"`
	Event    string   `json:"event"`
	Body     string   `json:"body"`
	Comments []Remark `json:"comments"`
}
