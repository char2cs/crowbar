package tool

type listArgs struct {
	ThreadID        string `json:"threadId"`
	IncludeResolved bool   `json:"includeResolved"`
	Offset          int    `json:"offset"`
	Limit           int    `json:"limit"`
}
