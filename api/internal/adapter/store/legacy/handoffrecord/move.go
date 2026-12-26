package handoffrecord

type Move struct {
	ThreadID string `json:"threadId"`
	Target   string `json:"branch"`
	Base     string `json:"base"`
}
