package migration

type HandoffMove struct {
	ThreadID string `json:"threadId"`
	Target   string `json:"branch"`
	Base     string `json:"base"`
}
