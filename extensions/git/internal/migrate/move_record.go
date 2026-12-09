package migrate

type moveRecord struct {
	ThreadID string `json:"threadId"`
	Branch   string `json:"branch"`
}
